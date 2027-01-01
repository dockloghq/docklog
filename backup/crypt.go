package backup

import (
	"bufio"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"io"

	"golang.org/x/crypto/argon2"
)

// A backup is encrypted in pieces, so that a large one needs little memory.
// The number of a piece, and whether it is the last, are part of its nonce. So
// pieces cannot be moved, and a file that was cut off is noticed.

const (
	magic     = "DOCKLOG-BACKUP-1\n"
	saltSize  = 16
	pieceSize = 64 << 10
)

var (
	ErrNotBackup = errors.New("This file is not a DockLog backup.")
	ErrPassword  = errors.New("The password is wrong, or the file is damaged.")
)

func pieceCipher(password string, salt []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(argon2.IDKey([]byte(password), salt, 3, 64<<10, 4, 32))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func pieceNonce(number uint64, last bool) []byte {
	nonce := make([]byte, 12)
	binary.BigEndian.PutUint64(nonce[3:], number)
	if last {
		nonce[11] = 1
	}
	return nonce
}

type encrypter struct {
	out    io.Writer
	aead   cipher.AEAD
	buffer []byte
	number uint64
}

func newEncrypter(out io.Writer, password string) (*encrypter, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := pieceCipher(password, salt)
	if err != nil {
		return nil, err
	}
	_, err = out.Write(append([]byte(magic), salt...))
	return &encrypter{out: out, aead: aead}, err
}

func (e *encrypter) Write(data []byte) (int, error) {
	e.buffer = append(e.buffer, data...)
	// The last piece must be known as such, so a full one waits for more.
	for len(e.buffer) > pieceSize {
		if err := e.flush(e.buffer[:pieceSize], false); err != nil {
			return 0, err
		}
		e.buffer = append(e.buffer[:0], e.buffer[pieceSize:]...)
	}
	return len(data), nil
}

func (e *encrypter) flush(piece []byte, last bool) error {
	_, err := e.out.Write(e.aead.Seal(nil, pieceNonce(e.number, last), piece, nil))
	e.number++
	return err
}

func (e *encrypter) Close() error { return e.flush(e.buffer, true) }

type decrypter struct {
	in     *bufio.Reader
	aead   cipher.AEAD
	piece  []byte
	number uint64
	done   bool
}

func newDecrypter(in io.Reader, password string) (*decrypter, error) {
	head := make([]byte, len(magic)+saltSize)
	if _, err := io.ReadFull(in, head); err != nil || !bytes.HasPrefix(head, []byte(magic)) {
		return nil, ErrNotBackup
	}
	aead, err := pieceCipher(password, head[len(magic):])
	if err != nil {
		return nil, err
	}
	return &decrypter{in: bufio.NewReaderSize(in, pieceSize+aead.Overhead()+1), aead: aead}, nil
}

func (d *decrypter) Read(target []byte) (int, error) {
	for len(d.piece) == 0 {
		if d.done {
			return 0, io.EOF
		}
		sealed := make([]byte, pieceSize+d.aead.Overhead())
		size, err := io.ReadFull(d.in, sealed)
		if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
			return 0, ErrPassword
		}
		_, err = d.in.Peek(1)
		d.done = err != nil
		if d.piece, err = d.aead.Open(nil, pieceNonce(d.number, d.done), sealed[:size], nil); err != nil {
			return 0, ErrPassword
		}
		d.number++
	}
	size := copy(target, d.piece)
	d.piece = d.piece[size:]
	return size, nil
}
