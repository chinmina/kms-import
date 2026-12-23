package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/kms/types"
	"github.com/chinmina/kms-import/pkg/kmsimport"
	clipkg "github.com/urfave/cli/v3"
)

// ExitCodeKeyFileNotDeleted is the exit code when the import succeeded but the
// key file could not be deleted. It avoids 2, conventionally a usage error.
const ExitCodeKeyFileNotDeleted = 3

type importRequest struct {
	keyID         string
	key           keyFile
	expiry        time.Time // zero means the material does not expire
	retainKeyFile bool
	jsonOut       bool
}

// runImport imports the PEM key material into the target KMS key through the
// injected client, deletes the source key file unless told to retain it, and
// writes the result to out. The key file is only deleted once KMS has accepted
// the material.
func runImport(ctx context.Context, out io.Writer, client kmsimport.KMSClient, req importRequest) error {
	der, err := kmsimport.KeyMaterialFromPEM(req.key.pem)
	if err != nil {
		return err
	}

	importOpts := []kmsimport.Option{
		kmsimport.WithClient(client),
		kmsimport.WithKeyID(req.keyID),
		kmsimport.WithKeyMaterial(der),
	}
	if !req.expiry.IsZero() {
		importOpts = append(importOpts, kmsimport.WithExpiry(req.expiry))
	}

	res, err := kmsimport.Import(ctx, importOpts...)
	if err != nil {
		return err
	}

	var keyFileStatus string
	if req.key.onDisk() {
		if req.retainKeyFile {
			keyFileStatus = "retained " + req.key.path
		} else {
			if err := req.key.remove(); err != nil {
				return clipkg.Exit(fmt.Errorf("key material was imported into %s, but deleting the key file %s failed, delete it manually: %w", res.KeyID, req.key.path, err), ExitCodeKeyFileNotDeleted)
			}
			keyFileStatus = "deleted " + req.key.path
		}
	}

	if req.jsonOut {
		err = writeJSON(out, res.KeyID, res.KeyState)
	} else {
		err = writeConfirmation(out, res.KeyID, res.KeyState, keyFileStatus)
	}
	if err != nil {
		done := "key material was imported into " + res.KeyID
		if keyFileStatus != "" {
			done += " (key file: " + keyFileStatus + ")"
		}
		return fmt.Errorf("%s, but reporting the result failed: %w", done, err)
	}
	return nil
}

// writeConfirmation renders the human-readable success summary. When the key
// ends up Enabled the material is usable immediately, so say so explicitly;
// any other state means the key still needs attention before it can sign. An empty
// keyFileStatus omits the key file line.
func writeConfirmation(out io.Writer, keyID, keyState, keyFileStatus string) error {
	var b strings.Builder

	b.WriteString("✅ Key material imported successfully\n")
	fmt.Fprintf(&b, " - Key ID: %s\n", keyID)
	fmt.Fprintf(&b, " - State:  %s\n", keyState)
	if keyFileStatus != "" {
		fmt.Fprintf(&b, " - Key file: %s\n", keyFileStatus)
	}

	if strings.EqualFold(keyState, string(types.KeyStateEnabled)) {
		b.WriteString("\nThe key is ready to use for signing.\n")
	} else {
		fmt.Fprintf(&b, "\nThe key is not enabled (state: %s) and cannot be used for signing yet.\n", keyState)
	}

	if _, err := io.WriteString(out, b.String()); err != nil {
		return fmt.Errorf("write confirmation: %w", err)
	}
	return nil
}

// importResult is the JSON shape emitted under --json: the resolved key ID and
// the resulting key state. These field names are the documented machine-readable
// contract — keep them stable.
type importResult struct {
	KeyID    string `json:"keyId"`
	KeyState string `json:"keyState"`
}

// writeJSON emits the machine-readable import result as the sole output under
// --json. Encode writes directly to out and appends a trailing newline.
func writeJSON(out io.Writer, keyID, keyState string) error {
	if err := json.NewEncoder(out).Encode(importResult{KeyID: keyID, KeyState: keyState}); err != nil {
		return fmt.Errorf("write JSON result: %w", err)
	}
	return nil
}
