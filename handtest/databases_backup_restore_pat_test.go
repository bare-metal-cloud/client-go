package handtest

// databases_backup_restore_pat_test.go — BAR-18362 (BAR-5976 part 2) SDK
// proof: one program through client-go lists a database's backups and starts
// a restore. The typed list and backup-now legs were pinned by
// databases_backups_typed_test.go (BAR-11397) and the retention/forecast
// fields by databases_backups_retention_typed_test.go (BAR-17460); this file
// adds the leg the card names — the restore — riding a PAT (Bearer header
// from ContextAPIKeys, the BAR-11200 wiring) and the typed
// HandlersRestoreDatabaseRequest the regen carries:
//   1. GET /services/databases/{id}/backups decodes the typed rows and the
//      program picks the restorable archive's handle off the list
//      (destination_ref, object_key, digest, size) instead of typing it by
//      hand;
//   2. POST /services/databases/{id}/restore sends that handle plus a fresh
//      confirm (the API never mints one) as the typed request body and
//      decodes the handler's 202 answer — copied from what
//      web/backend/handlers/databases_verbs.go RestoreDatabase actually
//      answers: {"message":"Restore started","database_id":7,"job_id":...};
//   3. the typed body marshals exactly the five fields it was given on the
//      wire — confirm, destination_ref, digest, object_key, size — with the
//      unset sizing_mode dropped by omitempty (a hand-written map or a
//      regenerated field rename breaks here).

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sort"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

const (
	restoreDBID      = "7"
	restoreToken     = "pat-backup-restore"
	restoreJobID     = "job-7-restore-1"
	restoreListReply = `{"backups":[` +
		`{"taken_at":"2026-12-29T03:00:00Z","destination_ref":"vault-rental-42",` +
		`"object_key":"inst7/pg/20261229T030000.dump","digest":"sha256:feed42",` +
		`"kind":"scheduled","version":"16.3","size_bytes":3221225472,"restorable":true},` +
		`{"taken_at":"2026-12-28T03:00:00Z","destination_ref":"vault-rental-42",` +
		`"object_key":"inst7/pg/20261228T030000.dump","digest":"sha256:beef28",` +
		`"kind":"scheduled","version":"16.3","size_bytes":3113851289,"restorable":false}]}`

	// The exact 202 body the backend restore door answers (databases_verbs.go
	// RestoreDatabase: StatusAccepted + message/database_id/job_id).
	restoreStartedReply = `{"message":"Restore started","database_id":7,"job_id":"` + restoreJobID + `"}`
)

func TestBackupsListThenRestoreThroughSDK(t *testing.T) {
	var (
		listAuth, restoreAuth string
		restoreBody           string
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/services/databases/"+restoreDBID+"/backups":
			listAuth = r.Header.Get("Authorization")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(restoreListReply))
		case r.Method == http.MethodPost && r.URL.Path == "/services/databases/"+restoreDBID+"/restore":
			restoreAuth = r.Header.Get("Authorization")
			restoreBody = string(b)
			w.WriteHeader(http.StatusAccepted)
			_, _ = w.Write([]byte(restoreStartedReply))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	client := patClient(srv.URL)
	ctx := patCtx(restoreToken)

	// 1. The list leg rides the PAT and decodes the typed rows.
	list, httpResp, err := client.DatabasesAPI.
		GetServicesDatabasesIdBackups(ctx, restoreDBID).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.Equal(t, "Bearer "+restoreToken, listAuth, "the list must carry the PAT as a Bearer header")
	require.NotNil(t, list.Backups)
	require.Len(t, list.Backups, 2)

	var pick *openapiclient.HandlersDatabaseBackupView
	for i := range list.Backups {
		if b := &list.Backups[i]; b.Restorable != nil && *b.Restorable {
			pick = b
			break
		}
	}
	require.NotNil(t, pick, "the program must find the restorable archive on the list")

	// 2. The restore leg: the archive handle comes off the list row, the
	//    confirm is fresh (the API never mints one), and the body is the
	//    typed HandlersRestoreDatabaseRequest — no hand-written map.
	req := openapiclient.NewHandlersRestoreDatabaseRequest()
	req.SetDestinationRef(*pick.DestinationRef)
	req.SetObjectKey(*pick.ObjectKey)
	req.SetDigest(*pick.Digest)
	req.SetSize(strconv.FormatInt(*pick.SizeBytes, 10))
	req.SetConfirm("RESTORE " + restoreJobID)

	started, httpResp, err := client.DatabasesAPI.
		PostServicesDatabasesIdRestore(ctx, restoreDBID).
		Request(*req).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.Equal(t, "Bearer "+restoreToken, restoreAuth, "the restore must carry the same PAT as a Bearer header")

	// The handler's 202 answer decodes: what started, on which database,
	// and the job a customer tracks the restore by.
	require.Equal(t, "Restore started", started["message"])
	require.Equal(t, float64(7), started["database_id"])
	require.Equal(t, restoreJobID, started["job_id"])

	// 3. The typed body marshals exactly the five given fields on the wire
	//    (sizing_mode unset → dropped by omitempty).
	var wire map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(restoreBody), &wire))
	got := make([]string, 0, len(wire))
	for k := range wire {
		got = append(got, k)
	}
	sort.Strings(got)
	require.Equal(t, []string{"confirm", "destination_ref", "digest", "object_key", "size"}, got,
		"the restore body must be the typed request's exact fields")
	require.Equal(t, *pick.DestinationRef, wire["destination_ref"])
	require.Equal(t, *pick.ObjectKey, wire["object_key"])
	require.Equal(t, *pick.Digest, wire["digest"])
	require.Equal(t, strconv.FormatInt(*pick.SizeBytes, 10), wire["size"])
	require.Equal(t, "RESTORE "+restoreJobID, wire["confirm"])
}
