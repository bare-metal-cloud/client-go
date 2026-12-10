#!/usr/bin/env python3
"""Normalize the backend's swag output so openapi-generator accepts it.

swag (the backend's annotation->spec generator) emits four defects this
pipeline tolerates until the backend annotations are fixed:

1. Some operations have no `responses` section (8 known cases). The
   generator refuses those; we backfill an untyped 200.
2. Wildcard routes can declare a `{param}` in the path without defining it
   (1 known case: /clusters/{id}/k8s-watch/{proxyPath}). We backfill a
   required string path parameter.
3. No operation has an operationId, so the generator derives names from the
   route and can collide (it also emitted duplicate Go types for the two
   operations tagged "vault" AND "org", once per tag file). We assign every
   operation a deterministic operationId (method + route, e.g.
   postOrgsOrg_idVaultRotatePassword) and trim multi-tag operations to the
   first tag.
4. A Go `map[string]any` field is written as `"additionalProperties": {}`. An
   empty schema already means "any value", but openapi-generator reads the
   empty object as a nested free-form map and emits
   `map[string]map[string]interface{}` (3 known cases:
   handlers.deploykitResolveRequest.input, handlers.ResolveRequirementRequest.payload,
   services.Consequence.evidence), so `{"input":{"domain":"x"}}` cannot be sent.
   The schema-equivalent boolean form `true` generates `map[string]interface{}`.
   We rewrite every empty-schema `additionalProperties: {}` to `true`, wherever
   it sits in the document.

5. Backend #5399 moves route keys from absolute ("/api/v1/admin/agents") to
   base-relative ("admin/agents") with `basePath: /api/v1`. The generated
   client prepends basePath itself, so a key still carrying the prefix makes
   it request /api/v1/api/v1/... and 404 (BAR-9440). The client-go spec is
   canonical base-relative: every path key that starts with `basePath + "/"`
   (segment boundary; `/api/v1x` is not a match) is re-keyed base-relative,
   and a collision with an existing key refuses the whole rewrite.

   The id derived from the key covers keys that still carry the prefix, but
   upstream can flip a key to base-relative BEFORE the spec reaches this
   script (the four load-balancer routes did exactly that), and a key that
   arrives stripped derives a shorter id (GetClustersIdLoadBalancer) that
   renames the SDK method main published (GetApiV1ClustersIdLoadBalancer).
   So the ids are pinned to the reference spec: the second argument is the
   spec main carries (`git show HEAD:spec/swagger.json`, which generate.sh
   also hands the guard). Any operation whose folded absolute route + method
   exists in the reference reuses the reference's operationId verbatim; a
   route the reference does not name falls back to the derived id. Renaming
   a published SDK method is exactly what the reference must prevent, and
   deriving from the pre-strip key cannot see a key that was already
   stripped upstream.

6. A raw-upload route declares `consumes: ["application/octet-stream"]`
   but no parameter to carry the bytes: swag drops a body when the handler
   annotation has `@Accept octet-stream` without a matching `@Param body`
   (4 known cases, BAR-11151 — each handler reads r.Body() directly:
   PUT /services/databases/{id}/import-dump/upload, POST
   /agent/support/bundles, POST
   /git/edge/{org_id}/{project_id}/{repo_ref}/git-receive-pack, PATCH
   /runner-runtime/runner-blob). Without a body the
   generator emits an upload method that sends no bytes at all. When an
   operation's consumes includes application/octet-stream and it declares
   no body/formData parameter, we backfill a required binary body param
   (`type: string, format: binary`) named `body`. Once the backend
   annotation gains the `@Param body`, swag emits the parameter itself and
   the backfill is a no-op.

Usage: normalize-spec.py spec/swagger.json [reference-spec.json]
   (rewrites the first file in place; exit 2 without rewriting on a basePath
   collision or an unreadable reference)
"""
import json
import re
import sys

HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}


def base_relative_renames(spec):
    """Paths to re-key so route keys are base-relative (BAR-9634).

    Returns (renames, fixes, errors): renames maps a prefixed key to the
    base-relative key it must become; errors lists collisions the caller
    must refuse (apply nothing when it is non-empty).
    """
    renames = {}
    fixes = []
    errors = []
    base = spec.get("basePath")
    if not isinstance(base, str):
        return renames, fixes, errors
    base = base.rstrip("/")
    if not base:  # "/" or "": every absolute key would match; nothing to strip
        return renames, fixes, errors
    prefix = base + "/"
    paths = spec.get("paths") or {}
    for route in paths:
        if not isinstance(route, str) or not route.startswith(prefix):
            continue
        stripped = route[len(prefix) - 1:]  # keeps the leading "/"
        if stripped in paths:
            errors.append(
                f"cannot re-key '{route}' to '{stripped}': "
                f"the spec already defines '{stripped}'"
            )
            continue
        renames[route] = stripped
        fixes.append(f"{route} -> {stripped} (basePath {base})")
    return renames, fixes, errors



def operation_id(method: str, route: str) -> str:
    parts = []
    for seg in route.strip("/").split("/"):
        if seg.startswith("{") and seg.endswith("}"):
            inner = seg[1:-1]
            parts.append(inner[:1].upper() + inner[1:])
        else:
            parts.append(seg[:1].upper() + seg[1:])
    return method.capitalize() + "".join(parts)


def free_empty_additional_properties(node, where: str = "") -> list:
    """Defect 4: rewrite empty-schema ``additionalProperties: {}`` to ``true``.

    Walks the whole document (definitions, paths, nested schemas). Only an
    empty object is rewritten: ``additionalProperties: {"$ref": ...}`` or any
    other real schema is left as it is.
    """
    fixes = []
    if isinstance(node, dict):
        for key, value in node.items():
            child = f"{where}.{key}" if where else key
            if key == "additionalProperties" and isinstance(value, dict) and not value:
                node[key] = True
                fixes.append(f"{where} (additionalProperties {{}} -> true)")
            else:
                fixes.extend(free_empty_additional_properties(value, child))
    elif isinstance(node, list):
        for index, value in enumerate(node):
            fixes.extend(free_empty_additional_properties(value, f"{where}[{index}]"))
    return fixes


def pinned_ids(reference):
    """{(absolute route, method): operationId} from the reference spec (BAR-9634).

    The reference is the spec main carries (generate.sh passes
    `git show HEAD:spec/swagger.json`). Folding to absolute routes with the
    reference's own basePath makes the lookup survive the key flip in either
    direction, so an operation whose key arrives already base-relative still
    finds the id main published. Operations without an operationId are not
    indexed: there is nothing to pin to.
    """
    index = {}
    base = reference.get("basePath")
    fold_base = base.rstrip("/") if isinstance(base, str) and base.rstrip("/") else None
    for route, item in (reference.get("paths") or {}).items():
        if not isinstance(route, str) or not isinstance(item, dict):
            continue
        key = route
        if (
            fold_base
            and route.startswith("/")
            and not route.startswith(fold_base + "/")
        ):
            key = fold_base + route
        for method, op in item.items():
            if (
                method.lower() in HTTP_METHODS
                and isinstance(op, dict)
                and op.get("operationId")
            ):
                index[(key, method.lower())] = op["operationId"]
    return index


def main() -> int:
    if len(sys.argv) not in (2, 3):
        print(__doc__)
        return 2
    path = sys.argv[1]
    with open(path) as f:
        spec = json.load(f)

    fixes = []

    renames, rekey_fixes, errors = base_relative_renames(spec)
    if errors:
        for e in errors:
            print(f"::error::normalize-spec: {e}")
        print("normalize-spec: refusing to rewrite the spec: a base-relative key "
              "and a key still carrying the basePath define the same route. Fix "
              "the collisions above first (this is a backend spec bug).")
        return 2

    reference_index = {}
    if len(sys.argv) == 3:
        try:
            with open(sys.argv[2]) as f:
                reference_index = pinned_ids(json.load(f))
        except (OSError, ValueError) as e:
            print(f"::error::normalize-spec: cannot read or parse the reference "
                  f"spec: {e}")
            return 2

    # Defect 3 + the BAR-9634 pin: give every operation its SDK name. The
    # reference wins when it names the same absolute route + method: a key
    # upstream already stripped would derive a shorter id
    # (GetClustersIdLoadBalancer) that renames the method main published
    # (GetApiV1ClustersIdLoadBalancer), so the pin restores it. Derivation
    # uses the key BEFORE stripping (a key still carrying the prefix derives
    # its ApiV1* name), and the assignment runs before the re-key below.
    base = spec.get("basePath")
    base = base.rstrip("/") if isinstance(base, str) and base.rstrip("/") else None
    for route, item in spec.get("paths", {}).items():
        if not isinstance(item, dict):
            continue
        abs_route = route
        if (
            base
            and isinstance(route, str)
            and route.startswith("/")
            and not route.startswith(base + "/")
        ):
            abs_route = base + route
        for method, op in item.items():
            if method.lower() not in HTTP_METHODS or not isinstance(op, dict):
                continue
            pinned = reference_index.get((abs_route, method.lower()))
            if pinned:
                if op.get("operationId") != pinned:
                    fixes.append(
                        f"{method.upper()} {route} (operationId -> {pinned}, "
                        f"pinned by the reference spec)"
                    )
                op["operationId"] = pinned
            elif not op.get("operationId"):
                candidate = operation_id(method, route)
                op["operationId"] = candidate
                suffix = ", from the key before stripping" if route in renames else ""
                fixes.append(
                    f"{method.upper()} {route} (+operationId {candidate}{suffix})"
                )

    if renames:
        spec["paths"] = {
            renames.get(route, route): item for route, item in spec["paths"].items()
        }
    fixes = rekey_fixes + fixes

    for route, item in spec.get("paths", {}).items():
        declared = {
            p.get("name")
            for p in item.get("parameters", [])
            if isinstance(p, dict) and p.get("in") == "path"
        }
        for method, op in item.items():
            if method.lower() not in HTTP_METHODS:
                continue
            if not op.get("responses"):
                op["responses"] = {"200": {"description": "OK"}}
                fixes.append(f"{method.upper()} {route} (+responses)")

            ins = {
                p.get("in")
                for p in op.get("parameters", [])
                if isinstance(p, dict)
            }
            if (
                "application/octet-stream" in (op.get("consumes") or [])
                and not ins & {"body", "formData"}
            ):
                op.setdefault("parameters", []).append(
                    {
                        "name": "body",
                        "in": "body",
                        "required": True,
                        "description": (
                            "The raw bytes (backfilled by normalize-spec: the "
                            "operation declares it consumes a byte stream but "
                            "declares no body parameter)"
                        ),
                        "schema": {"type": "string", "format": "binary"},
                    }
                )
                fixes.append(f"{method.upper()} {route} (+body param, binary)")

            op_paths = {
                p.get("name")
                for p in op.get("parameters", [])
                if isinstance(p, dict) and p.get("in") == "path"
            }
            for name in sorted(
                set(re.findall(r"\{([^}]+)\}", route)) - declared - op_paths
            ):
                op.setdefault("parameters", []).append(
                    {
                        "type": "string",
                        "description": "Path segment (backfilled by normalize-spec)",
                        "name": name,
                        "in": "path",
                        "required": True,
                    }
                )
                fixes.append(f"{method.upper()} {route} (+param {name})")

            tags = op.get("tags")
            if tags and len(tags) > 1:
                op["tags"] = tags[:1]
                fixes.append(f"{method.upper()} {route} (tags {tags} -> {tags[:1]})")

    fixes.extend(free_empty_additional_properties(spec))

    with open(path, "w") as f:
        json.dump(spec, f, indent=2)
        f.write("\n")

    print(f"normalize-spec: applied {len(fixes)} fix(es)")
    for f_ in fixes:
        print(f"  {f_}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
