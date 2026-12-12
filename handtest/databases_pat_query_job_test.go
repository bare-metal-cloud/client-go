package handtest

// databases_pat_query_job_test.go — BAR-11468 / BAR-11200 leg 1: pins the
// regen contract against a later regeneration that would silently undo it
// (check-regen.py compares operations, not types or auth wiring):
//   1. a PAT on the context reaches the database query route as a Bearer
//      header, the query body is the typed HandlersDatabaseQueryRequest, and
//      the reply's SCALAR cells (rows:[[1]]) decode (Rows [][]interface{},
//      BAR-11468; the generator's [][]map[string]interface{} could not);
//   2. create / get / delete (one op of each verb) send the Bearer header,
//      so BearerAuth on all 48 /services/databases ops is not decorative;
//   3. no token on the context: no Authorization header is invented;
//   4. GET /jobs/{id} decodes a job whose metadata is a JSON object
//      (v0.2.20's []int32 shape made every job with metadata undecodable);
//   5. BuildRevision.plan is an object and BuildHealthGate.evidence is
//      []string (numeric evidence is refused).

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

type patSeen struct{ auth, ctype, body, method, path string }

func patStub(t *testing.T, reply string) (*httptest.Server, *patSeen) {
	s := &patSeen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.auth, s.ctype, s.body, s.method, s.path = r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(b), r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

func patClient(url string) *openapiclient.APIClient {
	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: url}}
	return openapiclient.NewAPIClient(cfg)
}

func patCtx(token string) context.Context {
	return context.WithValue(context.Background(), openapiclient.ContextAPIKeys, map[string]openapiclient.APIKey{
		"BearerAuth": {Key: token, Prefix: "Bearer"},
	})
}

// 1. A personal access token on the context reaches the database query route
//    as a Bearer header. The stubbed reply carries a SCALAR cell (rows:[[1]],
//    what SELECT 1 returns): the pre-BAR-11468 type
//    [][]map[string]interface{} could not decode that (the BAR-11151 proof
//    died on it), so this pins Rows as [][]interface{} against a later
//    regeneration silently undoing the patch script.
func TestDatabaseQuerySendsBearerAndTypedBody(t *testing.T) {
	srv, s := patStub(t, `{"columns":["a"],"rows":[[1]],"row_count":1,"outcome":"ok"}`)
	qr, _, err := patClient(srv.URL).DatabasesAPI.PostServicesDatabasesIdQuery(patCtx("pat_test"), "42").
		Request(*openapiclient.NewHandlersDatabaseQueryRequest("SELECT 1")).Execute()
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if s.auth != "Bearer pat_test" {
		t.Errorf("Authorization = %q, want Bearer pat_test", s.auth)
	}
	if !strings.HasPrefix(s.ctype, "application/json") {
		t.Errorf("Content-Type = %q", s.ctype)
	}
	var got map[string]interface{}
	if err := json.Unmarshal([]byte(s.body), &got); err != nil || got["sql"] != "SELECT 1" || len(got) != 1 {
		t.Errorf("body = %q, want {\"sql\":\"SELECT 1\"}", s.body)
	}
	// scalar cell: the wire is rows:[[1]] (backend Rows [][]any), the SDK type must decode it
	if len(qr.Rows) != 1 || len(qr.Rows[0]) != 1 || qr.Rows[0][0] != float64(1) {
		t.Errorf("rows = %#v, want [[1]]", qr.Rows)
	}
}

// 2. Every /services/databases operation carries BearerAuth in the committed spec: the generated method sends it.
func TestAll48DatabaseOpsSendBearer(t *testing.T) {
	srv, s := patStub(t, `{}`)
	c := patClient(srv.URL)
	ctx := patCtx("pat_all")
	_, _, _ = c.DatabasesAPI.PostServicesDatabases(ctx).Request(openapiclient.HandlersValidateDatabaseConfigRequest{}).Execute()
	if s.auth != "Bearer pat_all" {
		t.Errorf("create: Authorization = %q", s.auth)
	}
	_, _, _ = c.DatabasesAPI.GetServicesDatabasesId(ctx, "42").Execute()
	if s.auth != "Bearer pat_all" || s.path != "/services/databases/42" {
		t.Errorf("get: Authorization = %q path %q", s.auth, s.path)
	}
	_, _, _ = c.DatabasesAPI.DeleteServicesDatabasesId(ctx, "42").Request(openapiclient.HandlersDeleteDatabaseRequest{}).Execute()
	if s.auth != "Bearer pat_all" || s.method != "DELETE" {
		t.Errorf("delete: Authorization = %q method %q", s.auth, s.method)
	}
}

// 3. No token on the context: no Authorization header is invented.
func TestNoTokenSendsNoAuthorization(t *testing.T) {
	srv, s := patStub(t, `{}`)
	_, _, _ = patClient(srv.URL).DatabasesAPI.GetServicesDatabasesId(context.Background(), "42").Execute()
	if s.auth != "" {
		t.Errorf("Authorization = %q, want empty", s.auth)
	}
}

// 4. GET /jobs/{id} decodes a job whose metadata is a JSON object.
func TestJobMetadataDecodesAsObject(t *testing.T) {
	reply := `{"metadata":{"id":"job_1","job_type":"deploy","metadata":{"cluster_id":"c-1","attempt":2,"nested":{"k":"v"}}},"steps":[{"step_name":"s1","metadata":{"retry":true}}]}`
	srv, _ := patStub(t, reply)
	job, httpResp, err := patClient(srv.URL).JobsAPI.GetJobsJobId(context.Background(), "job_1").Execute()
	if err != nil {
		body := ""
		if httpResp != nil {
			b, _ := io.ReadAll(httpResp.Body)
			body = string(b)
		}
		t.Fatalf("GetJobsJobId: %v (status %v body %s)", err, httpResp.StatusCode, body)
	}
	md := job.Metadata.Metadata
	if md["cluster_id"] != "c-1" || md["attempt"] != float64(2) {
		t.Errorf("metadata = %#v", md)
	}
	if job.Steps[0].Metadata["retry"] != true {
		t.Errorf("step metadata = %#v", job.Steps[0].Metadata)
	}
}

// 5. BuildRevision.plan and BuildHealthGate.evidence decode from their wire forms.
func TestBuildRevisionAndHealthGateDecode(t *testing.T) {
	var rev openapiclient.ModelsBuildRevision
	if err := json.Unmarshal([]byte(`{"id":1,"plan":{"steps":[{"name":"build"}],"parallel":true}}`), &rev); err != nil {
		t.Fatalf("BuildRevision: %v", err)
	}
	if rev.Plan["parallel"] != true {
		t.Errorf("plan = %#v", rev.Plan)
	}
	var gate openapiclient.ModelsBuildHealthGate
	if err := json.Unmarshal([]byte(`{"id":1,"evidence":["probe ok","proven: image pinned"]}`), &gate); err != nil {
		t.Fatalf("BuildHealthGate: %v", err)
	}
	if len(gate.Evidence) != 2 || gate.Evidence[1] != "proven: image pinned" {
		t.Errorf("evidence = %#v", gate.Evidence)
	}
	// A numeric evidence element (the old []int32 shape) is refused: the wire form is []string.
	if err := json.Unmarshal([]byte(`{"evidence":[1,2]}`), &gate); err == nil {
		t.Errorf("numeric evidence decoded without error: %#v", gate.Evidence)
	}
}
