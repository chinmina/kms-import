package cli

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/kms"
	"github.com/chinmina/kms-import/pkg/kmsimport"
	clipkg "github.com/urfave/cli/v3"
)

func writeKeyFile(t *testing.T) string {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	path := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(path, pkcs1PEM(t, priv), 0o600); err != nil {
		t.Fatalf("write temp PEM: %v", err)
	}
	return path
}

func mustReadKeyFile(t *testing.T, path string) keyFile {
	t.Helper()
	key, err := readKeyFile(path)
	if err != nil {
		t.Fatalf("readKeyFile: %v", err)
	}
	return key
}

func assertExists(t *testing.T, path string, want bool) {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat %s: %v", path, err)
	}
	if got := err == nil; got != want {
		t.Errorf("exists(%s) = %v, want %v", path, got, want)
	}
}

func TestRunImport_DeletesKeyFileOnSuccess(t *testing.T) {
	for _, jsonOut := range []bool{false, true} {
		path := writeKeyFile(t)
		var out bytes.Buffer
		err := runImport(context.Background(), &out, fakeKMS{keyID: "k"}, importRequest{
			keyID: "k", key: mustReadKeyFile(t, path), jsonOut: jsonOut,
		})
		if err != nil {
			t.Fatalf("runImport: %v", err)
		}
		assertExists(t, path, false)
		if !jsonOut && !strings.Contains(out.String(), "deleted "+path) {
			t.Errorf("confirmation does not report the deletion: %q", out.String())
		}
	}
}

func TestRunImport_RetainsKeyFileWhenRequested(t *testing.T) {
	path := writeKeyFile(t)
	var out bytes.Buffer
	err := runImport(context.Background(), &out, fakeKMS{keyID: "k"}, importRequest{
		keyID: "k", key: mustReadKeyFile(t, path), retainKeyFile: true,
	})
	if err != nil {
		t.Fatalf("runImport: %v", err)
	}
	assertExists(t, path, true)
	if !strings.Contains(out.String(), "retained "+path) {
		t.Errorf("confirmation does not report the retained file: %q", out.String())
	}
}

// importRejectedKMS succeeds up to the final ImportKeyMaterial call.
type importRejectedKMS struct {
	fakeKMS
}

func (importRejectedKMS) ImportKeyMaterial(context.Context, *kms.ImportKeyMaterialInput, ...func(*kms.Options)) (*kms.ImportKeyMaterialOutput, error) {
	return nil, errors.New("boom")
}

func TestRunImport_RetainsKeyFileOnFailure(t *testing.T) {
	path := writeKeyFile(t)
	key := mustReadKeyFile(t, path)

	badPEM := key
	badPEM.pem = []byte("not a pem")

	tests := map[string]struct {
		client kmsimport.KMSClient
		key    keyFile
	}{
		"undecodable PEM":              {fakeKMS{keyID: "k"}, badPEM},
		"GetParametersForImport fails": {failingKMS{}, key},
		"ImportKeyMaterial fails":      {importRejectedKMS{fakeKMS{keyID: "k"}}, key},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := runImport(context.Background(), &out, tt.client, importRequest{keyID: "k", key: tt.key})
			if err == nil {
				t.Fatal("runImport succeeded, want error")
			}
			if exitErr, ok := errors.AsType[clipkg.ExitCoder](err); ok {
				t.Errorf("import failure carries exit code %d, want the default", exitErr.ExitCode())
			}
			assertExists(t, path, true)
		})
	}
}

func TestRunImport_DeleteFailureReportsImportSucceeded(t *testing.T) {
	path := writeKeyFile(t)
	key := mustReadKeyFile(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	err := runImport(context.Background(), &out, fakeKMS{keyID: "k"}, importRequest{keyID: "k", key: key})
	if err == nil {
		t.Fatal("runImport succeeded, want error")
	}
	if exitErr, ok := errors.AsType[clipkg.ExitCoder](err); !ok || exitErr.ExitCode() != ExitCodeKeyFileNotDeleted {
		t.Errorf("error %v does not carry exit code %d", err, ExitCodeKeyFileNotDeleted)
	}
	for _, want := range []string{"imported into k", path} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not contain %q", err, want)
		}
	}
	if out.Len() != 0 {
		t.Errorf("stdout should be empty on failure, got %q", out.String())
	}
}

func TestKeyFileRemove_FollowsSymlink(t *testing.T) {
	path := writeKeyFile(t)
	link := filepath.Join(t.TempDir(), "link.pem")
	if err := os.Symlink(path, link); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if err := mustReadKeyFile(t, link).remove(); err != nil {
		t.Fatalf("remove: %v", err)
	}
	assertExists(t, path, false)
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }

func TestRunImport_OutputFailureReportsWhatSucceeded(t *testing.T) {
	for _, jsonOut := range []bool{false, true} {
		path := writeKeyFile(t)
		err := runImport(context.Background(), failingWriter{}, fakeKMS{keyID: "k"}, importRequest{
			keyID: "k", key: mustReadKeyFile(t, path), jsonOut: jsonOut,
		})
		if err == nil {
			t.Fatal("runImport succeeded, want error")
		}
		for _, want := range []string{"imported into k", "deleted " + path, "broken pipe"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not contain %q", err, want)
			}
		}
	}
}

func TestRunImport_IgnoresNonRegularKeyFile(t *testing.T) {
	key := mustReadKeyFile(t, writeKeyFile(t))
	devNull := mustReadKeyFile(t, os.DevNull)
	key.path, key.mode = devNull.path, devNull.mode

	var out bytes.Buffer
	if err := runImport(context.Background(), &out, fakeKMS{keyID: "k"}, importRequest{keyID: "k", key: key}); err != nil {
		t.Fatalf("runImport: %v", err)
	}
	if strings.Contains(out.String(), "Key file") {
		t.Errorf("confirmation should not mention a key file: %q", out.String())
	}
}
