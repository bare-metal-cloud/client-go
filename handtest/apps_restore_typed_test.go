package handtest

// apps_restore_typed_test.go — BAR-17451 SDK leg (BAR-5971 part 3):
// pins the typed restore call `PostClustersIdAppsInstallRestore` — the
// request carries every dialog answer as a typed field (Target,
// NewInstall, Data, BackupPoint, ParallelInstall, Destination/Key,
// Confirm via `HandlersAppsRestoreRequest`), the first POST (no Confirm)
// surfaces the 409 confirm dialog through *GenericOpenAPIError whose
// body decodes into the dialog shape, and the confirmed re-POST answers
// 202 with the job id and the landing install. The fixtures are the
// answers the route itself serves (deploykit_apps_restore.go on
// pre-dev-release a0d519ca00, BAR-17814's target-aware words): a
// without-data clone names no point, so its dialog carries NO point
// object — the clone statements and the creation warning only; a
// with-data clone resolves the named point first, so its dialog adds the
// point's ledger facts and the seeder statement. Compile-fails on a tree
// without the generated method/model; green against the stub.

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// The 409 confirm dialog the route serves a WITHOUT-data clone
// (target clone, data without, no backup_point): the ledger row is
// never resolved on this branch, so the dialog carries no `point` key
// at all (`appsRestoreDialog.Point` is an omitempty pointer — zero is
// not a fact), the backup_policy/max_backup_age_seconds block is the
// environment's backup gate (the mandatory default here), the clone
// block states the emptiness, and the warning slot answers the
// creation's words (BAR-17814: a clone overwrites nothing).
const appsRestoreCloneWithoutDataDialogWire = `{"error":"This restore creates a new install and never overwrites this install's data; it needs your confirmation before it starts",` +
	`"dialog":{"backup_policy":"mandatory","max_backup_age_seconds":604800,"target":"clone",` +
	`"clone":{"new_install":"webui-restore","data":"without","statements":[` +
	`"The new install \"webui-restore\" starts with EMPTY data — its managed databases are provisioned but carry no rows; use this to duplicate the environment's shape, not its contents.",` +
	`"Cache-class slots (Redis) start empty in every clone — they carry no data contract."]},` +
	`"restore_overwrites_warning":"This restore creates a new install — it never overwrites this install's data. Confirming authorizes the creation."}}`

// The 409 dialog the route serves a WITH-data clone (data with + the
// typed backup_point handle, no confirm): the point resolves against
// the verified-backup ledger first, so the dialog adds the point's
// ledger facts (age, and the passing probe's stamp with its own age)
// and the with statement names the seeder copy — same creation
// warning and error line as the without-data clone.
const appsRestoreCloneWithDataDialogWire = `{"error":"This restore creates a new install and never overwrites this install's data; it needs your confirmation before it starts",` +
	`"dialog":{"point":{"destination":"dest-1","key":"bkp/20261227/webui","digest":"abcdef1234567890","parked_at":"2026-12-27T10:00:00Z",` +
	`"age_seconds":3600,"verified":true,"verified_age_seconds":1800},"backup_policy":"mandatory","max_backup_age_seconds":604800,"target":"clone",` +
	`"clone":{"new_install":"webui-restore","data":"with","statements":[` +
	`"The new install \"webui-restore\" copies this install's data from the named backup point via the data seeder; the clone finishes only once the copy is verified (a read-back of the restored data).",` +
	`"Cache-class slots (Redis) start empty in every clone — they carry no data contract."]},` +
	`"restore_overwrites_warning":"This restore creates a new install — it never overwrites this install's data. Confirming authorizes the creation."}}`

const appsRestoreStartedWire = `{"message":"Clone started","install":"webui-restore","source_install":"webui","cluster_id":7,` +
	`"job_id":"job-7","operation_id":"job-7","data":"without","target_install":"webui-restore","status":"restoring"}`

// restoreDialog is the typed view an SDK caller takes of the 409 body
// (the swagger leaves the responses generic maps, so the caller names
// the shape once — the handtest pins that the wire keeps it). Point is
// a pointer: a without-data clone's dialog carries no point object.
type restoreDialog struct {
	Error  string `json:"error"`
	Dialog struct {
		Point *struct {
			Destination        string `json:"destination"`
			Key                string `json:"key"`
			Digest             string `json:"digest"`
			ParkedAt           string `json:"parked_at"`
			AgeSeconds         int64  `json:"age_seconds"`
			Verified           bool   `json:"verified"`
			VerifiedAgeSeconds int64  `json:"verified_age_seconds"`
		} `json:"point"`
		BackupPolicy        string `json:"backup_policy"`
		MaxBackupAgeSeconds int64  `json:"max_backup_age_seconds"`
		Target              string `json:"target"`
		Clone               *struct {
			NewInstall string   `json:"new_install"`
			Data       string   `json:"data"`
			Statements []string `json:"statements"`
		} `json:"clone"`
		RestoreOverwritesWarning string `json:"restore_overwrites_warning"`
	} `json:"dialog"`
}

// decodeRestoreDialog unmarshals the 409 error body into the typed view.
func decodeRestoreDialog(t *testing.T, err error) restoreDialog {
	t.Helper()
	apiErr, ok := err.(*openapiclient.GenericOpenAPIError)
	require.True(t, ok, "error type %T, want *GenericOpenAPIError", err)
	var dialog restoreDialog
	require.NoError(t, json.Unmarshal(apiErr.Body(), &dialog))
	return dialog
}

// TestAppsRestoreDialogThenConfirmTyped runs the two-call law on the
// DEFAULT clone (data without): the first POST carries the typed clone
// request with NO confirm and surfaces the 409 dialog — no point
// object, the clone statements, the creation warning; the confirmed
// re-POST adds Confirm and answers 202 with the job id.
func TestAppsRestoreDialogThenConfirmTyped(t *testing.T) {
	var calls int
	var lastBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(appsRestoreCloneWithoutDataDialogWire))
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(appsRestoreStartedWire))
	}))
	t.Cleanup(srv.Close)

	client := patClient(srv.URL)

	// The first POST: the typed request names the target mode and the
	// clone's fields — and carries no confirm and no point handle (a
	// without-data clone copies no data).
	_, httpResp, err := client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:     openapiclient.PtrString("clone"),
			NewInstall: openapiclient.PtrString("webui-restore"),
			Data:       openapiclient.PtrString("without"),
		}).
		Execute()
	require.Error(t, err, "the first POST answers the 409 dialog")
	require.Equal(t, http.StatusConflict, httpResp.StatusCode)
	require.Equal(t, 1, calls)
	require.True(t, strings.Contains(lastBody, `"target":"clone"`), "the typed request names the target, got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"new_install":"webui-restore"`), "the typed request names the clone's install, got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"data":"without"`), "the typed request carries the data choice, got %q", lastBody)
	require.False(t, strings.Contains(lastBody, `"confirm"`), "the first POST carries no confirm, got %q", lastBody)
	require.False(t, strings.Contains(lastBody, `"backup_point"`), "a without-data clone carries no point handle, got %q", lastBody)

	// The dialog decodes typed from the *GenericOpenAPIError body: the
	// without-data clone's dialog carries NO point object (zero is not a
	// fact) — the creation warning, the policy block and the clone
	// statements only.
	dialog := decodeRestoreDialog(t, err)
	require.Nil(t, dialog.Dialog.Point, "a without-data clone's dialog carries no point object (the wire serves no point key)")
	require.Contains(t, dialog.Error, "creates a new install and never overwrites")
	require.Equal(t, "clone", dialog.Dialog.Target)
	require.Equal(t, "mandatory", dialog.Dialog.BackupPolicy)
	require.Contains(t, dialog.Dialog.RestoreOverwritesWarning, "it never overwrites this install's data. Confirming authorizes the creation")
	require.NotNil(t, dialog.Dialog.Clone)
	require.Equal(t, "webui-restore", dialog.Dialog.Clone.NewInstall)
	require.Equal(t, "without", dialog.Dialog.Clone.Data)
	require.Len(t, dialog.Dialog.Clone.Statements, 2)
	require.Contains(t, dialog.Dialog.Clone.Statements[0], "starts with EMPTY data")
	require.Contains(t, dialog.Dialog.Clone.Statements[1], "Cache-class slots (Redis) start empty in every clone")

	// The confirmed re-POST: the same typed request plus Confirm, 202.
	resp, httpResp, err := client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:     openapiclient.PtrString("clone"),
			NewInstall: openapiclient.PtrString("webui-restore"),
			Data:       openapiclient.PtrString("without"),
			Confirm:    openapiclient.PtrString("yes"),
		}).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.Equal(t, 2, calls)
	require.True(t, strings.Contains(lastBody, `"confirm":"yes"`), "the confirm re-POST carries the confirm, got %q", lastBody)
	require.Equal(t, "job-7", resp["job_id"])
	require.Equal(t, "job-7", resp["operation_id"])
	require.Equal(t, "webui-restore", resp["target_install"])
	require.Equal(t, "restoring", resp["status"])
}

// TestAppsRestoreWithDataCloneDialogTyped runs the two-call law on the
// WITH-data clone: the first POST names the point via the typed
// BackupPoint handle (no confirm) and the dialog adds the point's
// ledger facts and the seeder statement; the confirmed re-POST answers
// 202.
func TestAppsRestoreWithDataCloneDialogTyped(t *testing.T) {
	var calls int
	var lastBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)
		calls++
		w.Header().Set("Content-Type", "application/json")
		if calls == 1 {
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(appsRestoreCloneWithDataDialogWire))
			return
		}
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(appsRestoreStartedWire))
	}))
	t.Cleanup(srv.Close)
	client := patClient(srv.URL)

	// The first POST: with data, the typed point handle, no confirm.
	_, httpResp, err := client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:     openapiclient.PtrString("clone"),
			NewInstall: openapiclient.PtrString("webui-restore"),
			Data:       openapiclient.PtrString("with"),
			BackupPoint: &openapiclient.HandlersAppsRestoreClonePoint{
				Destination: openapiclient.PtrString("dest-1"),
				Key:         openapiclient.PtrString("bkp/20261227/webui"),
			},
		}).
		Execute()
	require.Error(t, err, "the first POST answers the 409 dialog")
	require.Equal(t, http.StatusConflict, httpResp.StatusCode)
	require.Equal(t, 1, calls)
	require.True(t, strings.Contains(lastBody, `"data":"with"`), "got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"backup_point":{"destination":"dest-1","key":"bkp/20261227/webui"}`),
		"the typed point handle rides the first POST, got %q", lastBody)
	require.False(t, strings.Contains(lastBody, `"confirm"`), "the first POST carries no confirm, got %q", lastBody)

	// The dialog: the point's ledger facts, the seeder statement, and
	// the same creation words every clone answers with.
	dialog := decodeRestoreDialog(t, err)
	require.NotNil(t, dialog.Dialog.Point, "a with-data clone's dialog carries the named point's facts")
	require.Equal(t, "dest-1", dialog.Dialog.Point.Destination)
	require.Equal(t, "bkp/20261227/webui", dialog.Dialog.Point.Key)
	require.Equal(t, "abcdef1234567890", dialog.Dialog.Point.Digest)
	require.Equal(t, int64(3600), dialog.Dialog.Point.AgeSeconds)
	require.True(t, dialog.Dialog.Point.Verified)
	require.Equal(t, int64(1800), dialog.Dialog.Point.VerifiedAgeSeconds)
	require.Contains(t, dialog.Error, "creates a new install and never overwrites")
	require.Contains(t, dialog.Dialog.RestoreOverwritesWarning, "it never overwrites this install's data")
	require.NotNil(t, dialog.Dialog.Clone)
	require.Equal(t, "with", dialog.Dialog.Clone.Data)
	require.Contains(t, dialog.Dialog.Clone.Statements[0], "copies this install's data from the named backup point via the data seeder")

	// The confirmed re-POST: the same request plus Confirm, 202.
	resp, httpResp, err := client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:     openapiclient.PtrString("clone"),
			NewInstall: openapiclient.PtrString("webui-restore"),
			Data:       openapiclient.PtrString("with"),
			BackupPoint: &openapiclient.HandlersAppsRestoreClonePoint{
				Destination: openapiclient.PtrString("dest-1"),
				Key:         openapiclient.PtrString("bkp/20261227/webui"),
			},
			Confirm: openapiclient.PtrString("yes"),
		}).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.Equal(t, 2, calls)
	require.Equal(t, "job-7", resp["job_id"])
}

// TestAppsRestoreTypedBackupPointRoundTrip pins the with-data clone's
// typed point handle (BackupPoint as HandlersAppsRestoreClonePoint) on
// the confirmed wire body and the parallel arm's flat destination/key
// handle with its sibling name.
func TestAppsRestoreTypedBackupPointRoundTrip(t *testing.T) {
	var lastBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		lastBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte(appsRestoreStartedWire))
	}))
	t.Cleanup(srv.Close)
	client := patClient(srv.URL)

	// The with-data clone names the point via the typed BackupPoint and
	// the install the clone creates (the route refuses a clone without
	// new_install before anything else).
	_, httpResp, err := client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:     openapiclient.PtrString("clone"),
			NewInstall: openapiclient.PtrString("webui-restore"),
			Data:       openapiclient.PtrString("with"),
			BackupPoint: &openapiclient.HandlersAppsRestoreClonePoint{
				Destination: openapiclient.PtrString("dest-1"),
				Key:         openapiclient.PtrString("bkp/20261227/webui"),
			},
			Confirm: openapiclient.PtrString("yes"),
		}).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.True(t, strings.Contains(lastBody, `"data":"with"`), "got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"backup_point":{"destination":"dest-1","key":"bkp/20261227/webui"}`),
		"the typed point handle must round-trip under its wire keys, got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"new_install":"webui-restore"`), "the confirmed clone names the landing install, got %q", lastBody)

	// The parallel arm carries the flat handle and a parallel sibling name.
	_, httpResp, err = client.DeploykitAppsAPI.
		PostClustersIdAppsInstallRestore(patCtx("pat_restore"), "7", "webui").
		Body(openapiclient.HandlersAppsRestoreRequest{
			Target:          openapiclient.PtrString("parallel"),
			Destination:     openapiclient.PtrString("dest-1"),
			Key:             openapiclient.PtrString("bkp/20261227/webui"),
			ParallelInstall: openapiclient.PtrString("webui-b"),
			Confirm:         openapiclient.PtrString("yes"),
		}).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusAccepted, httpResp.StatusCode)
	require.True(t, strings.Contains(lastBody, `"parallel_install":"webui-b"`), "got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"destination":"dest-1"`), "got %q", lastBody)
	require.True(t, strings.Contains(lastBody, `"key":"bkp/20261227/webui"`), "got %q", lastBody)
	require.False(t, strings.Contains(lastBody, `"backup_point"`), "the parallel arm carries the flat handle, got %q", lastBody)
}
