# bare-metal-cloud/client-go

Go SDK client for the Bare Metal Cloud API. Generated from the platform's
OpenAPI specification, not written by hand — every endpoint, request body and
response model in this repository mirrors the API that the control plane
actually serves.

Two audiences:

- **External developers** building Go integrations against the BMC platform
  API.
- **BMC's own backend**, which consumes the same client so internal callers
  and third-party integrations share one typed surface.

Status: generated from `bare-metal-cloud/backend` at the `dev-release`
integration branch. The client regenerates automatically on every green merge
to `dev-release` (within the hour at most), and each regeneration merge tags the
next patch release, which publishes straight to the Go module proxy
(proxy.golang.org / pkg.go.dev).

## Install

```bash
go get github.com/bare-metal-cloud/client-go@v0.1.0
```

## Quick start

```go
package main

import (
	"context"
	"fmt"

	bmc "github.com/bare-metal-cloud/client-go"
)

func main() {
	cfg := bmc.NewConfiguration()
	cfg.Servers = bmc.ServerConfigurations{
		{URL: "https://api.example.com", Description: "BMC control plane"},
	}
	client := bmc.NewAPIClient(cfg)

	// Authenticate per request with a personal access token (PAT).
	// See "Authentication" below — CookieAuth for a browser session,
	// BearerAuth for a PAT with the route's scopes.
	auth := context.WithValue(context.Background(),
		bmc.ContextAPIKeys,
		map[string]bmc.APIKey{"BearerAuth": {Key: "YOUR_PAT", Prefix: "Bearer"}})

	// Example call — see docs/ for the full endpoint list.
	// resp, r, err := client.DefaultAPI.SomeEndpoint(auth).Execute()
	_ = auth
	_ = client
	fmt.Println("see docs/ for available endpoints")
}
```

## Authentication

The API accepts two auth schemes and the SDK sends whichever you put on
the request context — nothing is attached unless you do.

### CookieAuth

A browser-session cookie (what the web console uses). Attach it by
setting the cookie on the client's underlying `http.Client` or by
copying it into `cfg.DefaultHeader["Cookie"]`.

### BearerAuth

A personal access token (PAT). Put it on the context with the
`BearerAuth` key — the `Prefix` matters, the API wants
`Authorization: Bearer <token>`:

```go
ctx := context.WithValue(context.Background(),
	bmc.ContextAPIKeys,
	map[string]bmc.APIKey{"BearerAuth": {Key: pat, Prefix: "Bearer"}})

// Every /services/databases operation, the dump routes and the PAT-scoped
// backup/alert routes accept it. Mint the PAT with the scopes the route
// needs, e.g. databases:read + databases:write for the database calls.
_, _, err := client.DatabasesAPI.GetServicesDatabasesId(ctx, "42").Execute()
```

## Databases: import a dump

An import runs in three calls: open the confirm dialog, stream the dump
file to the staging door, confirm. Calls that address a database by id
carry the tenancy headers — set them once per client
(`cfg.DefaultHeader["X-Org-ID"]`, `cfg.DefaultHeader["X-Project-Id"]`).

```go
ref := "7/my-bucket" // destination_ref: <connectionId>[/<bucket>]

// 1) Ask for the import. The first call (no confirm) is refused with 409
//    and its body carries the dialog: what gets emptied, plus the upload
//    handle (method, URL, staging object_key, minutes the door stays open).
//    The SDK returns refusal errors as *GenericOpenAPIError — a pointer.
_, _, err := client.DatabasesAPI.
	PostServicesDatabasesIdImportDump(ctx, "34").
	Body(bmc.HandlersDumpRestoreRequest{DestinationRef: bmc.PtrString(ref)}).
	Execute()
var dialog map[string]interface{}
if apiErr, ok := err.(*bmc.GenericOpenAPIError); ok {
	dialog, _ = apiErr.Model().(map[string]interface{})
}
upload, ok := dialog["upload"].(map[string]interface{})
if !ok {
	// A 409 without a dialog is a refusal, not the upload door (e.g. the
	// database is not in a state that accepts an import) — err carries the
	// API's words.
	panic(err)
}
objectKey, _ := upload["object_key"].(string) // the staging door's key

// 2) Stream the dump file to the staging door (octet-stream; the file is
//    streamed, never buffered whole in memory).
f, err := os.Open("backup.dump")
if err != nil {
	panic(err)
}
defer f.Close()
_, _, err = client.DatabasesAPI.
	PutServicesDatabasesIdImportDumpUpload(ctx, "34").
	DestinationRef(ref).
	ObjectKey(objectKey).
	Body(f).
	Execute()
if err != nil {
	panic(err)
}

// 3) Confirm: empties this database and restores it from the uploaded
//    dump. The confirm needs the dialog's object_key.
_, _, err = client.DatabasesAPI.
	PostServicesDatabasesIdImportDump(ctx, "34").
	Body(bmc.HandlersDumpRestoreRequest{
		DestinationRef: bmc.PtrString(ref),
		ObjectKey:      bmc.PtrString(objectKey),
		Confirm:        bmc.PtrString("yes"),
	}).
	Execute()
if err != nil {
	panic(err)
}
```

## Databases: download an exported dump

A finished export job's download answers with the dump's raw bytes; the
SDK returns them as a file you can hash against the job's reported
digest. The download is not streamed: the SDK reads the whole dump into
memory before it writes the temp file, so size your RAM for the dump.
`Execute` writes the bytes to a temp file that is yours to remove:

```go
file, _, err := client.DatabasesAPI.
	GetServicesDatabasesIdExportDumpJobDownload(ctx, "34", "job-123").
	Execute()
if err != nil {
	panic(err)
}
defer file.Close()
defer os.Remove(file.Name()) // the temp file is yours to remove

h := sha256.New()
io.Copy(h, file)
fmt.Println(hex.EncodeToString(h.Sum(nil))) // compare with the job's digest
```

## How this repository works

- `spec/swagger.json` is the normalized snapshot of the API (Swagger 2.0)
  that the current generated code was built from. It is **not edited by
  hand** here; regeneration overwrites it.
- `spec/source-state.json` records the backend `dev-release` commit the client
  currently mirrors (`source_sha`), and the hash of the spec at that commit.
- `scripts/generate.sh` normalizes the snapshot and regenerates the client
  using `openapi-generator` in Docker (no local Java needed).
- `.github/workflows/generate.yml` keeps the client in lockstep with the
  backend API. Every hour it checks the `dev-release` head. A
  `repository_dispatch` of type `api-spec-updated` carrying a commit `sha`
  also triggers it; the backend sends that once its notify change for
  `dev-release` is merged (BAR-2638), and until then the hourly check alone
  picks up merges. It fetches the spec **at that commit**, compares its hash
  with `spec/source-state.json`, and when it moved
  regenerates and opens a pull request from `chore/regenerate`.
- `.github/workflows/release.yml` tags the next patch release (`v*`) on the
  merge commit of a `chore/regenerate` pull request, so the Go module proxy
  picks it up without a manual step. If tag protection refuses the push, cut
  the tag by hand.
- Generated code is committed. Consumers get a reviewable release PR per
  API change, and git history documents every API delta.
- `README.md` and the CI workflows are hand-maintained; the generator is
  told to leave them alone via `.openapi-generator-ignore`.

## Regenerating locally

```bash
scripts/generate.sh
git diff   # review the API delta
```

`scripts/generate.sh` requires Docker and regenerates from the committed
snapshot. CI uses the same generator image, so local and CI output are
identical.

## Setup for the regeneration workflow

One repository secret, `BMC_BACKEND_SPEC_TOKEN`: a fine-grained personal
access token with **Contents: read** on `bare-metal-cloud/backend`. Without
it the watch job skips (it cannot read the private backend repo).

## Versioning

Go modules version by git tag. Merging a regeneration PR tags the next patch
release automatically (`release.yml`). To cut a minor or major version by
hand:

```bash
git tag -a v0.2.0 <merge-sha> -m "..." && git push origin v0.2.0
```

## Visibility

Public since 2026-10-11 — publishing to the Go module proxy (and npm, on
the TypeScript side) requires public content. The spec covers the
**entire** API surface, including internal and admin endpoints; filtering
the spec down to customer-facing endpoints remains an open option for a
future pass (the generation pipeline would drop non-public paths).

## Known spec quirks handled by the pipeline

`scripts/normalize-spec.py` papers over swag (backend annotation
generator) defects; each becomes a no-op once the backend annotations are
fixed upstream. The current list lives in the script's own docstring;
the highlights:

1. Operations with no `responses` section — backfilled as untyped 200.
2. Wildcard routes declaring a `{param}` without defining it — backfilled
   as a required string path parameter.
3. No operation carries an `operationId` — all are assigned deterministic
   names, pinned to the committed spec so a published SDK method never
   renames (BAR-9634), and multi-tag operations are trimmed to their
   first tag so types are not emitted twice.
4. `additionalProperties: {}` (a Go `map[string]any`) — rewritten to the
   schema-equivalent `true` so the generator emits `map[string]interface{}`.
5. Route keys still carrying the `basePath` prefix — re-keyed base-relative
   (BAR-9440).
6. Raw-upload routes that declare `consumes: ["application/octet-stream"]`
   but no body parameter (swag drops the body when the annotation has
   `@Accept octet-stream` without `@Param body`) — a required binary body
   is backfilled so the generated method actually sends the bytes
   (BAR-11151).

## License

Apache-2.0 (matches the org's convention for developer-facing repositories).
