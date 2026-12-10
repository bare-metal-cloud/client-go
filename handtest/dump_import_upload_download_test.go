package handtest

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// dump_import_upload_download_test.go — BAR-11151 (the BAR-8277 walk
// finding): the Go SDK could not finish a dump import (the staging upload
// route PUT /services/databases/{id}/import-dump/upload reached the SDK
// without a body parameter — the backend annotation has @Accept
// octet-stream but no @Param body, so swag dropped the bytes and the
// generated method sent nothing), and could not read a streamed export
// (GET .../export-dump/{job}/download answers 200 with the dump's raw
// bytes since backend#5593, but the SDK decoded the old presigned-URL
// envelope).
//
// scripts/normalize-spec.py defect 6 backfills the binary body for every
// operation that declares application/octet-stream but no body parameter,
// so the generator emits .Body(*os.File) — streamed by the runtime, never
// buffered whole — and octet-stream as the Content-Type.
//
// This file lives in handtest/ because scripts/generate.sh wipes the
// generated layout (root *.go, api/, docs/, test/) but never this
// directory — the tests must survive the next regeneration and fail the
// regen build if the backfill is ever lost.

// dumpBytes is binary on purpose (0x00 and 0xFF, not valid UTF-8): a body
// round-tripped through a string/JSON layer would corrupt it.
var dumpBytes = func() []byte {
	b := make([]byte, 64*1024)
	for i := range b {
		b[i] = byte(i % 256)
	}
	return b
}()

// TestImportDumpUploadSendsExactBytes — the whole second phase of an
// import driven from the SDK: open the dump file, PUT it to the staging
// door the first POST's dialog offered. The stub checks the wire shape:
// exact bytes, octet-stream, and the dialog's destination_ref/object_key
// echoed as query parameters.
func TestImportDumpUploadSendsExactBytes(t *testing.T) {
	var gotBody []byte
	var gotQuery, gotContentType string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/services/databases/42/import-dump/upload" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		gotQuery = r.URL.RawQuery
		gotContentType = r.Header.Get("Content-Type")
		if r.Header.Get("X-Org-ID") != "org-1" {
			t.Errorf("X-Org-ID = %q, want %q (by-id calls carry the tenancy headers)", r.Header.Get("X-Org-ID"), "org-1")
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"staged","bytes":65536}`))
	}))
	defer server.Close()

	dump := writeDumpFile(t, dumpBytes)
	defer os.Remove(dump.Name())
	defer dump.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	cfg.DefaultHeader["X-Org-ID"] = "org-1"
	client := openapiclient.NewAPIClient(cfg)

	resp, _, err := client.DatabasesAPI.
		PutServicesDatabasesIdImportDumpUpload(context.Background(), "42").
		DestinationRef("7/my-bucket").
		ObjectKey("dumps/staging/db-42.dump").
		Body(dump).
		Execute()
	if err != nil {
		t.Fatalf("the staging upload must not be an error: %v", err)
	}
	if resp["status"] != "staged" {
		t.Fatalf("status = %v, want %q", resp["status"], "staged")
	}
	if !bytes.Equal(gotBody, dumpBytes) {
		t.Fatalf("the upload must carry the dump's exact bytes: sent %d bytes, got %d, equal=%v", len(dumpBytes), len(gotBody), bytes.Equal(gotBody, dumpBytes))
	}
	if gotContentType != "application/octet-stream" {
		t.Errorf("Content-Type = %q, want application/octet-stream", gotContentType)
	}
	if gotQuery != "destination_ref=7%2Fmy-bucket&object_key=dumps%2Fstaging%2Fdb-42.dump" {
		t.Errorf("query = %q, want the dialog's destination_ref and object_key echoed", gotQuery)
	}
}

// TestImportDumpUploadRequiresBody — the bytes are the whole point of the
// verb: without .Body(...) the call must refuse client-side (the spec
// marks the body required) instead of staging an empty file.
func TestImportDumpUploadRequiresBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a body-less upload must not reach the API")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.
		PutServicesDatabasesIdImportDumpUpload(context.Background(), "42").
		DestinationRef("7/my-bucket").
		ObjectKey("dumps/staging/db-42.dump").
		Execute()
	if err == nil {
		t.Fatal("the body-less upload must be an error")
	}
	if !strings.Contains(err.Error(), "body is required") {
		t.Fatalf("Error() = %q, want the client-side refusal words %q", err.Error(), "body is required")
	}
}

// TestExportDumpDownloadReturnsBytes — BAR-11151's second gap: since
// backend#5593 the download answers 200 with the dump's raw bytes, and
// Execute must hand them back as a file the caller hashes against the
// job's digest. The stub serves a binary body; the test round-trips it
// byte for byte and computes the sha256 the caller would compare.
func TestExportDumpDownloadReturnsBytes(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/services/databases/42/export-dump/job-1/download" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(dumpBytes)
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	file, _, err := client.DatabasesAPI.
		GetServicesDatabasesIdExportDumpJobDownload(context.Background(), "42", "job-1").
		Execute()
	if err != nil {
		t.Fatalf("the finished job's download must not be an error: %v", err)
	}
	defer os.Remove(file.Name())

	got, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read the returned file: %v", err)
	}
	if !bytes.Equal(got, dumpBytes) {
		t.Fatalf("the downloaded bytes must equal the dump: got %d bytes, want %d", len(got), len(dumpBytes))
	}
	sum := sha256.Sum256(got)
	if got := hex.EncodeToString(sum[:]); got != mustSha256Hex(t, dumpBytes) {
		t.Fatalf("sha256 = %s, want %s", got, mustSha256Hex(t, dumpBytes))
	}
}

// TestExportDumpDownloadRefusalCarriesWords — a download refused by the
// status gate (job not ready) answers 409 with {"error": ...}; Error()
// must carry the words so a caller can tell refusal from transport
// failure.
func TestExportDumpDownloadRefusalCarriesWords(t *testing.T) {
	words := "dumprestore: the dump for this job is not ready — poll the export job and download when it reports ready"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/services/databases/42/export-dump/job-1/download" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"` + words + `"}`))
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.
		GetServicesDatabasesIdExportDumpJobDownload(context.Background(), "42", "job-1").
		Execute()
	if err == nil {
		t.Fatal("the refusal must be an error")
	}
	if !strings.Contains(err.Error(), words) {
		t.Fatalf("Error() = %q, want it to carry the refusal words %q", err.Error(), words)
	}
}

// writeDumpFile writes the payload to a temp file and hands back the open
// *os.File: the SDK method streams a file, the way a customer holds a dump.
func writeDumpFile(t *testing.T, data []byte) *os.File {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "dump-*.bin")
	if err != nil {
		t.Fatalf("create temp dump: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatalf("write temp dump: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp dump: %v", err)
	}
	r, err := os.Open(f.Name())
	if err != nil {
		t.Fatalf("reopen temp dump: %v", err)
	}
	return r
}

func mustSha256Hex(t *testing.T, data []byte) string {
	t.Helper()
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
