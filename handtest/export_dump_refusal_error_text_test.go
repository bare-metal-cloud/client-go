package handtest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// export_dump_refusal_error_text_test.go — BAR-10550 (the BAR-8277 walk
// finding): the dump-export status gate answers 409 while the swagger
// declares the refusal as 422, so the generated Execute has no 409 decode
// branch and the error fell through to the bare status ("409 Conflict"),
// with the typed words the API answered with dropped — reachable only via
// Body(). The regen patch (scripts/patch_undocumented_error_status.py,
// run by generate.sh) folds the body's {"error": ...} words into the
// undocumented-status constructor via foldErrorStatus; these tests pin it.
//
// This file lives in handtest/ because scripts/generate.sh wipes the
// generated layout (root *.go, api/, docs/, test/) but never this
// directory — the tests must survive the next regeneration and fail the
// regen build if the patch is ever lost.

const dumpRefusalWords = "dumprestore: the target database is not running — reset+restore need the live database; a failed upgrade recovers through the engine lane, not this verb (status=backing_up)"

func newExportDumpStub(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/services/databases/42/export-dump" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func exportDumpCall(t *testing.T, serverURL string) error {
	t.Helper()
	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: serverURL}}
	client := openapiclient.NewAPIClient(cfg)
	_, _, err := client.DatabasesAPI.PostServicesDatabasesIdExportDump(context.Background(), "42").Execute()
	return err
}

// TestExportDump409CarriesWords — the walk scenario: the door answers 409
// with {"error": "<words>"} (the status-gate refusal) but the spec declares
// no 409 for the route, so the response lands in the undocumented-status
// constructor. Error() must carry the words, with the status kept as the
// prefix so the caller can still tell refusal from transport failure.
func TestExportDump409CarriesWords(t *testing.T) {
	body, err := json.Marshal(map[string]string{"error": dumpRefusalWords})
	if err != nil {
		t.Fatalf("marshal refusal body: %v", err)
	}
	server := newExportDumpStub(t, http.StatusConflict, string(body))
	defer server.Close()

	apiErr := exportDumpCall(t, server.URL)
	if apiErr == nil {
		t.Fatal("the refusal must be an error")
	}
	if !strings.Contains(apiErr.Error(), dumpRefusalWords) {
		t.Fatalf("Error() = %q, want it to carry the refusal words %q", apiErr.Error(), dumpRefusalWords)
	}
	if !strings.HasPrefix(apiErr.Error(), "409 ") {
		t.Errorf("Error() = %q, want the status kept as prefix", apiErr.Error())
	}
}

// TestExportDump409EmptyBodyStaysBare — a refusal with no JSON body (an
// empty 409) must not invent words: Error() stays the bare status.
func TestExportDump409EmptyBodyStaysBare(t *testing.T) {
	server := newExportDumpStub(t, http.StatusConflict, "")
	defer server.Close()

	apiErr := exportDumpCall(t, server.URL)
	if apiErr == nil {
		t.Fatal("the refusal must be an error")
	}
	if apiErr.Error() != "409 Conflict" {
		t.Fatalf("Error() = %q, want the bare %q for an empty body", apiErr.Error(), "409 Conflict")
	}
}

// TestExportDumpNonJSONBodyStaysBare — an undocumented status carrying a
// non-JSON body (a proxy's HTML error page) must surface the bare status,
// never raw HTML in Error().
func TestExportDumpNonJSONBodyStaysBare(t *testing.T) {
	server := newExportDumpStub(t, http.StatusBadGateway, "<html>bad gateway</html>")
	defer server.Close()

	apiErr := exportDumpCall(t, server.URL)
	if apiErr == nil {
		t.Fatal("the failure must be an error")
	}
	if apiErr.Error() != "502 Bad Gateway" {
		t.Fatalf("Error() = %q, want the bare %q for a non-JSON body", apiErr.Error(), "502 Bad Gateway")
	}
}

// TestExportDump202Accepted — the clean half of the proof: a database
// whose row is running gets the typed job-accepted envelope (the same 202
// the CLI shows), decoded into the freeform map, with no error.
func TestExportDump202Accepted(t *testing.T) {
	server := newExportDumpStub(t, http.StatusAccepted, `{"message":"Dump export started","database_id":42,"job_id":"job-123","object_key":"dumps/db-42.dump","status":"backing_up"}`)
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	resp, _, err := client.DatabasesAPI.PostServicesDatabasesIdExportDump(context.Background(), "42").Execute()
	if err != nil {
		t.Fatalf("the accepted export must not be an error: %v", err)
	}
	if resp["job_id"] != "job-123" {
		t.Fatalf("job_id = %v, want %q", resp["job_id"], "job-123")
	}
	if resp["status"] != "backing_up" {
		t.Fatalf("status = %v, want %q", resp["status"], "backing_up")
	}
}
