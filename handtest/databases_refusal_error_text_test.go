package handtest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
// Branch topology note: the backend's 422 declaration (BAR-8878) rides the
// backend branch; client-go regenerates from dev-release, so this client
// declares map branches for 400 and 409 only. The 400 branch is the same
// template shape the 422 branch will take once the spec lands and the next
// regen emits it — TestDatabasesCreate400ErrorCarriesWords pins the patch
// on that branch TODAY. The 422 test pins what a caller holds at every
// stage: Body() always carries the words; Error() gains them when the 422
// branch is generated.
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

// TestDatabasesCreate422RefusalBodyCarriesWords — the refusal status as the
// wire carries it. Body() must carry the refusal words at every stage
// (before and after the 422 branch is generated); Error() reports the 422
// status class so the caller can tell refusal from transport failure.
func TestDatabasesCreate422RefusalBodyCarriesWords(t *testing.T) {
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
}
