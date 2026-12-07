#!/usr/bin/env python3
"""Patch the generated client so undocumented error statuses carry body words.

BAR-10550 (the BAR-8277 walk finding): when a status the API spec does not
declare for a route arrives — e.g. the dump-export status gate answers 409
while the swagger declares the refusal as 422 — the generated Execute has no
decode branch for it and the error is constructed as

    newErr := &GenericOpenAPIError{
        body:  localVarBody,
        error: localVarHTTPResponse.Status,
    }

so Error() is the bare status ("409 Conflict") and the typed words the API
answered with are only reachable via Body(). This is the undocumented-status
sibling of the BAR-8878 gap (documented map-error branches lose the words in
formatErrorMessage).

generate.sh runs this script after patch_error_message.py so the hourly CI
regen cannot drop the fix. It rewrites the constructor literal in every
api_*.go to fold the body's {"error": ...} / {"message": ...} words into the
message ("<status>: <words>") via foldErrorStatus and errorWordsFromRawBody
in client.go (appended here too, after errorTextFromBody).

Failure modes are loud on purpose:
  - Idempotent: a constructor already carrying foldErrorStatus, or a
    client.go already carrying the helpers, is a no-op across regens.
  - If --client is given and the file carries neither the helpers nor the
    errorTextFromBody anchor, exit 1 — patch_error_message.py has not run,
    or the template drifted.
  - If no constructor literal is found in any passed file (none upstream,
    none already patched), exit 1 — the generator's template has drifted
    (image bump?) and the anchor here must be re-cut. A silent, stale patch
    would be worse than a failed regen.

Handtest coverage: handtest/export_dump_refusal_error_text_test.go (that
directory survives regeneration, unlike the generated layout).
"""

import argparse
import pathlib
import re
import sys

# The generated undocumented-status constructor. Kept strict on the gofmt
# alignment ("body:" takes two spaces, "error:" one) so a template drift
# fails loudly instead of silently skipping sites.
UPSTREAM_RE = re.compile(
    r"(&GenericOpenAPIError\{\n\t+body:  localVarBody,\n\t+error: )"
    r"localVarHTTPResponse\.Status"
    r"(,\n\t+\})"
)

FOLDED = r"\g<1>foldErrorStatus(localVarHTTPResponse.Status, localVarBody)\g<2>"

HELPERS_MARKER = "func foldErrorStatus"

CLIENT_ANCHOR = "// errorTextFromBody extracts the error words from a decoded plain-map"

CLIENT_HELPERS = """

// foldErrorStatus is the constructor error for statuses the API spec does
// not declare for a route (BAR-10550 patch,
// scripts/patch_undocumented_error_status.py — run by generate.sh after
// every regeneration): the generated Execute has no decode branch for such
// a status (e.g. a 409 gate refusal the swagger declares as 422), so there
// is no decoded model to format — only the raw response body. Error() must
// still carry the words the API answered with, not the bare status.
func foldErrorStatus(status string, body []byte) string {
\tif msg := errorWordsFromRawBody(body); msg != "" {
\t\treturn strings.TrimSpace(fmt.Sprintf("%s: %s", status, msg))
\t}
\treturn status
}

// errorWordsFromRawBody extracts the error words from a raw JSON response
// body ({"error": "..."} or {"message": "..."}). The backend's errmap tier
// owns the client-safe wording (BAR-8878); anything that is not JSON with
// one of those keys (a proxy's HTML error page, an empty body) surfaces as
// the bare status, exactly as before this patch.
func errorWordsFromRawBody(body []byte) string {
\tvar m map[string]interface{}
\tif err := json.Unmarshal(body, &m); err != nil {
\t\treturn ""
\t}
\tif s, _ := m["error"].(string); s != "" {
\t\treturn s
\t}
\tif s, _ := m["message"].(string); s != "" {
\t\treturn s
\t}
\treturn ""
}
"""


def patch_client(path: pathlib.Path) -> int:
    text = path.read_text()
    if HELPERS_MARKER in text:
        print(f"{path}: foldErrorStatus already present (BAR-10550); no-op")
        return 0
    if CLIENT_ANCHOR not in text:
        print(
            f"{path}: ERROR — neither the BAR-10550 helpers nor the BAR-8878\n"
            "anchor (errorTextFromBody) found. Run patch_error_message.py\n"
            "first (generate.sh already does), or re-cut the anchor against\n"
            "the new template. Refusing to patch blindly.",
            file=sys.stderr,
        )
        return 1
    path.write_text(text.rstrip("\n") + CLIENT_HELPERS)
    print(f"{path}: foldErrorStatus/errorWordsFromRawBody added (BAR-10550)")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    parser.add_argument("api_files", nargs="*", help="generated api_*.go files")
    parser.add_argument("--client", help="generated client.go (gets the helper funcs)")
    args = parser.parse_args()

    if not args.api_files and not args.client:
        parser.error("pass api_*.go files and/or --client client.go")

    total_upstream = 0
    for name in args.api_files:
        path = pathlib.Path(name)
        text = path.read_text()
        text, n = UPSTREAM_RE.subn(FOLDED, text)
        if n:
            path.write_text(text)
            total_upstream += n
            print(f"{path}: {n} undocumented-status constructor(s) folded (BAR-10550)")
        elif FOLDED.split("(")[0] + "(" in text:
            print(f"{path}: constructors already folded (BAR-10550); no-op")

    if args.api_files and total_upstream == 0 and "foldErrorStatus" not in pathlib.Path(args.api_files[0]).read_text():
        print(
            "ERROR — no undocumented-status constructor found in any passed\n"
            "file. The generator template has drifted (image bump?). Re-cut\n"
            "UPSTREAM_RE in scripts/patch_undocumented_error_status.py\n"
            "against the new template before proceeding. Refusing to\n"
            "patch blindly.",
            file=sys.stderr,
        )
        return 1

    if args.client:
        code = patch_client(pathlib.Path(args.client))
        if code != 0:
            return code

    return 0


if __name__ == "__main__":
    sys.exit(main())
