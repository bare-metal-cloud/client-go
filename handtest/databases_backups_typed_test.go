package handtest

// databases_backups_typed_test.go — BAR-11397 SDK leg: the backups doors
// once answered untyped map[string]interface{} (the spec carried no $ref),
// so a generated client could not type a single field of a customer's
// backups list — kind, taken-at, version, size, restorable, and the
// archive handle the restore-by-name flow needs. The backend named
// handlers.databaseBackupsListResponse (GET 200) and
// handlers.databaseBackupStartedResponse (POST 202) in the annotations;
// these pins decode a real wire answer into the typed models, so a spec
// regression back to untyped shapes fails here:
//   1. GET .../backups decodes rows into []HandlersDatabaseBackupView with
//      every customer-facing fact set;
//   2. an EMPTY list ({"backups":[]}) decodes to zero rows, not an error —
//      the empty law a customer's fresh service rides;
//   3. POST .../backups decodes the 202 into HandlersDatabaseBackupStarted
//      Response with the job reference a customer tracks the backup by.

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

func backupsStub(t *testing.T, status int, reply string) (*httptest.Server, *patSeen) {
	s := &patSeen{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		s.auth, s.body, s.method, s.path = r.Header.Get("Authorization"), string(b), r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(reply))
	}))
	t.Cleanup(srv.Close)
	return srv, s
}

// 1. The list answer decodes into the typed view: every fact the card
//    names (when taken, what kind, which version, size, restorable) plus
//    the archive handle restore-by-name rides.
func TestBackupsListDecodesTypedView(t *testing.T) {
	srv, _ := backupsStub(t, http.StatusOK, `{"backups":[{
		"taken_at":"2026-12-14T10:00:00Z",
		"verified_at":"2026-12-14T10:05:00Z",
		"destination_ref":"vault-rental-42",
		"object_key":"inst1/pg/20261214T100000.dump",
		"digest":"sha256:abc",
		"kind":"pre-upgrade",
		"version":"16.3",
		"size_bytes":3221225472,
		"restorable":true}]}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		GetServicesDatabasesIdBackups(context.Background(), "7").
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.IsType(t, new(openapiclient.HandlersDatabaseBackupsListResponse), resp,
		"the list answer must be the typed model, not a bare map")
	require.NotNil(t, resp.Backups, "backups must decode as the typed array, not a bare map")
	require.Len(t, resp.Backups, 1)

	row := resp.Backups[0]
	require.NotNil(t, row.Kind)
	require.Equal(t, "pre-upgrade", *row.Kind)
	require.NotNil(t, row.TakenAt)
	taken, err := time.Parse(time.RFC3339, *row.TakenAt)
	require.NoError(t, err)
	require.Equal(t, "2026-12-14T10:00:00Z", taken.UTC().Format(time.RFC3339))
	require.NotNil(t, row.VerifiedAt)
	require.NotNil(t, row.Version)
	require.Equal(t, "16.3", *row.Version)
	// size_bytes is 3 GiB — over 2^31 on purpose: the model must carry it
	// as int64 (the spec's format:"int64"), or the decode of the WHOLE list
	// fails ("cannot unmarshal number 3221225472 ... of type int32",
	// BAR-12266) and a customer cannot list a single backup.
	require.NotNil(t, row.SizeBytes)
	require.Equal(t, int64(3221225472), *row.SizeBytes)
	require.NotNil(t, row.Restorable)
	require.True(t, *row.Restorable)
	require.NotNil(t, row.DestinationRef)
	require.Equal(t, "vault-rental-42", *row.DestinationRef)
	require.NotNil(t, row.ObjectKey)
	require.Equal(t, "inst1/pg/20261214T100000.dump", *row.ObjectKey)
	require.NotNil(t, row.Digest)
	require.Equal(t, "sha256:abc", *row.Digest)
}

// 2. The empty law over the wire: a service with no backups answers
//    {"backups":[]} — zero rows, no error, and a caller reading Backups
//    sees an empty list, never a null-deref on the way.
func TestBackupsListEmptyDecodes(t *testing.T) {
	srv, seen := backupsStub(t, http.StatusOK, `{"backups":[]}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		GetServicesDatabasesIdBackups(patCtx("pat_test"), "7").
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.NotNil(t, resp.Backups)
	require.Empty(t, resp.Backups)
	require.Equal(t, "Bearer pat_test", seen.auth, "the PAT must ride the list call")
}

// 3. The on-demand trigger's 202 decodes into the typed start answer: the
//    job reference is a typed string field, the same id the job-updates
//    stream carries.
func TestBackupStartDecodesTypedAnswer(t *testing.T) {
	srv, _ := backupsStub(t, http.StatusAccepted,
		`{"message":"Backup started","job_id":"b0f2","database_id":7}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		PostServicesDatabasesIdBackups(context.Background(), "7").
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.NotNil(t, resp.JobId)
	require.Equal(t, "b0f2", *resp.JobId)
	require.NotNil(t, resp.DatabaseId)
	require.Equal(t, int32(7), *resp.DatabaseId)
	require.NotNil(t, resp.Message)
	require.Equal(t, "Backup started", *resp.Message)
}

// 4. The generated contract itself must stay typed: api/openapi.yaml (the
//    source the generator reads) must route both ops' answers at the typed
//    schemas, and the generated Go model files must exist — catching a
//    revert that only touched the spec (the handtests above would then
//    decode maps, but this pins the declared contract before that).
func TestBackupsOpsDeclareTypedResponses(t *testing.T) {
	b, err := os.ReadFile("../api/openapi.yaml")
	require.NoError(t, err)
	raw := string(b)
	require.Contains(t, raw, "handlers.databaseBackupsListResponse",
		"the list op must declare the typed response schema in api/openapi.yaml")
	require.Contains(t, raw, "handlers.databaseBackupStartedResponse",
		"the start op must declare the typed response schema in api/openapi.yaml")
	require.Contains(t, raw, "$ref: '#/components/schemas/handlers.databaseBackupView'",
		"the list rows must be the typed view schema, not a bare object")

	for _, f := range []string{
		"../model_handlers_database_backups_list_response.go",
		"../model_handlers_database_backup_view.go",
		"../model_handlers_database_backup_started_response.go",
	} {
		_, err := os.Stat(f)
		require.NoError(t, err, "generated typed model missing: %s", f)
	}
}
