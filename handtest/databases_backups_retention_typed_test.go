package handtest

// databases_backups_retention_typed_test.go — BAR-17460 (BAR-5972 part 3)
// SDK leg: the part-1 contract (BAR-17452, backend#6410) added a
// per-database backup retention preset and a consumption forecast to the
// backups surface, and `backup_retention` to the create and durability
// bodies. These pins decode the real wire answers into the typed models,
// so a spec regression back to untyped shapes fails here:
//   1. GET .../backups decodes the retained + forecast blocks beside the
//      rows (Retention.Preset/Days/Source, Forecast.PerDay/KeptEstimate/
//      BytesEstimate/Basis) as typed models;
//   2. a fresh database's answer ({"backups":[]}) still carries the
//      retention block and the basis-"none" forecast;
//   3. PUT .../durability sends only backup_retention for a retention-only
//      change, and an unknown word surfaces the server's refusal verbatim;
//   4. POST /services/databases carries backup_retention in the create
//      body (HandlersValidateDatabaseConfigRequest).

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	openapiclient "github.com/bare-metal-cloud/client-go"
)

// retentionSeen is the last request a retention stub observed.
type retentionSeen struct{ method, path, body string }

func retentionRead(r *http.Request) retentionSeen {
	raw, _ := io.ReadAll(r.Body)
	return retentionSeen{method: r.Method, path: r.URL.Path, body: string(raw)}
}

//  1. The list answer decodes the retention + forecast blocks typed beside
//     the archive rows. The forecast is "measured" only when a listed
//     backup carries a size (backend TestListBackups_RetentionSetWordAndHourlyForecast):
//     an empty list is always basis "none", so the measured arm carries
//     one 1000-byte row — hourly schedule, 90d set, 24 per day, 2160 kept,
//     2160 × 1000 = 2160000 bytes.
func TestBackupsListDecodesRetentionAndForecast(t *testing.T) {
	srv, _ := backupsStub(t, http.StatusOK, `{
		"backups":[{
			"taken_at":"2026-12-28T03:00:00Z",
			"verified_at":null,
			"destination_ref":"9/bmc-backups",
			"object_key":"managed-db-backups/proj-42/orders-db/scheduled-20261228T030000Z.dump",
			"digest":"sha256:abc",
			"kind":"scheduled",
			"version":"16.4",
			"size_bytes":1000,
			"restorable":true}],
		"retention":{"preset":"90d","days":90,"source":"set"},
		"forecast":{"per_day":24,"kept_estimate":2160,"bytes_estimate":2160000,"basis":"measured"}}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		GetServicesDatabasesIdBackups(context.Background(), "7").
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)

	require.Len(t, resp.Backups, 1, "the sized row decodes beside the blocks")
	row := resp.Backups[0]
	require.NotNil(t, row.Kind)
	require.Equal(t, "scheduled", *row.Kind)
	require.NotNil(t, row.SizeBytes)
	require.Equal(t, int64(1000), *row.SizeBytes)
	require.NotNil(t, row.Restorable)
	require.True(t, *row.Restorable)

	require.NotNil(t, resp.Retention, "the retention block must decode as a typed model")
	require.NotNil(t, resp.Retention.Preset)
	require.Equal(t, "90d", *resp.Retention.Preset)
	require.NotNil(t, resp.Retention.Days)
	require.Equal(t, int32(90), *resp.Retention.Days)
	require.NotNil(t, resp.Retention.Source)
	require.Equal(t, "set", *resp.Retention.Source)

	require.NotNil(t, resp.Forecast, "the forecast block must decode as a typed model")
	require.NotNil(t, resp.Forecast.PerDay)
	require.Equal(t, float32(24), *resp.Forecast.PerDay)
	require.NotNil(t, resp.Forecast.KeptEstimate)
	require.Equal(t, int32(2160), *resp.Forecast.KeptEstimate)
	require.NotNil(t, resp.Forecast.BytesEstimate)
	require.Equal(t, int64(2160000), *resp.Forecast.BytesEstimate)
	require.NotNil(t, resp.Forecast.Basis)
	require.Equal(t, "measured", *resp.Forecast.Basis)
}

//  2. A fresh database's answer is an EMPTY list that still carries the
//     default retention block and the basis-"none" forecast (the estimates
//     are honestly zero and the console says "after the first backup").
func TestBackupsListFreshDatabaseCarriesDefaultRetentionAndBasisNone(t *testing.T) {
	srv, _ := backupsStub(t, http.StatusOK, `{
		"backups":[],
		"retention":{"preset":"14d","days":14,"source":"default"},
		"forecast":{"per_day":1,"kept_estimate":0,"bytes_estimate":0,"basis":"none"}}`)
	client := patClient(srv.URL)

	resp, httpResp, err := client.DatabasesAPI.
		GetServicesDatabasesIdBackups(patCtx("pat_test"), "7").
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.Empty(t, resp.Backups, "the empty law: a fresh database answers zero rows")

	require.NotNil(t, resp.Retention)
	require.Equal(t, "14d", resp.Retention.GetPreset())
	require.Equal(t, int32(14), resp.Retention.GetDays())
	require.Equal(t, "default", resp.Retention.GetSource())

	require.NotNil(t, resp.Forecast)
	require.Equal(t, "none", resp.Forecast.GetBasis())
	require.Equal(t, int32(0), resp.Forecast.GetKeptEstimate())
	require.Equal(t, int64(0), resp.Forecast.GetBytesEstimate())
}

//  3. The retention-only durability write rides the typed request with
//     ONLY backup_retention in the body, and the answer carries the landed
//     retention word.
func TestSetDurabilityRetentionOnlyRoundTrip(t *testing.T) {
	var seen retentionSeen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = retentionRead(r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"database_id":7,"backup_destination":"","backup_schedule":"","backup_schedule_preset":"","retention":"90d","message":"Backup retention for this database is 90d: backups older than 90 days are deleted at the next sweep."}`))
	}))
	t.Cleanup(srv.Close)
	client := patClient(srv.URL)

	req := openapiclient.HandlersSetDatabaseDurabilityRequest{
		BackupRetention: openapiclient.PtrString("90d"),
	}
	resp, httpResp, err := client.DatabasesAPI.
		PutServicesDatabasesIdDurability(context.Background(), 7).
		Body(req).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, httpResp.StatusCode)
	require.Equal(t, http.MethodPut, seen.method)
	require.Equal(t, "/services/databases/7/durability", seen.path)
	require.JSONEq(t, `{"backup_retention":"90d"}`, seen.body,
		"a retention-only call sends only the word — no destination fields, so backups are never turned on")
	require.Equal(t, "90d", resp["retention"])
	require.Contains(t, resp["message"], "Backup retention for this database is 90d")
}

// An unknown retention word surfaces the server's refusal verbatim (400),
// naming both presets and never echoing the raw word.
func TestSetDurabilityUnknownRetentionRefusalVerbatim(t *testing.T) {
	srv, _ := backupsStub(t, http.StatusBadRequest,
		`{"error":"backup_retention is not a retention preset (14d | 90d); pick one of the presets"}`)
	client := patClient(srv.URL)

	req := openapiclient.HandlersSetDatabaseDurabilityRequest{
		BackupRetention: openapiclient.PtrString("30d"),
	}
	_, _, err := client.DatabasesAPI.
		PutServicesDatabasesIdDurability(context.Background(), 7).
		Body(req).
		Execute()
	require.Error(t, err)
	require.Contains(t, err.Error(), "backup_retention is not a retention preset (14d | 90d); pick one of the presets")
	require.NotContains(t, err.Error(), "30d", "the raw request word is never echoed back")
}

//  4. The create body carries backup_retention on the typed
//     HandlersValidateDatabaseConfigRequest, and the created row echoes the
//     stored word.
func TestCreateDatabaseCarriesBackupRetention(t *testing.T) {
	var seen retentionSeen
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = retentionRead(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		// The handler's 201 is the full models.Database row (backend
		// CreateDatabaseConfiguration, c8e0838f): every non-omitempty key
		// beside the stored backup_retention word.
		_, _ = w.Write([]byte(`{"id":7,"org_id":3,"project_id":5,"created_by_user_id":11,"cluster_id":7,"created_at":"2026-12-28T11:00:00Z","updated_at":"2026-12-28T11:00:00Z","name":"orders-db","type":"postgresql","namespace":"orders-db","version":"16.2","storage_size":"10Gi","cpu_request":"250m","cpu_limit":"500m","memory_request":"512Mi","memory_limit":"1Gi","ha_enabled":false,"binding_env":[{"coordinate":"url","env":"DATABASE_URL"}],"backup_enabled":true,"backup_retention":"90d","exposure":"private","status":"provisioning","replica_count":1}`))
	}))
	t.Cleanup(srv.Close)
	client := patClient(srv.URL)

	req := openapiclient.HandlersValidateDatabaseConfigRequest{
		Name:            openapiclient.PtrString("orders-db"),
		Type:            openapiclient.PtrString("postgresql"),
		ClusterId:       openapiclient.PtrInt32(7),
		BackupRetention: openapiclient.PtrString("90d"),
	}
	row, httpResp, err := client.DatabasesAPI.
		PostServicesDatabases(context.Background()).
		Request(req).
		Execute()
	require.NoError(t, err)
	require.Equal(t, http.StatusCreated, httpResp.StatusCode)
	require.Equal(t, http.MethodPost, seen.method)
	require.Equal(t, "/services/databases", seen.path)
	require.Contains(t, seen.body, `"backup_retention":"90d"`, "the create body carries the retention word")
	require.NotNil(t, row.BackupRetention)
	require.Equal(t, "90d", *row.BackupRetention)
}

//  5. The generated contract itself must stay typed: api/openapi.yaml
//     declares the retention and forecast schemas and the backup_retention
//     property, and the generated Go model files exist.
func TestRetentionOpsDeclareTypedSchemas(t *testing.T) {
	b, err := os.ReadFile("../api/openapi.yaml")
	require.NoError(t, err)
	raw := string(b)
	require.Contains(t, raw, "handlers.databaseRetentionInfo")
	require.Contains(t, raw, "handlers.databaseForecastInfo")
	require.Contains(t, raw, "backup_retention")

	for _, f := range []string{
		"../model_handlers_database_retention_info.go",
		"../model_handlers_database_forecast_info.go",
		"../model_handlers_database_backups_list_response.go",
		"../model_handlers_set_database_durability_request.go",
		"../model_handlers_validate_database_config_request.go",
	} {
		_, err := os.Stat(f)
		require.NoError(t, err, "generated typed model missing: %s", f)
	}
}
