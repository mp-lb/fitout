package apply

import (
	"bytes"
	"errors"
	"io"
	"os"
)

// readSudoPassword reads the admin password from a file, or from stdin for
// "-", dropping the line end. Errors never quote what was read.
func readSudoPassword(path string, stdin io.Reader) ([]byte, error) {
	var data []byte
	var err error
	if path == "-" {
		data, err = io.ReadAll(stdin)
	} else {
		data, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, errors.New("could not read the admin password from --sudo-password-file")
	}
	data = bytes.TrimRight(data, "\r\n")
	if len(data) == 0 {
		return nil, errors.New("--sudo-password-file is empty")
	}
	return data, nil
}
