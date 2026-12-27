package handtest

// clusters_install_retry_test.go — BAR-16901 SDK leg: POST /clusters/:id/install
// (the platform install / recovery-retry door) carried no swagger annotation,
// so the generated SDK had no method for it — the CLI could retry with its own
// wire call, but a Go SDK caller could not start or retry an installation at
// all. The backend now annotates the operation (CookieAuth + BearerAuth, 202,
// optional handlers.ClusterInstallRetryBody) and this regeneration carries the
// generated method. The pins:
//   1. PostClustersIdInstall sends POST /clusters/{id}/install with a Bearer
//      PAT on the context and NO body (the plain retry) and decodes the 202's
//      job_id — compile-fails on a tree without the regenerated method;
//   2. the optional body sends the retry attachment's wire keys (job_id,
//      agent_updates) a console-minted retry carries.
// Red without the regen: the method (and the body model) do not exist on the
// pre-change tree, so the file does not compile. Green with it: both calls
// round-trip against the stub.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

func installStub(t *testing.T, reply string) (*httptest.Server, *patSeen) {
	s := &patSeen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.auth, s.ctype, s.body, s.method, s.path = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(b), r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

// 1. The plain retry: no body, Bearer header, 202 job_id decodes.
func TestPostClustersIdInstallPlainRetry(t *testing.T) {
	srv, s := installStub(t, `{"message":"Installation started","cluster_id":7,"job_id":"cluster-install-7-k3x","status":"error"}`)
	resp, httpResp, err := patClient(srv.URL).ClustersAPI.
		PostClustersIdInstall(patCtx("pat_install"), 7).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.Equal(t, "POST", s.method)
	require.Equal(t, "/clusters/7/install", s.path)
	require.Equal(t, "Bearer pat_install", s.auth)
	// An unset optional body goes out empty or as the generator's JSON null —
	// the backend parses both as an ordinary first click.
	require.Contains(t, []string{"", "null"}, strings.TrimSpace(s.body),
		"a plain retry must carry no retry attachment")
	require.Equal(t, "cluster-install-7-k3x", resp["job_id"])
}

//  2. The console-shaped retry: the optional body rides the wire keys the
//     acceptance gate reads.
func TestPostClustersIdInstallRetryBody(t *testing.T) {
	srv, s := installStub(t, `{"message":"Installation started","cluster_id":7,"job_id":"cluster-install-7-preflight","status":"error"}`)
	body := openapiclient.HandlersClusterInstallRetryBody{
		JobId: openapiclient.PtrString("cluster-install-7-preflight"),
		AgentUpdates: []openapiclient.HandlersGuardTokenRequest{{
			OpId:      openapiclient.PtrString("op-1"),
			MachineId: openapiclient.PtrString("vm-3"),
			OpName:    openapiclient.PtrString("install_k3s"),
			Kind:      openapiclient.PtrString("setup"),
			Nonce:     openapiclient.PtrString("n-1"),
			Signature: openapiclient.PtrString("c2ln"),
		}},
	}
	_, httpResp, err := patClient(srv.URL).ClustersAPI.
		PostClustersIdInstall(patCtx("pat_install"), 7).
		Body(body).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.True(t, strings.Contains(s.body, `"job_id":"cluster-install-7-preflight"`),
		"the retry body must carry job_id, got %q", s.body)
	require.True(t, strings.Contains(s.body, `"agent_updates":[{`),
		"the retry body must carry agent_updates, got %q", s.body)
	require.True(t, strings.Contains(s.body, `"machine_id":"vm-3"`),
		"the token row must keep its wire keys, got %q", s.body)
}
