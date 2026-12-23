package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// keyFile is a private key PEM read from disk, along with the identity of the
// file it came from so that exactly that file can be deleted later.
type keyFile struct {
	path string
	pem  []byte
	info os.FileInfo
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

	return keyFile{path: path, pem: pem, info: info}, nil
}

// onDisk reports whether the key came from a regular file. Pipes and devices
// (process substitution, /dev/stdin) leave nothing to delete.
func (k keyFile) onDisk() bool {
	return k.info.Mode().IsRegular()
}

// remove deletes the file the key was read from. Symlinks are followed, as
// unlinking only the link would leave the private key behind. A file that has
// been replaced since it was read is left alone.
func (k keyFile) remove() error {
	target, err := filepath.EvalSymlinks(k.path)
	if err != nil {
		return err
	}

	current, err := os.Lstat(target)
	if err != nil {
		return err
	}
	if !os.SameFile(k.info, current) {
		return errors.New("path no longer refers to the file that was imported")
	}

	return os.Remove(target)
}
