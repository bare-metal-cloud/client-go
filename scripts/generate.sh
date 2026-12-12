#!/usr/bin/env bash
# Regenerate the Go client from spec/swagger.json.
# Uses the same openapi-generator image as CI, so local output matches CI output.
# Requires: docker, python3, go (for post-generation tidy/vet; CI does its own build).
set -euo pipefail

cd "$(dirname "$0")/.."

IMAGE="openapitools/openapi-generator-cli:v7.12.0"

if ! docker image inspect "$IMAGE" >/dev/null 2>&1; then
  echo "Pulling $IMAGE ..."
  docker pull "$IMAGE"
fi

# swag leaves a few operations without responses; openapi-generator refuses
# those. Backfill before generating (no-op once the backend annotations land).
#
# BAR-9634: operationIds are pinned to the names the committed spec carries,
# so an SDK method that exists never renames (a route key that arrives already
# base-relative would otherwise derive a shorter id and rename the four
# load-balancer methods). The generate.yml backward-regen guard reads the
# same HEAD snapshot for the same comparison.
if git show HEAD:spec/swagger.json > /tmp/spec-main.json; then
  REFERENCE=(/tmp/spec-main.json)
else
  echo "normalize-spec: no committed spec/swagger.json at HEAD; deriving operationIds from route keys without a reference"
  REFERENCE=()
fi
python3 scripts/normalize-spec.py spec/swagger.json "${REFERENCE[@]+"${REFERENCE[@]}"}"

# The generator writes but never cleans; stale files from earlier specs would
# linger and break the build. Wipe generated output first (README.md, LICENSE,
# scripts/, spec/, .github/ and the generator-ignore file are hand-maintained
# or protected and stay).
rm -f ./*.go go.mod go.sum
rm -rf api docs test

# -u "$(id -u):$(id -g)" matches the bind mount owner on a rootful Docker, but
# under rootless Docker it maps to a subuid that cannot write the mount (the
# generator dies on its first file). There, omit -u: container root maps to our
# own user, so the generated files still belong to us.
DOCKER_USER_FLAGS=(-u "$(id -u):$(id -g)")
if docker info --format '{{.SecurityOptions}}' | grep -q rootless; then
  DOCKER_USER_FLAGS=()
fi

docker run --rm \
  ${DOCKER_USER_FLAGS[@]+"${DOCKER_USER_FLAGS[@]}"} \
  -v "$PWD:/work" \
  -w /work \
  "$IMAGE" \
  generate \
    -i /work/spec/swagger.json \
    -g go \
    -o /work \
    -c /work/openapi-generator-config.json

# The generator writes placeholder module paths; pin ours everywhere.
grep -rl "GIT_USER_ID/GIT_REPO_ID" --include="*.go" --include="go.mod" . 2>/dev/null |
  while read -r f; do
    sed -i.bak 's|github.com/GIT_USER_ID/GIT_REPO_ID|github.com/bare-metal-cloud/client-go|g' "$f"
    rm -f "$f.bak"
  done

# BAR-8878: the generator's formatErrorMessage reads only RFC7807 Title/Detail,
# so a refusal body {"error": "..."} (declared as a map in the spec) surfaces
# through Error() as the bare status. Patch the generated client.go after every
# regeneration so CI's hourly regen cannot drop the fix; the script fails loudly
# if the generator's template drifts (image bump), so the patch never goes stale
# silently.
python3 scripts/patch_error_message.py client.go

# BAR-10550: the generator emits no decode branch for a status the spec does
# not declare for a route, so an undocumented error status (the dump-export
# status gate answers 409 while the swagger declares the refusal as 422)
# surfaces through Error() as the bare status, with the typed words the API
# answered with dropped. Fold the body's {"error": ...} words into the
# undocumented-status constructor in every api_*.go (and add the helper funcs
# to client.go) after every regeneration; the script fails loudly if the
# generator's template drifts (image bump), so the patch never goes stale
# silently.
python3 scripts/patch_undocumented_error_status.py api_*.go --client client.go

# BAR-11468: swag writes the query response's [][]any cells as an empty
# items schema, and the generator (Swagger 2.0 input) turns that into
# [][]map[string]interface{} — scalar cells (SELECT 1) then fail to decode.
# Rewrite the one type after every regeneration, in the model AND in the
# regenerated docs table cell; the script fails loudly if the generator's
# model or doc layout changes.
python3 scripts/patch_query_rows_any.py model_databasequery_query_response.go docs/DatabasequeryQueryResponse.md

# Generated tests import testify; keep the module graph honest.
go mod tidy

echo
echo "Regenerated. Review with: git status && git diff"
