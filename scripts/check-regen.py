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
  and counts as a weakening when the old one required anything. A scheme
  name the spec does not define enforces nothing (the generator emits no
  such credential), so undefined names are ignored on both sides: dev
  release now requires the defined BearerAuth where main's load-balancer
  ops carried a dangling ApiKeyAuth reference (BAR-9634), and that is an
  upgrade, not a weakening.

Both specs are folded to absolute route keys first (BAR-9634): the backend
moves route keys from absolute ("/api/v1/admin/agents") to base-relative
("admin/agents") while `basePath` stays `/api/v1`, and the generated client
prepends basePath itself, so a flip of the key in either direction must not
count as a removal. Folding adds the basePath to every path key that does
not already start with it (segment boundary: `/api/v1x` is not under
`/api/v1`).

Usage: check-regen.py <new-spec.json> <old-spec.json>
Exit 0: additive or identical. Exit 1: regressions (each printed as a
GitHub Actions ::error:: line). Exit 2: usage or parse error.
"""
import json
import sys

HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}


def fold_paths(spec):
    """Rewrite a spec's path keys to absolute routes (basePath + key).

    Keys already carrying the basePath stay as they are, so both sides of the
    comparison land on the same key space. When a base-relative key folds
    onto a key an already-prefixed key occupies, the base-relative copy wins:
    that is the direction the backend is moving, so it is the live one.
    """
    base = spec.get("basePath")
    if not isinstance(base, str):
        return spec
    base = base.rstrip("/")
    if not base:
        return spec
    prefix = base + "/"
    paths = spec.get("paths") or {}
    # Prefixed keys first (sort key False), base-relative keys last, so a
    # fold collision leaves the base-relative copy in place.
    ordered = sorted(
        paths,
        key=lambda r: not (isinstance(r, str) and r.startswith(prefix)),
    )
    folded = {}
    for route in ordered:
        if (
            isinstance(route, str)
            and route.startswith("/")
            and not route.startswith(prefix)
        ):
            key = base + route
        else:
            key = route
        if key in folded:
            folded[key] = {**folded[key], **paths[route]}
        else:
            folded[key] = paths[route]
    return {**spec, "paths": folded}


def load(path):
    with open(path) as f:
        return json.load(f)


def schemes(spec):
    """Names of the security schemes the spec defines."""
    defs = spec.get("securityDefinitions")
    if defs is None:  # OpenAPI 3 layout, for future-proofing
        defs = (spec.get("components") or {}).get("securitySchemes") or {}
    return set(defs)


def operations(spec):
    """(route, method) -> operation object."""
    out = {}
    for route, item in (spec.get("paths") or {}).items():
        if not isinstance(item, dict):
            continue
        for method, op in item.items():
            if method.lower() in HTTP_METHODS and isinstance(op, dict):
                out[(route, method.lower())] = op
    return out


def parameters(spec, route, op):
    """(name, in) pairs visible to the operation: path-item + operation level."""
    out = set()
    item = (spec.get("paths") or {}).get(route) or {}
    for p in item.get("parameters", []) + op.get("parameters", []):
        if isinstance(p, dict) and p.get("name") is not None:
            out.add((p.get("name"), p.get("in")))
    return out


def required_schemes(spec, op):
    """Scheme names the operation requires: union over the requirement
    alternatives. Operation-level `security` replaces the global one.
    Undefined scheme names are dropped: a reference to a scheme the spec
    does not define enforces nothing (BAR-9634)."""
    defined = schemes(spec)
    sec = op["security"] if "security" in op else spec.get("security") or []
    names = set()
    for req in sec:
        if isinstance(req, dict):
            names.update(req)
    return names & defined


def regressions(new_spec, old_spec):
    # Compare on absolute routes so a basePath flip is not a removal (BAR-9634).
    new_spec = fold_paths(new_spec)
    old_spec = fold_paths(old_spec)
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

        need_old = required_schemes(old_spec, op_old)
        need_new = required_schemes(new_spec, op_new)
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
