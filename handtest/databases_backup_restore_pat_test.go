package handtest

// databases_backup_restore_pat_test.go — BAR-18362 (BAR-5976 part 2) SDK
// proof: one program through client-go lists a database's backups and starts
// a restore. The typed list and backup-now legs were pinned by
// databases_backups_typed_test.go (BAR-11397) and the retention/forecast
// fields by databases_backups_retention_typed_test.go (BAR-17460); this file
// adds the leg the card names — the restore — riding a PAT (Bearer header
// from ContextAPIKeys, the BAR-11200 wiring) and the typed
// HandlersRestoreDatabaseRequest the regen carries:
//  1. GET /services/databases/{id}/backups decodes the typed rows and the
//     program picks the restorable archive's handle off the list
//     (destination_ref, object_key, digest) instead of typing it by hand;
//  2. POST /services/databases/{id}/restore sends that handle plus a fresh
//     confirm (the API never mints one) as the typed request body and
//     decodes the handler's 202 answer — copied from what
//     web/backend/handlers/databases_verbs.go RestoreDatabase actually
//     answers: {"message":"Restore started","database_id":7,"job_id":...};
//  3. the typed body marshals exactly the four fields it was given on the
//     wire — confirm, destination_ref, digest, object_key — with the unset
//     sizing_mode and size dropped by omitempty. The door's sizing law
//     (validateRestoreSizing, issue #2676) refuses a size with no
//     sizing_mode with 400, so an engine-default restore names no size at
//     all — the review's r1 finding (BAR-19294).
//
// The stub is not a yes-man (lesson Ld0421): its restore door mirrors the
// door's own request-field refusals in the door's order and answers the
// door's exact 400 messages — missing archive handle, missing confirm, the
// sizing-mode combinatorics (size without mode, mode outside auto|user,
// size on auto, user mode without size) and the install's destination pin.
// One negative leg sends r1's refused body — the archive byte count as size
// with no sizing_mode — and requires the stub to answer the door's exact
// 400 text, so a program that regresses to it fails here instead of
// failing at the real door (or worse, not failing). The door's remaining
// refusals are server-state, not request fields (409 database not
// running/upgrade_failed, 401 unauthenticated, 500 install-record load /
// enqueue failure); this stub's fixture install is running and
// authenticated, and its quantity-parse/1Gi-floor branch sits behind
// sizing_mode "user" + a size, which no leg of this proof sends — the
// handler's own TestValidateRestoreSizing pins that law server-side.

import (
	"encoding/json"
	"fmt"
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

	// The install fixture's configured durability destination: the door's
	// destination pin refuses any other destination_ref with 400.
	restoreInstalledDest = "vault-rental-42"

	// The door's exact 400 error texts (web/backend/handlers/
	// databases_verbs.go RestoreDatabase + validateRestoreSizing), verbatim.
	restoreNoHandleErr = "restore requires destination_ref, object_key and digest (the archive handle; the upgrade result carries them)"
	restoreNoConfirm   = "restore requires the confirm field — an explicit fresh confirmation, because restore overwrites live data"
	restoreSizeNoMode  = `restore carries a size but no sizing_mode — pass sizing_mode "user" (or "auto" to let the measured floor size the recovery)`
)

// restoreDoor400 answers the door's 400 shape: {"error": "<text>"}.
func restoreDoor400(w http.ResponseWriter, text string) {
	b, _ := json.Marshal(map[string]string{"error": text})
	w.WriteHeader(http.StatusBadRequest)
	_, _ = w.Write(b)
}

// restoreDoorLaw mirrors the request-field refusals of
// web/backend/handlers/databases_verbs.go RestoreDatabase, in the door's
// order, with its exact messages (the 409/401/500 branches are server
// state, not request fields — see the file comment).
func restoreDoorLaw(w http.ResponseWriter, body []byte) bool {
	var req struct {
		DestinationRef string `json:"destination_ref"`
		ObjectKey      string `json:"object_key"`
		Confirm        string `json:"confirm"`
		SizingMode     string `json:"sizing_mode"`
		Size           string `json:"size"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.DestinationRef == "" || req.ObjectKey == "" {
		restoreDoor400(w, restoreNoHandleErr)
		return false
	}
	if req.Confirm == "" {
		restoreDoor400(w, restoreNoConfirm)
		return false
	}
	switch {
	case req.Size != "" && req.SizingMode == "":
		restoreDoor400(w, restoreSizeNoMode)
		return false
	case req.SizingMode != "auto" && req.SizingMode != "user" && req.SizingMode != "":
		restoreDoor400(w, fmt.Sprintf("restore sizing_mode %q is outside auto|user", req.SizingMode))
		return false
	case req.SizingMode == "auto" && req.Size != "":
		restoreDoor400(w, `restore carries a size on sizing_mode auto — an auto-floor restore names no size; drop the size or switch sizing_mode to "user"`)
		return false
	case req.SizingMode == "user" && req.Size == "":
		restoreDoor400(w, "restore carries sizing_mode user without a size — pass the user-allocatable size (whole-Gi quantities, at or above 1Gi)")
		return false
	}
	if req.DestinationRef != restoreInstalledDest {
		restoreDoor400(w, fmt.Sprintf("destination_ref must be the install's configured backup destination %q — restore restores INTO the configured destination", restoreInstalledDest))
		return false
	}
	return true
}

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
			if !restoreDoorLaw(w, b) {
				return
			}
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
	//    typed HandlersRestoreDatabaseRequest — no hand-written map, and no
	//    size: the door refuses a size with no sizing_mode (issue #2676),
	//    and the engine-default restore lets the compile size the recovery.
	req := openapiclient.NewHandlersRestoreDatabaseRequest()
	req.SetDestinationRef(*pick.DestinationRef)
	req.SetObjectKey(*pick.ObjectKey)
	req.SetDigest(*pick.Digest)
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

	// 3. The typed body marshals exactly the four given fields on the wire
	//    (size and sizing_mode unset → both dropped by omitempty).
	var wire map[string]interface{}
	require.NoError(t, json.Unmarshal([]byte(restoreBody), &wire))
	got := make([]string, 0, len(wire))
	for k := range wire {
		got = append(got, k)
	}
	sort.Strings(got)
	require.Equal(t, []string{"confirm", "destination_ref", "digest", "object_key"}, got,
		"the restore body must be the typed request's exact fields")
	require.NotContains(t, wire, "size", "a size with no sizing_mode is the door's 400 (issue #2676)")
	require.NotContains(t, wire, "sizing_mode")
	require.Equal(t, *pick.DestinationRef, wire["destination_ref"])
	require.Equal(t, *pick.ObjectKey, wire["object_key"])
	require.Equal(t, *pick.Digest, wire["digest"])
	require.Equal(t, "RESTORE "+restoreJobID, wire["confirm"])

	// 4. The negative leg (Ld0421): r1's refused body — the archive byte
	//    count as size with no sizing_mode — must get the door's 400 and
	//    its exact text, not a 202.
	bad := openapiclient.NewHandlersRestoreDatabaseRequest()
	bad.SetDestinationRef(*pick.DestinationRef)
	bad.SetObjectKey(*pick.ObjectKey)
	bad.SetDigest(*pick.Digest)
	bad.SetConfirm("RESTORE " + restoreJobID)
	bad.SetSize(strconv.FormatInt(*pick.SizeBytes, 10))

	_, badResp, err := client.DatabasesAPI.
		PostServicesDatabasesIdRestore(ctx, restoreDBID).
		Request(*bad).
		Execute()
	require.Error(t, err, "the door refuses a size with no sizing_mode (issue #2676)")
	require.Equal(t, http.StatusBadRequest, badResp.StatusCode)
	apiErr, ok := err.(*openapiclient.GenericOpenAPIError)
	require.True(t, ok, "the refused restore's error type is %T, want *GenericOpenAPIError", err)
	doorErr, _ := apiErr.Model().(map[string]interface{})
	require.Equal(t, restoreSizeNoMode, doorErr["error"],
		"the stub must answer the door's exact sizing-law text")
}
