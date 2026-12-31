package dockerutil

import (
	"bufio"
	"encoding/binary"
	"io"
)

// maxLogFrameSize is a safety cap (10MB) for multiplexed Docker log frames.
// This prevents corrupted streams or malformed headers from allocating gigabytes of RAM.
const maxLogFrameSize = 10 * 1024 * 1024

// maxPooledPayloadSize limits the reusable frame scratch buffer size so a single
// unusually large log frame does not retain megabytes of RAM for the rest of the stream.
const maxPooledPayloadSize = 64 * 1024

// StreamLogs safely reads Docker logs from reader, handling both TTY (raw text)
// and non-TTY (multiplexed 8-byte headers).
// Callers must not retain the payload slice past the return of onPayload, as the
// underlying buffer is reused across frames to minimize heap allocations and CPU/GC overhead.
func StreamLogs(reader io.Reader, isTty bool, onPayload func(payload []byte) error) error {
	return StreamLogsBySource(reader, isTty, func(_ Source, payload []byte) error {
		return onPayload(payload)
	})
}

// Source is the output stream that a log line was written to.
type Source byte

const (
	SourceUnknown Source = 0 // containers with a terminal have only one stream
	SourceStdout  Source = 1
	SourceStderr  Source = 2
)

// Mark puts the source in front of a line as one control character. Lines of
// unknown source stay as they are.
func (s Source) Mark(line []byte) []byte {
	if s != SourceStdout && s != SourceStderr {
		return line
	}
	return append([]byte{byte(s)}, line...)
}

// StreamLogsBySource is StreamLogs that also tells which stream each payload
// came from.
func StreamLogsBySource(reader io.Reader, isTty bool, onPayload func(source Source, payload []byte) error) error {
	bufReader := bufio.NewReader(reader)

	if isTty {
		var accum []byte
		for {
			frag, err := bufReader.ReadSlice('\n')
			if err == bufio.ErrBufferFull {
				accum = append(accum, frag...)
				continue
			}
			var line []byte
			if len(accum) > 0 {
				accum = append(accum, frag...)
				line = accum
			} else {
				line = frag
			}
			if len(line) > 0 {
				if cbErr := onPayload(SourceUnknown, line); cbErr != nil {
					return cbErr
				}
			}
			accum = accum[:0]
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		}
	}

	header := make([]byte, 8)
	payloadBuf := make([]byte, 0, 4096)
	for {
		_, err := io.ReadFull(bufReader, header)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}

		// Docker stdcopy multiplex header spec:
		// header[0] is stream type: 0 (stdin), 1 (stdout), 2 (stderr)
		// header[1], header[2], header[3] MUST be 0x00
		if header[0] <= 2 && header[1] == 0 && header[2] == 0 && header[3] == 0 {
			size := binary.BigEndian.Uint32(header[4:8])
			if size > maxLogFrameSize {
				// Corrupted frame size or huge single frame, abort to prevent OOM
				return nil
			}
			if cap(payloadBuf) < int(size) {
				payloadBuf = make([]byte, size)
			} else {
				payloadBuf = payloadBuf[:size]
			}
			if _, err := io.ReadFull(bufReader, payloadBuf); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			if cbErr := onPayload(Source(header[0]), payloadBuf); cbErr != nil {
				return cbErr
			}
			if cap(payloadBuf) > maxPooledPayloadSize {
				payloadBuf = nil
			}
		} else {
			// Not a multiplex header! The container output is raw/unmultiplexed text.
			// Treat the 8 bytes already consumed as text, and read until the next newline.
			rest, err := bufReader.ReadBytes('\n')
			line := append(header, rest...)
			if cbErr := onPayload(SourceUnknown, line); cbErr != nil {
				return cbErr
			}
			if err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
		}
	}
}

