package handtest

// databases_backups_pause_typed_test.go — BAR-19248 (BAR-5974 part: client-go legs)
// SDK leg for the backups pause/resume doors, built to Imran's ruled contract
// (BAR-19235, 30 Dec 20:06): POST /services/databases/:id/backups/pause and
// .../resume, maintainer tier, both idempotent 200, answers carrying
// `backups_paused: {by, by_name, at} | null`, 409 `backups_not_enabled` when
// the database has backups off. These pins decode the ruled wire shapes into
// the typed models, so a spec regression back to untyped shapes fails here.
//
// The backend branch (bar-18365) had not landed its swagger when this was
// authored — the fixtures below come from the RULING, not from a handler
// branch (L64a33's usual source); when bar-18365 lands, the hourly generate
// job regenerates from the backend's own spec and these pins must still pass.
//   1. pause decodes the stored verdict typed (by/by_name/at) and sends no body;
//   2. resume after the pause — and resume when not paused — answers
//      `backups_paused: null` and the model decodes it as nil;
//   3. 409 backups_not_enabled surfaces the server's refusal verbatim;
//   4. the generated contract itself stays typed (openapi.yaml + model files).

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// pauseSeen is the last request a pause stub observed.
type pauseSeen struct{ method, path, body string }

func pauseRead(r *http.Request) pauseSeen {
	raw, _ := io.ReadAll(r.Body)
	return pauseSeen{method: r.Method, path: r.URL.Path, body: string(raw)}
}

func pauseStub(t *testing.T, status int, body string) (*httptest.Server, *pauseSeen) {
	t.Helper()
	var seen pauseSeen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = pauseRead(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &seen
}

//  1. The pause answer decodes the stored verdict typed: who paused (the id
//     and the display name resolved at read time) and when. The door takes no
//     request body. A repeat pause answers the FIRST pauser (BAR-19235 D2) —
//     the same shape, so the same decode covers it.
func TestPauseBackupsDecodesTypedVerdict(t *testing.T) {
	srv, seen := pauseStub(t, http.StatusOK,
		`{"backups_paused":{"by":42,"by_name":"Mithu","at":"2026-12-30T20:06:00Z"}}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		PostServicesDatabasesIdBackupsPause(patCtx("pat_test"), 7).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.Equal(t, http.MethodPost, seen.method)
	require.Equal(t, "/services/databases/7/backups/pause", seen.path)
	require.Equal(t, "", seen.body, "the pause door takes no request body")

	require.NotNil(t, resp.BackupsPaused, "the verdict must decode as a typed model")
	require.NotNil(t, resp.BackupsPaused.By)
	require.Equal(t, int32(42), *resp.BackupsPaused.By)
	require.NotNil(t, resp.BackupsPaused.ByName)
	require.Equal(t, "Mithu", *resp.BackupsPaused.ByName)
	require.NotNil(t, resp.BackupsPaused.At)
	require.True(t, resp.BackupsPaused.At.Equal(time.Date(2026, 12, 30, 20, 6, 0, 0, time.UTC)),
		"at decodes as RFC3339: got %v", resp.BackupsPaused.At)
}

//  2. Every resume answer carries `backups_paused: null`: after the pause is
//     cleared, and idempotently when the database was never paused
//     (BAR-19235 sub-point a). The typed model decodes null as nil.
func TestResumeBackupsAnswersNullVerdict(t *testing.T) {
	srv, seen := pauseStub(t, http.StatusOK, `{"backups_paused":null}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		PostServicesDatabasesIdBackupsResume(patCtx("pat_test"), 7).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.Equal(t, http.MethodPost, seen.method)
	require.Equal(t, "/services/databases/7/backups/resume", seen.path)

	require.Nil(t, resp.BackupsPaused,
		"a cleared pause answers null and the model must decode it as nil, not the zero verdict")
	require.False(t, resp.HasBackupsPaused())
}

//  3. Pausing a database with backups off refuses 409 backups_not_enabled
//     (nothing to pause) and the refusal words surface through Error()
//     verbatim — the wire break BAR-10527 hid from a permissive decoder.
func TestPauseBackupsRefusalVerbatim(t *testing.T) {
	srv, _ := pauseStub(t, http.StatusConflict, `{"error":"backups_not_enabled"}`)
	client := patClient(srv.URL)

	_, _, err := client.DatabasesAPI.
		PostServicesDatabasesIdBackupsPause(patCtx("pat_test"), 7).
		Execute()
	require.Error(t, err)
	require.Contains(t, err.Error(), "backups_not_enabled")
}

//  4. The generated contract itself must stay typed: api/openapi.yaml
//     declares both doors and the verdict schema, and the generated Go model
//     files exist.
func TestPauseResumeOpsDeclareTypedSchemas(t *testing.T) {
	b, err := os.ReadFile("../api/openapi.yaml")
	require.NoError(t, err)
	raw := string(b)
	require.Contains(t, raw, "handlers.backupsPausedVerdict")
	require.Contains(t, raw, "handlers.databaseBackupsPauseResponse")
	require.Contains(t, raw, "PostServicesDatabasesIdBackupsPause")
	require.Contains(t, raw, "PostServicesDatabasesIdBackupsResume")

	for _, f := range []string{
		"../model_handlers_backups_paused_verdict.go",
		"../model_handlers_database_backups_pause_response.go",
	} {
		_, err := os.Stat(f)
		require.NoError(t, err, "generated typed model missing: %s", f)
	}
}
