#!/usr/bin/env python3
"""Patch the generated client's formatErrorMessage to carry error-body words.

BAR-8878 (the BAR-8277 walk finding): the openapi-generator template's
formatErrorMessage reads only RFC7807 Title/Detail from the decoded model.
The backend's refusal bodies are {"error": "<words>"} — declared as a plain
map in the API spec — so a 422 refusal surfaced through the SDK's Error()
as the bare status ("422 Unprocessable Entity"), and the words the API
answered with were only reachable via Body().

This script rewrites formatErrorMessage (and adds errorTextFromBody) in the
generated client.go so Error() falls back to the body's own error text when
the model carries no Title/Detail. generate.sh runs it after every
regeneration, so the hourly CI regen cannot drop the fix.

Failure modes are loud on purpose:
  - If the file already carries the patched function, the script is a no-op
    (idempotent across regens).
  - If neither the upstream text nor the patch marker is found, the script
    exits 1 — the generator's template has drifted (image bump), and the
    anchor here must be re-cut against the new template. A silent, stale
    patch would be worse than a failed regen.

Handtest coverage: handtest/databases_refusal_error_text_test.go (that
directory survives regeneration, unlike the generated layout).
"""

import pathlib
import sys

UPSTREAM = '''// format error message using title and detail when model implements rfc7807
func formatErrorMessage(status string, v interface{}) string {
\tstr := ""
\tmetaValue := reflect.ValueOf(v).Elem()

\tif metaValue.Kind() == reflect.Struct {
\t\tfield := metaValue.FieldByName("Title")
\t\tif field != (reflect.Value{}) {
\t\t\tstr = fmt.Sprintf("%s", field.Interface())
\t\t}

\t\tfield = metaValue.FieldByName("Detail")
\t\tif field != (reflect.Value{}) {
\t\t\tstr = fmt.Sprintf("%s (%s)", str, field.Interface())
\t\t}
\t}

\treturn strings.TrimSpace(fmt.Sprintf("%s %s", status, str))
}
'''

PATCHED = '''// format error message using title and detail when model implements rfc7807.
// BAR-8878 patch (scripts/patch_error_message.py — run by generate.sh after
// every regeneration): when the decoded model carries no RFC7807 Title/Detail
// — refusal bodies like {"error": "..."} decode into a plain map — Error()
// falls back to the body's own error text, so the words the API answered
// with reach the caller instead of the bare status.
func formatErrorMessage(status string, v interface{}) string {
\tstr := ""
\tmetaValue := reflect.ValueOf(v).Elem()

\tif metaValue.Kind() == reflect.Struct {
\t\tfield := metaValue.FieldByName("Title")
\t\tif field != (reflect.Value{}) {
\t\t\tstr = fmt.Sprintf("%s", field.Interface())
\t\t}

\t\tfield = metaValue.FieldByName("Detail")
\t\tif field != (reflect.Value{}) {
\t\t\tstr = fmt.Sprintf("%s (%s)", str, field.Interface())
\t\t}
\t}

\tif str == "" {
\t\tif msg := errorTextFromBody(v); msg != "" {
\t\t\treturn strings.TrimSpace(fmt.Sprintf("%s: %s", status, msg))
\t\t}
\t}

\treturn strings.TrimSpace(fmt.Sprintf("%s %s", status, str))
}

// errorTextFromBody extracts the error words from a decoded plain-map
// response body ({"error": "..."}). The backend's errmap tier owns the
// client-safe wording (BAR-8878); typed RFC7807 models keep the
// Title/Detail path above.
func errorTextFromBody(v interface{}) string {
\tswitch body := v.(type) {
\tcase map[string]interface{}:
\t\tif msg, _ := body["error"].(string); msg != "" {
\t\t\treturn msg
\t\t}
\tcase *map[string]interface{}:
\t\tif body != nil {
\t\t\tif msg, _ := (*body)["error"].(string); msg != "" {
\t\t\t\treturn msg
\t\t\t}
\t\t}
\t}
\treturn ""
}
'''

PATCH_MARKER = "errorTextFromBody"


def main() -> int:
    if len(sys.argv) != 2:
        print(f"usage: {sys.argv[0]} <path-to-client.go>", file=sys.stderr)
        return 2
    path = pathlib.Path(sys.argv[1])
    text = path.read_text()

    if PATCH_MARKER in text:
        print(f"{path}: formatErrorMessage already patched (BAR-8878); no-op")
        return 0

    if UPSTREAM not in text:
        print(
            f"{path}: ERROR — upstream formatErrorMessage not found.\n"
            "The generator template has drifted (image bump?). Re-cut the\n"
            "UPSTREAM/PATCHED pair in scripts/patch_error_message.py against\n"
            "the new template before proceeding. Refusing to patch blindly.",
            file=sys.stderr,
        )
        return 1

    path.write_text(text.replace(UPSTREAM, PATCHED, 1))
    print(f"{path}: formatErrorMessage patched (BAR-8878 error-body fallback)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
