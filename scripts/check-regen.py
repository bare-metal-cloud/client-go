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
- a schema definition (a `definitions` entry disappears), or a property of
  a surviving definition — the BAR-11786 family: a backend swagger rewrite
  dropped `password_source` from `services.DatabaseConnectionInfo` and this
  guard passed (the handtest caught it). A renamed property or definition
  fails the same way (the old name reports as a removal; the new name is an
  addition, which stays allowed). An ADDED property or definition, or a
  widened type, stays allowed — the guard reports removals only,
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

Deliberate backward moves: spec/regen-allow-removals.json records each
removal a card has ruled for (kind, method, folded absolute route, code or
name, one-line reason, card, backend PR). A problem matching an entry is
printed as a ::notice:: carrying that reason instead of failing the run;
an entry matching nothing is a stale-entry notice so the next person
deletes it — never an error. The mechanism is fail-closed: a typo'd entry
can only under-allow (the removal then still refuses), never over-allow,
and a structurally broken file exits 2. The same file applies when ci.yml
runs this script on a pull request's spec against the base branch's copy,
so a hand-edited spec cannot sneak a removal past review either (BAR-12243).

Usage: check-regen.py <new-spec.json> <old-spec.json>
Exit 0: additive or identical (allowed removals printed as ::notice::).
Exit 1: regressions (each printed as a GitHub Actions ::error:: line).
Exit 2: usage or parse error (including a broken allowance file).
"""
import json
import os
import sys

HTTP_METHODS = {"get", "post", "put", "patch", "delete", "head", "options", "trace"}

DEFAULT_ALLOWANCES = os.path.join(
    os.path.dirname(os.path.abspath(__file__)), "..", "spec", "regen-allow-removals.json"
)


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

    problems.extend(schema_regressions(new_spec, old_spec))

    return problems


def schema_definitions(spec):
    """The spec's named schema definitions (`definitions`; OpenAPI 3
    `components.schemas` for future-proofing, same as `schemes`)."""
    defs = spec.get("definitions")
    if defs is None:  # OpenAPI 3 layout, for future-proofing
        defs = (spec.get("components") or {}).get("schemas") or {}
    return defs


def schema_regressions(new_spec, old_spec):
    """Definitions (or their properties) the new spec lost (BAR-11788).

    Only removals report: an added property or definition is additive, and
    a widened type is never compared. A RENAME reports as the old name's
    removal — the honest shape, since a rename is a removal plus an
    addition and the removal is the backward move.
    """
    problems = []
    old_defs = schema_definitions(old_spec)
    new_defs = schema_definitions(new_spec)
    for name in sorted(set(old_defs) - set(new_defs)):
        problems.append(f"definition '{name}' removed")
    for name in sorted(set(old_defs) & set(new_defs)):
        old_def, new_def = old_defs[name], new_defs[name]
        old_props = old_def.get("properties") or {} if isinstance(old_def, dict) else {}
        new_props = new_def.get("properties") or {} if isinstance(new_def, dict) else {}
        for prop in sorted(set(old_props) - set(new_props)):
            problems.append(f"definition '{name}': property '{prop}' removed")
    return problems


def load_allowances(path=None):
    """Entries from spec/regen-allow-removals.json ([] when absent).

    Accepts a bare list or {"entries": [...]}. A structurally broken file
    raises: it would sit next to real removals looking like it allows them.
    A well-formed entry with a typo'd field is fine — it can only fail to
    match, and a failed match still refuses.
    """
    if path is None:
        path = DEFAULT_ALLOWANCES
    if not os.path.exists(path):
        return []
    with open(path) as f:
        data = json.load(f)
    if isinstance(data, dict):
        data = data.get("entries", [])
    if not isinstance(data, list) or not all(isinstance(e, dict) for e in data):
        raise ValueError(f"{path}: expected a list of objects (or {{'entries': [...]}})")
    return data


def problem_allowed(problem, entry):
    """Whether one allowance entry blesses exactly this problem string."""
    kind = entry.get("kind")
    method = str(entry.get("method") or "").upper()
    route = entry.get("route")
    if kind == "operation":
        return problem == f"operation {method} {route} removed"
    if kind == "response":
        return problem == f"{method} {route}: response {entry.get('code')} removed"
    if kind == "parameter":
        name = entry.get("name")
        prefix = f"{method} {route}: parameter '{name}' ("
        if entry.get("where"):
            return problem == f"{prefix}{entry['where']}) removed"
        # No location recorded: bless the name under any location.
        return problem.startswith(prefix) and problem.endswith(") removed")
    if kind == "scheme":
        return problem == f"security scheme '{entry.get('name')}' removed"
    if kind == "property":
        return problem == (
            f"definition '{entry.get('definition')}': property '{entry.get('name')}' removed"
        )
    if kind == "definition":
        return problem == f"definition '{entry.get('name')}' removed"
    # Anything unknown: such an entry only ever goes stale.
    return False


def describe_entry(entry):
    """Compact one-line rendering of an entry, for stale-entry notices."""
    bits = [
        str(entry.get(k) or "")
        for k in ("kind", "method", "route", "code", "definition", "name", "where")
    ]
    return " ".join(b for b in bits if b)


def allow(problems, entries):
    """Split guard problems by the allowance entries.

    Returns (refusals, notices, stale): refusals keep the problem wording
    and fail the run as before; a problem an entry names becomes a notice
    carrying the entry's reason and card; an entry that matched nothing is
    stale. Each entry blesses at most one problem.
    """
    refusals, notices, stale = [], [], []
    matched = set()
    for problem in problems:
        hit = next(
            (i for i, e in enumerate(entries) if i not in matched and problem_allowed(problem, e)),
            None,
        )
        if hit is None:
            refusals.append(problem)
            continue
        matched.add(hit)
        e = entries[hit]
        card = e.get("card") or "no card"
        pr = e.get("backend_pr") or "no backend PR"
        reason = e.get("reason") or "no reason recorded"
        notices.append(f"allowed removal ({card}, {pr}): {problem} — {reason}")
    for i, e in enumerate(entries):
        if i not in matched:
            stale.append(f"{describe_entry(e)} ({e.get('card') or 'no card'})")
    return refusals, notices, stale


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

    try:
        entries = load_allowances()
    except (OSError, ValueError) as e:
        print(f"::error::check-regen: cannot read or parse allowance file: {e}")
        return 2

    refusals, notices, stale = allow(regressions(new_spec, old_spec), entries)
    for n in notices:
        print(f"::notice::check-regen: {n}")
    for s in stale:
        print(f"::notice::check-regen: stale allowance entry (matches nothing; "
              f"delete it from spec/regen-allow-removals.json): {s}")
    if not refusals:
        ok = "check-regen: OK, no backward changes " \
             f"({len(operations(new_spec))} operations)"
        if notices:
            ok += f"; {len(notices)} allowed removal(s)"
        print(ok)
        return 0

    print(f"::error::check-regen: refusing regeneration: the new spec removes "
          f"{len(refusals)} thing(s) the spec on main carries. Keeping the old branch.")
    for p in refusals:
        print(f"::error::  {p}")
    return 1


if __name__ == "__main__":
    sys.exit(main())
