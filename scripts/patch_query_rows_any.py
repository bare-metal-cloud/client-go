#!/usr/bin/env python3
"""Patch the query response Rows type to [][]interface{} (any cell).

BAR-11468 leg 2 (the BAR-11151 proof rerun against the dev plane): the
backend's databasequery.QueryResponse.rows is a Go [][]any — SQL answer
cells are scalars as often as objects (`SELECT 1` answers rows: [[1]]).
swag writes that as `"items": {}` (an empty schema, "any value"), and
openapi-generator v7.12.0 reading a Swagger 2.0 document emits
`[][]map[string]interface{}` — the v2->v3 conversion fills the empty item
schema with `type: object`, and the generator ignores the `x-go-type`
escape hatch on Swagger 2.0 input entirely (verified: the same extension
on an OpenAPI 3 document DOES produce [][]interface{}). The result: every
query whose cells are not objects fails to decode —
`json: cannot unmarshal number into .rows.0.0 of type map[string]interface {}`.

Converting the pipeline to OpenAPI 3 to make x-go-type work is not a
surgical change, so this script rewrites the one type in the one generated
model file, exactly like patch_error_message.py (BAR-8878) and
patch_undocumented_error_status.py (BAR-10550): generate.sh runs it after
every regeneration, so the hourly CI regen cannot drop the fix.

Failure modes are loud on purpose:
  - If the file already carries [][]interface{}, the script is a no-op
    (idempotent across regens).
  - If neither the unpatched type nor the patched one is found, the script
    exits 1 — the generator renamed the model or changed the type, and the
    anchor here must be re-cut against the new template.

Handtest coverage: handtest/databases_pat_query_job_test.go pins a scalar
query cell end to end (red without this patch: decode error; green with).
"""

import pathlib
import sys

UNPATCHED = "[][]map[string]interface{}"
PATCHED = "[][]interface{}"


def main() -> int:
    if len(sys.argv) != 2:
        print("usage: patch_query_rows_any.py <model_databasequery_query_response.go>", file=sys.stderr)
        return 2
    path = pathlib.Path(sys.argv[1])
    try:
        text = path.read_text()
    except FileNotFoundError:
        print(f"patch_query_rows_any: {path}: not found (regen layout changed?)", file=sys.stderr)
        return 1

    if UNPATCHED not in text:
        if PATCHED in text:
            print(f"patch_query_rows_any: {path.name}: already [][]interface{{}} (no-op)")
            return 0
        print(
            f"patch_query_rows_any: {path.name}: neither {UNPATCHED} nor {PATCHED} found — "
            "the generator's model for the query response changed; re-cut this patch",
            file=sys.stderr,
        )
        return 1

    count = text.count(UNPATCHED)
    text = text.replace(UNPATCHED, PATCHED)
    path.write_text(text)
    print(f"patch_query_rows_any: {path.name}: {count}x {UNPATCHED} -> {PATCHED}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
