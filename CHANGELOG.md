# Changelog

Written for the product owner and customers.

## Unreleased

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
