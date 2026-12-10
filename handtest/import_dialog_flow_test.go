package handtest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// import_dialog_flow_test.go — BAR-11151 re-review: pins the README
// "Databases: import a dump" example end to end. The first review caught
// that the example asserted the dialog error as a value type
// (bmc.GenericOpenAPIError) while the SDK returns a pointer
// (*GenericOpenAPIError), so the example panicked before the upload; and
// that nothing failed if the 409 dialog shape or the example drifted.
// These tests run the example's three calls against a stub in order and
// check the wire: the dialog is decoded from a *GenericOpenAPIError, the
// upload carries the file's bytes, and the confirm body carries
// confirm + destination_ref + the dialog's object_key.

// dialogBody is the shape the API refuses the first POST with (409): what
// gets emptied plus the upload handle.
const dialogBody = `{"database":"42","what_gets_emptied":"the target database is emptied before the restore",` +
	`"upload":{"method":"PUT","url":"/services/databases/42/import-dump/upload",` +
	`"object_key":"managed-db-dumps/imports/db-42-staging.dump","open_minutes":15}}`

// TestImportDumpDialogUploadConfirmFlow runs the README example's three
// calls in order against one stub and checks every wire shape the example
// depends on.
func TestImportDumpDialogUploadConfirmFlow(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	var gotUploadBytes []byte
	var gotUploadQuery string
	var gotConfirmBody map[string]interface{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/services/databases/42/import-dump":
			var req map[string]interface{}
			raw, _ := io.ReadAll(r.Body)
			if json.Valid(raw) {
				_ = json.Unmarshal(raw, &req)
			}
			if req["confirm"] == nil {
				// The first POST (no confirm) is refused with the dialog.
				if req["object_key"] != nil {
					t.Errorf("the first POST must not carry object_key, got %v", req["object_key"])
				}
				calls = append(calls, "dialog")
				w.WriteHeader(http.StatusConflict)
				_, _ = w.Write([]byte(dialogBody))
				return
			}
			if err := json.Unmarshal(raw, &gotConfirmBody); err != nil {
				t.Errorf("the confirm body must be JSON: %v", err)
			}
			calls = append(calls, "confirm")
			_, _ = w.Write([]byte(`{"status":"restore started"}`))

		case r.Method == http.MethodPut && r.URL.Path == "/services/databases/42/import-dump/upload":
			gotUploadQuery = r.URL.RawQuery
			if ct := r.Header.Get("Content-Type"); ct != "application/octet-stream" {
				t.Errorf("upload Content-Type = %q, want application/octet-stream", ct)
			}
			gotUploadBytes, _ = io.ReadAll(r.Body)
			calls = append(calls, "upload")
			_, _ = w.Write([]byte(`{"status":"staged"}`))

		default:
			t.Errorf("unexpected request %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	dump := writeDumpFile(t, dumpBytes)
	defer os.Remove(dump.Name())
	defer dump.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)
	ctx := context.Background()

	// Step 1, as the README example reads it: the 409 arrives as a
	// *GenericOpenAPIError and its model carries the dialog.
	_, _, err := client.DatabasesAPI.
		PostServicesDatabasesIdImportDump(ctx, "42").
		Body(openapiclient.HandlersDumpRestoreRequest{DestinationRef: openapiclient.PtrString("7/my-bucket")}).
		Execute()
	apiErr, ok := err.(*openapiclient.GenericOpenAPIError)
	if !ok {
		t.Fatalf("the first POST's error type is %T, want *GenericOpenAPIError (the example's pointer assertion)", err)
	}
	dialog, _ := apiErr.Model().(map[string]interface{})
	upload, ok := dialog["upload"].(map[string]interface{})
	if !ok {
		t.Fatalf("the 409 dialog carries no upload handle: %v", dialog)
	}
	objectKey, _ := upload["object_key"].(string)
	if objectKey == "" {
		t.Fatal("the dialog's upload handle carries no object_key")
	}

	// Step 2: stream the dump to the door the dialog named.
	if _, _, err := client.DatabasesAPI.
		PutServicesDatabasesIdImportDumpUpload(ctx, "42").
		DestinationRef("7/my-bucket").
		ObjectKey(objectKey).
		Body(dump).
		Execute(); err != nil {
		t.Fatalf("the staging upload must not fail: %v", err)
	}

	// Step 3: confirm with the dialog's object_key.
	if _, _, err := client.DatabasesAPI.
		PostServicesDatabasesIdImportDump(ctx, "42").
		Body(openapiclient.HandlersDumpRestoreRequest{
			DestinationRef: openapiclient.PtrString("7/my-bucket"),
			ObjectKey:      openapiclient.PtrString(objectKey),
			Confirm:        openapiclient.PtrString("yes"),
		}).
		Execute(); err != nil {
		t.Fatalf("the confirm must not fail: %v", err)
	}

	if len(calls) != 3 || calls[0] != "dialog" || calls[1] != "upload" || calls[2] != "confirm" {
		t.Fatalf("calls = %v, want [dialog upload confirm]", calls)
	}
	if !bytes.Equal(gotUploadBytes, dumpBytes) {
		t.Fatalf("the upload carried %d bytes, want the dump's %d", len(gotUploadBytes), len(dumpBytes))
	}
	if gotUploadQuery != "destination_ref=7%2Fmy-bucket&object_key=managed-db-dumps%2Fimports%2Fdb-42-staging.dump" {
		t.Errorf("upload query = %q, want the dialog's destination_ref and object_key echoed", gotUploadQuery)
	}
	wantConfirm := map[string]interface{}{
		"confirm":         "yes",
		"destination_ref": "7/my-bucket",
		"object_key":      objectKey,
	}
	for k, want := range wantConfirm {
		if gotConfirmBody[k] != want {
			t.Errorf("confirm body[%q] = %v, want %v", k, gotConfirmBody[k], want)
		}
	}
}

// TestImportDumpRefusalWithoutDialogSurfaces — a 409 that is a refusal and
// not a dialog (no upload handle) must come back to the caller as the
// error, not as a panic in the example's dialog-reading step.
func TestImportDumpRefusalWithoutDialogSurfaces(t *testing.T) {
	words := "dumprestore: the target database is not idle — an import needs a database that is not in use"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"` + words + `"}`))
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.
		PostServicesDatabasesIdImportDump(context.Background(), "42").
		Body(openapiclient.HandlersDumpRestoreRequest{DestinationRef: openapiclient.PtrString("7/my-bucket")}).
		Execute()
	if err == nil {
		t.Fatal("the refusal must be an error")
	}
	apiErr, ok := err.(*openapiclient.GenericOpenAPIError)
	if !ok {
		t.Fatalf("error type %T, want *GenericOpenAPIError", err)
	}
	dialog, _ := apiErr.Model().(map[string]interface{})
	if _, has := dialog["upload"]; has {
		t.Fatalf("a refusal must carry no upload handle, got %v", dialog["upload"])
	}
	if !strings.Contains(err.Error(), words) {
		t.Fatalf("Error() = %q, want the refusal words %q", err.Error(), words)
	}
}
