# Changelog

Written for the product owner and customers.

## Unreleased

- The agent install-commands call leaves the Go SDK (`AgentInstallationAPI.PostAgentInstallCommands`): the route behind it has been dead since the P3 AG0 rework and only ever returned an error, so a caller still using it gets a compile error after upgrading and must move to the current agent install endpoints.
- A customer can list a database's backups — and start one on demand — from the Go SDK with typed answers: each row carries the kind (`scheduled`, `pre-upgrade`, `post-upgrade`, `on-demand`), when it was taken, the engine version it belongs to, its size, archives over 2 GB included, whether it can still be restored, and the archive handle (destination, object key, digest) a restore rides. Try it: `resp, _, _ := client.DatabasesAPI.GetServicesDatabasesIdBackups(ctx, "7").Execute()`, then `row := resp.Backups[0]` and read `*row.Kind`, `*row.TakenAt`, `*row.Version`, `*row.SizeBytes`, `*row.Restorable`; start a backup with `started, _, _ := client.DatabasesAPI.PostServicesDatabasesIdBackups(ctx, "7").Execute()` and track it with `resp2, _, _ := client.JobsAPI.GetJobsJobId(ctx, *started.JobId).Execute()` — read `resp2.Metadata` (its `Status`, `CurrentStep`, `Progress`, `ErrorMessage`, `StartedAt`, and `CompletedAt` once it finishes) and `resp2.Steps` (the per-step trail); when the job finishes, the archive appears in the backups list. A service with no backups answers an empty list, not an error.
  For engineers: the backend now names `handlers.databaseBackupsListResponse` (GET 200) and `handlers.databaseBackupStartedResponse` (POST 202) in the swagger annotations (backend#5840), and this regeneration is cut from that spec (`spec/source-state.json` records the provenance). `size_bytes` is `int64` (the spec carries `format:"int64"`), so a 3 GiB archive decodes — the handtest pins one at 3221225472, which fails the whole list decode if the model ever regresses to int32. `handtest/databases_backups_typed_test.go` pins the typed decode of every field, the empty-list law, the 202's job reference (a real job row the caller's org can read back via `JobsAPI.GetJobsJobId`), and that `api/openapi.yaml` still declares the typed schemas. This cut is from backend#5840's branch — batch it only after backend#5840 lands.
- The database connection read no longer carries a password at all: `Password` is always `""` (it used to hold a row of dots that looked like a password; customers read it as a real credential and lost hours to logins refused with MySQL error 1045), and the new `PasswordSource` object names where the real one lives — the Secret and the key inside it that actually authenticates (`{kind, name, key, namespace}`). Try it: when `ServicesDatabaseConnectionInfo.PasswordSource` is not nil, read its `Name` and `Key`, then fetch that Secret from the database's namespace — `Password` itself never carries a value again.

## v0.2.22 (2026-12-12)

- A database query's result cells decode whatever the server returned, including plain values like `SELECT 1`. Try it: `qr, _, _ := client.DatabasesAPI.PostServicesDatabasesIdQuery(ctx, "42").Request(*bmc.NewHandlersDatabaseQueryRequest("SELECT 1")).Execute()`, then read `qr.Rows[0][0]` — a number (a `float64`; compare with `float64(1)`).
  For engineers: `rows` is now `[][]interface{}`, matching the API's own contract (the backend answers `[][]any`); the generated type demanded objects, so the simplest query failed to decode. `GetRows()` changes its return type, so code written against v0.2.21's map type must change.

## v0.2.21 (2026-12-11)

- A customer with a personal access token can now drive every database operation from the Go SDK, and read jobs back: all 48 `/services/databases` operations accept a personal access token (they were documented as browser-session-only, so a generated client never attached one), a database query sends its SQL as a typed request body (the v0.2.20 query method had no body parameter at all, so the body could not be sent through the SDK), and a job's metadata decodes into a real object instead of a list of numbers. Try it: mint a personal access token with the `databases:read` and `databases:write` scopes, put it on the context with `bmc.ContextAPIKeys` under `"BearerAuth"` with `Prefix: "Bearer"` (copy-paste snippet in the README's Authentication section), then `PostServicesDatabases` → `GetServicesDatabasesId` → `PostServicesDatabasesIdQuery(...).Request(*bmc.NewHandlersDatabaseQueryRequest("SELECT 1"))` → `JobsAPI.GetJobsJobId` and read `Job.Metadata` as a map.

## v0.2.20 (2026-12-10)

- The Go SDK can now run a whole dump import from start to finish: the staging upload that streams your dump file to the platform's upload door was missing from the SDK, so the second step of every import had to leave the SDK. It is now a method that streams the file as-is (`*os.File`, octet-stream) — try it: open the import dialog with `PostServicesDatabasesIdImportDump` (no confirm), then stream the file with `PutServicesDatabasesIdImportDumpUpload(...).Body(f)` using the dialog's destination ref and staging key, then confirm with a second `PostServicesDatabasesIdImportDump` carrying `Confirm` and that key.
- Downloading a finished dump export now returns the dump's own bytes as a file you can hash against the job's digest, instead of decoding a presigned-URL envelope the API no longer sends. Try it: call `GetServicesDatabasesIdExportDumpJobDownload` on a finished export job, read the returned file, and compare its sha256 with the job's digest.
- The README's dump-import example no longer panics at the dialog step (the import dialog error is a `*GenericOpenAPIError`, and the example now treats a 409 without an upload handle as the refusal it is), and the download example says the dump is read whole into memory, not streamed, and removes the returned temp file. Try it: copy either example from the README and run it — the import flow runs dialog → upload → confirm without touching the SDK's internals.

For engineers: `scripts/normalize-spec.py` defect 6 backfills a required binary body for every operation that declares `application/octet-stream` but no body parameter (swag drops the body when the annotation has `@Accept octet-stream` without `@Param body`). It fixed four routes: the database dump staging upload, agent support-bundle upload, edge git-receive-pack and runner-blob PATCH. Backend annotation follow-up (`@Param body body handlers.dumpUploadBytes true ...` per route) makes it a no-op. Docs: README import/download examples + the by-id tenancy-header line; handtest/dump_import_upload_download_test.go pins all of it, handtest/import_dialog_flow_test.go pins the README dialog→upload→confirm flow (incl. the refusal-without-dialog branch), and handtest/octet_stream_backfill_test.go pins the backfill on the other three routes.

## v0.2.17 (2026-12-07)

- The Go SDK now shows the API's refusal words on an error status the API docs do not declare for a route: a dump export on a database that is not running used to surface as a bare `409 Conflict` with the API's typed reason dropped; it now reads like `409 Conflict: the target database is not running — …`, so the customer sees why the export was refused. Try it: call `PostServicesDatabasesIdExportDump` on a stopped database and read the reason from the error.

- The Go SDK and the API docs now accept a personal access token on the four single-database dump routes (import a dump, export a dump, and their two download links). Try it: create a personal access token, then call `PostServicesDatabasesIdExportDump` in client-go with it. The export starts without a browser session.

## v0.2.8 (2026-11-29)

- The Go SDK's free-form fields accept plain values: the input of an app-resolve request, the payload of a resolve-requirement request and the evidence of a consequence are `map[string]interface{}` (they wrongly demanded a map of maps), so a body such as `{"input":{"domain":"apps.example.com"}}` is sent as written. Try it: build an app-resolve request with `SetInput(map[string]interface{}{"domain": "apps.example.com"})`, marshal it, and read back `{"input":{"domain":"apps.example.com"}}`.

## v0.2.5 (2026-11-26)

- The Go SDK's backup and alert builders now accept a personal access token: backup status, backup runs, backup plan, list alerts, acknowledge alert and resolve alert send the PAT alongside the cookie session. Try it: create a PAT, set it on the client, and read a cluster's backup status or acknowledge and resolve a missed-backup alert from a terminal with no browser session.
- `GET /alerts` returns a typed response envelope, and the SDK picks up the backend's storage-overview response, agent re-enroll command response and usage-measurement update models.

## v0.2.4 (2026-11-26)

- The Go SDK now builds the backend's alert types (alert events, alert rules, storage alert status), app restore/clone and dump export/restore request types, the durability section and stack-slot onboarding/review payloads, and accepts `mysql` as a managed-database type. Try it: build a restore or dump-export request with the new builders and send it as before.

## v0.2.3 (2026-11-24)

- The Go SDK now covers the managed-database query API from the backend: send a database query and read its result rows and outcome. Try it: call the databases query operation on a database id and read the response and outcome fields (new `DatabasequeryQueryResponse` and `DatabasequeryOutcome` types).

## v0.2.2 (2026-11-22)

- The Go SDK can now fetch a managed database's deployment status and its installed Postgres extensions — the two operations that were missing from the SDK. Try it: call `GetServicesDatabasesIdStatus` or `GetServicesDatabasesIdExtensions` on a database id and read the deployment status or extension list.
- The Go SDK now follows the backend's dev-release branch within about an hour, and each regeneration is tagged as a new version automatically. Try it: after the next regeneration PR from chore/regenerate merges, open github.com/bare-metal-cloud/client-go/tags and check for the new patch tag.