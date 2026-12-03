package handtest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// databases_refusal_error_text_test.go — BAR-8878 (the BAR-8277 walk
// finding): asking for a database with version "latest" is refused with a
// 422 whose body names the versions the engine offers
// ({"error": "<words>"}). The words must reach the SDK caller through
// err.Error() — not only through Body(): the generated client decodes the
// declared-as-map error response into a freeform map, and the generator's
// formatErrorMessage only reads RFC7807 Title/Detail, which a plain map
// never carries. The regen patch (scripts/patch_error_message.py, run by
// generate.sh) adds the error-text fallback; these tests pin it.
//
// Branch topology note: the backend's 422 declaration (BAR-8878) reached
// dev-release at 86cea806 (3 Dec 2026), but this client is generated from
// backend 392cb0b3 (2 Dec), where POST /services/databases declares map
// branches for 400 and 409 only. The 400 branch is the same template shape
// the 422 branch will take once the next regen (generate.yml) emits it —
// TestDatabasesCreate400ErrorCarriesWords pins the patch on that branch
// TODAY. The 422 test pins what a caller holds at every stage: Body()
// always carries the words; Error() keeps the status until the 422 branch
// is generated, then must carry the words — the test arms itself against
// spec/swagger.json, so the day the regen lands, it demands them without
// anyone editing it.
//
// This file lives in handtest/ because scripts/generate.sh wipes the
// generated layout (root *.go, api/, docs/, test/) but never this
// directory — the tests must survive the next regeneration and fail the
// regen build if the patch is ever lost.

const refusalWords = `database version "latest" is not offered for postgresql (offered versions: 16, 15, 14)`

func newDatabasesCreateStub(t *testing.T, status int, body string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/services/databases" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
}

func databasesCreateRequest() openapiclient.HandlersValidateDatabaseConfigRequest {
	return openapiclient.HandlersValidateDatabaseConfigRequest{
		Name:      openapiclient.PtrString("orders-db"),
		Type:      openapiclient.PtrString("postgresql"),
		ClusterId: openapiclient.PtrInt32(7),
		Version:   openapiclient.PtrString("latest"),
	}
}

// refusalBody renders the wire body the backend sends: {"error": "<words>"}.
func refusalBody(t *testing.T) string {
	t.Helper()
	raw, err := json.Marshal(map[string]string{"error": refusalWords})
	if err != nil {
		t.Fatalf("marshal refusal body: %v", err)
	}
	return string(raw)
}

// TestDatabasesCreate400ErrorCarriesWords — the declared map-error branch
// (400 today; the 422 refusal branch takes the identical shape once the
// spec lands and the client regenerates). The patched formatErrorMessage
// must surface the body's error text through Error().
func TestDatabasesCreate400ErrorCarriesWords(t *testing.T) {
	server := newDatabasesCreateStub(t, http.StatusBadRequest, refusalBody(t))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.PostServicesDatabases(context.Background()).
		Request(databasesCreateRequest()).Execute()

	if err == nil {
		t.Fatal("the refusal must be an error")
	}
	if !strings.Contains(err.Error(), refusalWords) {
		t.Fatalf("Error() = %q, want it to carry the refusal words %q", err.Error(), refusalWords)
	}
	if !strings.HasPrefix(err.Error(), "400 ") {
		t.Errorf("Error() = %q, want the status kept as prefix", err.Error())
	}
}

// The fallback is scoped to plain-map bodies: a map with no "error" key
// keeps the generator's status-only Error() (no invented words).
func TestDatabasesCreate400ErrorWithoutErrorKeyStaysStatusOnly(t *testing.T) {
	server := newDatabasesCreateStub(t, http.StatusBadRequest, `{"detail":"no words"}`)
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.PostServicesDatabases(context.Background()).
		Request(databasesCreateRequest()).Execute()

	if err == nil {
		t.Fatal("the refusal must be an error")
	}
	if strings.Contains(err.Error(), "no words") {
		t.Fatalf("Error() = %q; a body without an error key must not invent words", err.Error())
	}
}

// specDeclares422MapBranch reports whether the vendored spec already
// declares the 422 response on POST /services/databases — the mapped-error
// branch whose generation makes Error() carry the refusal words. The file
// is checked in, so an unreadable or malformed spec is a hard failure.
func specDeclares422MapBranch(t *testing.T) bool {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "spec", "swagger.json"))
	if err != nil {
		t.Fatalf("read spec/swagger.json: %v", err)
	}
	var spec struct {
		Paths map[string]struct {
			Post struct {
				Responses map[string]json.RawMessage `json:"responses"`
			} `json:"post"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse spec/swagger.json: %v", err)
	}
	path, ok := spec.Paths["/services/databases"]
	if !ok {
		t.Fatalf("spec/swagger.json declares no /services/databases path")
	}
	_, declared := path.Post.Responses["422"]
	return declared
}

// TestDatabasesCreate422BodyCarriesWordsAndErrorKeepsStatus — the refusal
// status as the wire carries it. Body() must carry the refusal words at
// every stage (before and after the 422 branch is generated); Error()
// reports the 422 status class so the caller can tell refusal from
// transport failure. Self-arming (BAR-9352 r1): this client predates the
// 422 declaration, so Error() is status-only today; the moment
// spec/swagger.json declares the 422 branch and the regen emits it, the
// same test requires the refusal words in Error() as well.
func TestDatabasesCreate422BodyCarriesWordsAndErrorKeepsStatus(t *testing.T) {
	server := newDatabasesCreateStub(t, http.StatusUnprocessableEntity, refusalBody(t))
	defer server.Close()

	cfg := openapiclient.NewConfiguration()
	cfg.Servers = openapiclient.ServerConfigurations{{URL: server.URL}}
	client := openapiclient.NewAPIClient(cfg)

	_, _, err := client.DatabasesAPI.PostServicesDatabases(context.Background()).
		Request(databasesCreateRequest()).Execute()

	var apiErr interface{ Body() []byte }
	if err == nil {
		t.Fatal("the refusal must be an error")
	}
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v (%T), want an API error carrying Body()", err, err)
	}
	var decoded struct {
		Error string `json:"error"`
	}
	if decErr := json.Unmarshal(apiErr.Body(), &decoded); decErr != nil {
		t.Fatalf("Body() = %q is not the refusal JSON: %v", apiErr.Body(), decErr)
	}
	if decoded.Error != refusalWords {
		t.Fatalf("Body() error field = %q, want the refusal words %q", decoded.Error, refusalWords)
	}
	if !strings.Contains(err.Error(), "422") {
		t.Errorf("Error() = %q, want the 422 status kept", err.Error())
	}
	if specDeclares422MapBranch(t) && !strings.Contains(err.Error(), refusalWords) {
		t.Errorf("Error() = %q; the spec declares the 422 map branch, so Error() must carry the refusal words %q", err.Error(), refusalWords)
	}
}
