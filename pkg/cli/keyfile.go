package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// keyFile is a private key PEM and where it was read from.
type keyFile struct {
	path string
	pem  []byte
	mode os.FileMode
}

func readKeyFile(path string) (keyFile, error) {
	f, err := os.Open(path) //nolint:gosec // G304: --key-file is an operator-supplied path
	if err != nil {
		return keyFile{}, fmt.Errorf("read key file: %w", err)
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil {
		return keyFile{}, fmt.Errorf("read key file: %w", err)
	}

	pem, err := io.ReadAll(f)
	if err != nil {
		return keyFile{}, fmt.Errorf("read key file: %w", err)
	}

	return keyFile{path: path, pem: pem, mode: info.Mode()}, nil
}

// onDisk reports whether the key came from a regular file. Pipes and devices
// (process substitution, /dev/stdin) leave nothing to delete.
func (k keyFile) onDisk() bool {
	return k.mode.IsRegular()
}

// remove deletes the key file. Symlinks are followed, as unlinking only the
// link would leave the private key behind.
func (k keyFile) remove() error {
	target, err := filepath.EvalSymlinks(k.path)
	if err != nil {
		return err
	}
	return os.Remove(target)
}
