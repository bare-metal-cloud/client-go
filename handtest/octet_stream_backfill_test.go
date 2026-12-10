package handtest

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// octet_stream_backfill_test.go — BAR-11151 re-review: the normalize-spec
// defect-6 backfill does not only fix the dump staging upload. Four routes
// declare `consumes: ["application/octet-stream"]` with no body parameter
// (swag drops the body when the annotation has @Accept octet-stream
// without @Param body); without the backfill each generated method sends
// no bytes at all. The dump upload has its own file; these pin the other
// three: each must stream the caller's file's exact bytes as
// application/octet-stream, and refuse client-side without a body.

// backfillBytes is small binary noise (invalid UTF-8 on purpose): a body
// round-tripped through a string layer would corrupt it.
var backfillBytes = []byte{0x00, 0xFF, 0x10, 0xFE, 0x7F, 0x80, 0x42, 0xC3}

// runBackfillCase streams the payload through the given request builder
// against a stub that checks method, path, content type and exact bytes.
func runBackfillCase(t *testing.T, wantMethod, wantPath string, build func(client *openapiclient.APIClient, f *os.File) error) {
	t.Helper()

	var gotMethod, gotPath, gotContentType string
	var gotBody []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath, gotContentType = r.Method, r.URL.Path, r.Header.Get("Content-Type")
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer server.Close()

	f, err := os.CreateTemp(t.TempDir(), "bytes-*.bin")
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	if _, err := f.Write(backfillBytes); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}
	r, err := os.Open(f.Name())
	if err != nil {
		t.Fatalf("reopen temp file: %v", err)
	}
	defer os.Remove(r.Name())
	defer r.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	if err := build(openapiclient.NewAPIClient(cfg), r); err != nil {
		t.Fatalf("the upload must not fail: %v", err)
	}

	if gotMethod != wantMethod || gotPath != wantPath {
		t.Errorf("wire = %s %s, want %s %s", gotMethod, gotPath, wantMethod, wantPath)
	}
	if gotContentType != "application/octet-stream" {
		t.Errorf("Content-Type = %q, want application/octet-stream (the spec's consumes)", gotContentType)
	}
	if !bytes.Equal(gotBody, backfillBytes) {
		t.Fatalf("the call must carry the file's exact bytes: sent %d, got %d, equal=%v", len(backfillBytes), len(gotBody), bytes.Equal(gotBody, backfillBytes))
	}
}

// TestAgentSupportBundleUploadSendsBytes — POST /agent/support/bundles
// (api_agent_service.go) needs the backfilled body: the handler reads the
// raw stream on the backend, so the SDK must send the file's bytes.
func TestAgentSupportBundleUploadSendsBytes(t *testing.T) {
	runBackfillCase(t, http.MethodPost, "/agent/support/bundles", func(client *openapiclient.APIClient, f *os.File) error {
		_, _, err := client.AgentServiceAPI.
			PostAgentSupportBundles(context.Background()).
			XBMCAgentID("agent-9").
			XBMCTs("1733827200").
			XBMCNonce("nonce-1").
			XBMCSig("sig-1").
			Body(f).
			Execute()
		return err
	})
}

// TestAgentSupportBundleUploadRequiresBody — the backfilled body is
// required: without .Body(...) the call refuses client-side.
func TestAgentSupportBundleUploadRequiresBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a body-less support-bundle upload must not reach the API")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	_, _, err := openapiclient.NewAPIClient(cfg).AgentServiceAPI.
		PostAgentSupportBundles(context.Background()).
		XBMCAgentID("agent-9").
		XBMCTs("1733827200").
		XBMCNonce("nonce-1").
		XBMCSig("sig-1").
		Execute()
	if err == nil || !strings.Contains(err.Error(), "body is required") {
		t.Fatalf("err = %v, want the client-side refusal %q", err, "body is required")
	}
}

// TestEdgeGitReceivePackSendsBytes — POST /git/edge/{org}/{project}/{repo}/git-receive-pack
// (api_edge_git.go): a git push is a packfile stream; without the
// backfill the SDK pushed nothing.
func TestEdgeGitReceivePackSendsBytes(t *testing.T) {
	runBackfillCase(t, http.MethodPost, "/git/edge/7/12/sites-site.git/git-receive-pack", func(client *openapiclient.APIClient, f *os.File) error {
		_, _, err := client.EdgeGitAPI.
			PostGitEdgeOrgIdProjectIdRepoRefGitReceivePack(context.Background(), 7, 12, "sites-site.git").
			Body(f).
			Execute()
		return err
	})
}

// TestEdgeGitReceivePackRequiresBody — same refusal law as the other
// backfilled uploads.
func TestEdgeGitReceivePackRequiresBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a body-less git-receive-pack must not reach the API")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	_, _, err := openapiclient.NewAPIClient(cfg).EdgeGitAPI.
		PostGitEdgeOrgIdProjectIdRepoRefGitReceivePack(context.Background(), 7, 12, "sites-site.git").
		Execute()
	if err == nil || !strings.Contains(err.Error(), "body is required") {
		t.Fatalf("err = %v, want the client-side refusal %q", err, "body is required")
	}
}

// TestRunnerBlobPatchSendsBytes — PATCH /runner-runtime/runner-blob
// (api_runner.go): an artifact chunk lands through the signed blob URL;
// without the backfill the SDK sent an empty chunk.
func TestRunnerBlobPatchSendsBytes(t *testing.T) {
	runBackfillCase(t, http.MethodPatch, "/runner-runtime/runner-blob", func(client *openapiclient.APIClient, f *os.File) error {
		_, _, err := client.RunnerAPI.
			PatchRunnerRuntimeRunnerBlob(context.Background()).
			Sig("signed-blob-url-signature").
			Chunk(0).
			Body(f).
			Execute()
		return err
	})
}

// TestRunnerBlobPatchRequiresBody — an empty chunk must be impossible
// client-side.
func TestRunnerBlobPatchRequiresBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("a body-less runner-blob PATCH must not reach the API")
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	_, _, err := openapiclient.NewAPIClient(cfg).RunnerAPI.
		PatchRunnerRuntimeRunnerBlob(context.Background()).
		Sig("signed-blob-url-signature").
		Chunk(0).
		Execute()
	if err == nil || !strings.Contains(err.Error(), "body is required") {
		t.Fatalf("err = %v, want the client-side refusal %q", err, "body is required")
	}
}
