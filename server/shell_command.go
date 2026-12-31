package server

// shellCommand returns what to run for the shell that the user picked. "auto"
// uses bash where the image has it and sh everywhere else.
func shellCommand(shell string) ([]string, bool) {
	switch shell {
	case "", "/bin/sh":
		return []string{"/bin/sh"}, true
	case "/bin/bash", "/bin/ash":
		return []string{shell}, true
	case "auto":
		return []string{"/bin/sh", "-c", "if command -v bash >/dev/null 2>&1; then exec bash; else exec sh; fi"}, true
	}
	return nil, false
}
