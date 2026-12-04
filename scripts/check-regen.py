#!/usr/bin/env python3
"""Refuse a regeneration that would move the API backward (BAR-7444).

The hourly generate job fetches the newest dev-release spec and regenerates.
If that spec is OLDER than what this repo's main already carries (a release
branch lagging behind pre-dev-release), the regenerated client silently strips
operations, parameters, responses and auth from main — the failure client-go#15
nearly merged on 29 Nov (40 operations lost token auth).

This script compares the newly generated spec against the spec main carries
and exits non-zero when the new one removes anything:

- a security scheme (securityDefinitions entry),
- an operation (route + method),
- a parameter (name + in) of a surviving operation,
- a response (status code) of a surviving operation,
- or weakens an operation's required auth: the set of scheme names the
  operation requires (Bearer / Cookie / EncryptionKey, union over the
  security requirement alternatives) shrinks. An operation without its own
  `security` inherits the global one; an explicit empty list means "no auth"
  and counts as a weakening when the old one required anything.

Usage: check-regen.py <new-spec.json> <old-spec.json>
Exit 0: additive or identical. Exit 1: regressions (each printed as a
GitHub Actions ::error:: line). Exit 2: usage or parse error.
"""
import json
import sys

HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}


def load(path):
    with open(path) as f:
        return json.load(f)


def schemes(spec):
    """Names of the security schemes the spec defines."""
    defs = spec.get("securityDefinitions")
    if defs is None:  # OpenAPI 3 layout, for future-proofing
        defs = (spec.get("components") or {}).get("securitySchemes") or {}
    return set(defs)


def canonical_route(route, base):
    """Strip a declared basePath prefix so both compared spellings of a
    route (swag writes `/api/v1/x` or `/x` depending on the @Router
    annotation, see normalize-spec.py defect 5) map to one key."""
    if base:
        if route == base:
            return "/"
        if route.startswith(base + "/"):
            return route[len(base):]
    return route


def operations(spec):
    """(route, method) -> operation object. Routes are canonicalized
    against the spec's own basePath, so a route's spelling change between
    regenerations is not an operation removal."""
    base = (spec.get("basePath") or "").rstrip("/")
    out = {}
    for route, item in (spec.get("paths") or {}).items():
        if not isinstance(item, dict):
            continue
        route = canonical_route(route, base)
        for method, op in item.items():
            if method.lower() in HTTP_METHODS and isinstance(op, dict):
                out[(route, method.lower())] = op
    return out


def parameters(spec, route, op):
    """(name, in) pairs visible to the operation: path-item + operation level.
    `route` is canonicalized (see operations), so look it up against the
    canonical keys of the spec's paths."""
    out = set()
    base = (spec.get("basePath") or "").rstrip("/")
    item = None
    for raw, candidate in (spec.get("paths") or {}).items():
        if canonical_route(raw, base) == route:
            item = candidate
            break
    if item is None:
        item = {}
    for p in item.get("parameters", []) + op.get("parameters", []):
        if isinstance(p, dict) and p.get("name") is not None:
            out.add((p.get("name"), p.get("in")))
    return out


def required_schemes(spec, op):
    """Scheme names the operation requires: union over the requirement
    alternatives. Operation-level `security` replaces the global one."""
    sec = op["security"] if "security" in op else spec.get("security") or []
    names = set()
    for req in sec:
        if isinstance(req, dict):
            names.update(req)
    return names


def regressions(new_spec, old_spec):
    problems = []

    for name in sorted(schemes(old_spec) - schemes(new_spec)):
        problems.append(f"security scheme '{name}' removed")

    old_ops = operations(old_spec)
    new_ops = operations(new_spec)
    for key in sorted(set(old_ops) - set(new_ops)):
        route, method = key
        problems.append(f"operation {method.upper()} {route} removed")

    for key in sorted(set(old_ops) & set(new_ops)):
        route, method = key
        op_old, op_new = old_ops[key], new_ops[key]
        label = f"{method.upper()} {route}"

        missing = parameters(old_spec, route, op_old) - parameters(new_spec, route, op_new)
        for name, where in sorted(missing):
            problems.append(f"{label}: parameter '{name}' ({where}) removed")

        resp_old = set((op_old.get("responses") or {}))
        resp_new = set((op_new.get("responses") or {}))
        for code in sorted(resp_old - resp_new):
            problems.append(f"{label}: response {code} removed")

        # A scheme name that the spec does not define cannot have applied:
        # openapi-generator silently drops the requirement (the BAR-8393
        # load-balancer ops referenced a nonexistent "ApiKeyAuth" while the
        # generated client sent the real BearerAuth header). Weigh only
        # schemes that exist, on each side's own definitions.
        need_old = required_schemes(old_spec, op_old) & schemes(old_spec)
        need_new = required_schemes(new_spec, op_new) & schemes(new_spec)
        if not need_old <= need_new:
            problems.append(
                f"{label}: auth weakened, required {sorted(need_old)} now {sorted(need_new)}"
            )

    return problems


def main():
    if len(sys.argv) != 3:
        print(__doc__)
        return 2
    try:
        new_spec = load(sys.argv[1])
        old_spec = load(sys.argv[2])
    except (OSError, ValueError) as e:
        print(f"::error::check-regen: cannot read or parse spec: {e}")
        return 2

    problems = regressions(new_spec, old_spec)
    if not problems:
        print(f"check-regen: OK, no backward changes "
              f"({len(operations(new_spec))} operations)")
        return 0

    print(f"::error::check-regen: refusing regeneration: the new spec removes "
          f"{len(problems)} thing(s) the spec on main carries. Keeping the old branch.")
    for p in problems:
        print(f"::error::  {p}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
