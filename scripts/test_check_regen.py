#!/usr/bin/env python3
"""Unit tests for scripts/check-regen.py (stdlib unittest, no dependencies).

Run: python3 scripts/test_check_regen.py
"""

import importlib.util
import json
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))


def load_script():
    spec = importlib.util.spec_from_file_location(
        "check_regen", os.path.join(HERE, "check-regen.py")
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


check_regen = load_script()

BASE_SPEC = {
    "swagger": "2.0",
    "securityDefinitions": {
        "Bearer": {"type": "apiKey", "in": "header", "name": "Authorization"},
        "Cookie": {"type": "apiKey", "in": "cookie", "name": "session"},
        "EncryptionKey": {"type": "apiKey", "in": "header", "name": "X-Encryption-Key"},
    },
    "security": [{"Bearer": []}],
    "paths": {
        "/clusters/{id}": {
            "parameters": [
                {"name": "id", "in": "path", "type": "string", "required": True},
            ],
            "get": {
                "tags": ["clusters"],
                "security": [{"Bearer": [], "EncryptionKey": []}],
                "parameters": [
                    {"name": "verbose", "in": "query", "type": "boolean"},
                ],
                "responses": {
                    "200": {"description": "OK"},
                    "404": {"description": "Not Found"},
                },
            },
            "delete": {
                "tags": ["clusters"],
                "responses": {"204": {"description": "No Content"}},
            },
        },
        "/clusters": {
            "post": {
                "tags": ["clusters"],
                "responses": {"201": {"description": "Created"}},
            },
        },
    },
}


def run_check(new_spec, old_spec):
    with tempfile.TemporaryDirectory() as d:
        new_path = os.path.join(d, "new.json")
        old_path = os.path.join(d, "old.json")
        for path, spec in ((new_path, new_spec), (old_path, old_spec)):
            with open(path, "w") as f:
                json.dump(spec, f)
        return check_regen.regressions(
            check_regen.load(new_path), check_regen.load(old_path)
        )


class TestCheckRegen(unittest.TestCase):
    def assert_refused(self, problems, needle):
        self.assertTrue(problems, "expected the guard to refuse this spec")
        self.assertTrue(
            any(needle in p for p in problems),
            f"no refusal mentions {needle!r}; got {problems}",
        )

    # --- refused: removals -------------------------------------------------
    def test_removing_an_operation_is_refused(self):
        new = json.loads(json.dumps(BASE_SPEC))
        del new["paths"]["/clusters"]["post"]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "POST /clusters removed")

    def test_dropping_bearer_on_one_operation_is_refused(self):
        # The exact shape of client-go#15: an operation that required
        # Bearer + EncryptionKey comes back requiring only EncryptionKey.
        new = json.loads(json.dumps(BASE_SPEC))
        new["paths"]["/clusters/{id}"]["get"]["security"] = [{"EncryptionKey": []}]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "GET /clusters/{id}: auth weakened")

    def test_inherited_auth_weakening_is_refused(self):
        # Shrinking the global requirement weakens every operation that
        # inherits it, even though no operation block changed.
        new = json.loads(json.dumps(BASE_SPEC))
        new["security"] = []
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "DELETE /clusters/{id}: auth weakened")

    def test_removing_a_security_scheme_is_refused(self):
        new = json.loads(json.dumps(BASE_SPEC))
        del new["securityDefinitions"]["EncryptionKey"]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "security scheme 'EncryptionKey' removed")

    def test_removing_a_parameter_is_refused(self):
        new = json.loads(json.dumps(BASE_SPEC))
        new["paths"]["/clusters/{id}"]["get"]["parameters"] = []
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "parameter 'verbose' (query) removed")

    def test_removing_a_path_item_parameter_is_refused(self):
        new = json.loads(json.dumps(BASE_SPEC))
        del new["paths"]["/clusters/{id}"]["parameters"]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "parameter 'id' (path) removed")

    def test_removing_a_response_is_refused(self):
        new = json.loads(json.dumps(BASE_SPEC))
        del new["paths"]["/clusters/{id}"]["get"]["responses"]["404"]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "GET /clusters/{id}: response 404 removed")

    def test_everything_removed_at_once_lists_each_class(self):
        new = json.loads(json.dumps(BASE_SPEC))
        del new["securityDefinitions"]["Cookie"]
        del new["paths"]["/clusters"]
        problems = run_check(new, BASE_SPEC)
        self.assert_refused(problems, "security scheme 'Cookie' removed")
        self.assert_refused(problems, "POST /clusters removed")
        # /clusters/{id} is a different path key and must survive untouched.
        self.assertFalse(any("/clusters/{id}" in p for p in problems))

    # --- accepted: additive or identical ------------------------------------
    def test_additive_spec_passes(self):
        new = json.loads(json.dumps(BASE_SPEC))
        new["securityDefinitions"]["ApiKey"] = {
            "type": "apiKey", "in": "header", "name": "X-Api-Key",
        }
        new["paths"]["/clusters"]["post"]["security"] = [
            {"Bearer": [], "ApiKey": []},
        ]
        new["paths"]["/clusters/{id}"]["get"]["responses"]["429"] = {
            "description": "Too Many Requests",
        }
        new["paths"]["/clusters/{id}"]["get"]["parameters"].append(
            {"name": "trace", "in": "query", "type": "boolean"},
        )
        new["paths"]["/vms"] = {
            "get": {"tags": ["vms"], "responses": {"200": {"description": "OK"}}},
        }
        self.assertEqual(run_check(new, BASE_SPEC), [])

    def test_identical_spec_passes(self):
        self.assertEqual(run_check(json.loads(json.dumps(BASE_SPEC)), BASE_SPEC), [])

    def test_reordering_and_reformatting_pass(self):
        # Key order and whitespace must not matter: the checker compares
        # structure, not bytes.
        reordered = {
            "paths": dict(reversed(list(BASE_SPEC["paths"].items()))),
            "security": BASE_SPEC["security"],
            "securityDefinitions": BASE_SPEC["securityDefinitions"],
            "swagger": BASE_SPEC["swagger"],
        }
        self.assertEqual(run_check(reordered, BASE_SPEC), [])


# BAR-9634: the backend flips route keys from absolute ("/api/v1/x") to
# base-relative ("x") while basePath stays "/api/v1", and the generated
# client prepends basePath itself. ALL_PREFIXED_OLD is the spec shape main
# carries (every key absolute); MIXED_NEW is the regenerated shape (the
# load-balancer routes flipped, clusters not yet). The route sets are the
# same, so the flip must compare equal in either direction.
def _lb_paths(prefix):
    p = "/api/v1" if prefix else ""
    return {
        f"{p}/load-balancers": {
            "get": {
                "tags": ["loadbalancers"],
                "security": [{"Bearer": []}],
                "responses": {"200": {"description": "OK"}},
            },
            "post": {
                "tags": ["loadbalancers"],
                "security": [{"Bearer": []}],
                "responses": {"201": {"description": "Created"}},
            },
        },
        f"{p}/load-balancers/{{id}}": {
            "parameters": [
                {"name": "id", "in": "path", "type": "string", "required": True},
            ],
            "get": {
                "tags": ["loadbalancers"],
                "security": [{"Bearer": []}],
                "parameters": [
                    {"name": "verbose", "in": "query", "type": "boolean"},
                ],
                "responses": {
                    "200": {"description": "OK"},
                    "404": {"description": "Not Found"},
                },
            },
            "delete": {
                "tags": ["loadbalancers"],
                "security": [{"Bearer": []}],
                "responses": {"204": {"description": "No Content"}},
            },
        },
    }


def _basepath_spec(paths):
    return {
        "swagger": "2.0",
        "basePath": "/api/v1",
        "securityDefinitions": dict(BASE_SPEC["securityDefinitions"]),
        "security": [{"Bearer": []}],
        "paths": paths,
    }


ALL_PREFIXED_OLD = _basepath_spec(
    {
        **_lb_paths(prefix=True),
        "/api/v1/clusters": {
            "get": {"tags": ["clusters"], "responses": {"200": {"description": "OK"}}},
        },
    }
)

MIXED_NEW = _basepath_spec(
    {
        **_lb_paths(prefix=False),  # flipped to base-relative
        "/api/v1/clusters": {       # not yet flipped
            "get": {"tags": ["clusters"], "responses": {"200": {"description": "OK"}}},
        },
    }
)


class TestBasePathFold(unittest.TestCase):
    """BAR-9634: a basePath flip of a route key must not count as a removal."""

    def assert_refused(self, problems, needle):
        self.assertTrue(problems, "expected the guard to refuse this spec")
        self.assertTrue(
            any(needle in p for p in problems),
            f"no refusal mentions {needle!r}; got {problems}",
        )

    def test_mixed_new_vs_all_prefixed_old_passes(self):
        # The regen that first carries the key flip (backend #5399) must not
        # be refused: 0 problems on the folded key space.
        self.assertEqual(run_check(MIXED_NEW, ALL_PREFIXED_OLD), [])

    def test_flip_back_to_all_prefixed_passes(self):
        # A flip in the other direction compares equal too.
        self.assertEqual(run_check(ALL_PREFIXED_OLD, MIXED_NEW), [])

    def test_deleting_a_load_balancer_operation_is_refused(self):
        new = json.loads(json.dumps(MIXED_NEW))
        del new["paths"]["/load-balancers/{id}"]["delete"]
        problems = run_check(new, ALL_PREFIXED_OLD)
        self.assert_refused(problems, "DELETE /api/v1/load-balancers/{id} removed")

    def test_auth_weakening_across_a_flip_is_refused(self):
        new = json.loads(json.dumps(MIXED_NEW))
        new["paths"]["/load-balancers"]["get"]["security"] = []
        problems = run_check(new, ALL_PREFIXED_OLD)
        self.assert_refused(problems, "GET /api/v1/load-balancers: auth weakened")

    def test_dropping_a_parameter_across_a_flip_is_refused(self):
        new = json.loads(json.dumps(MIXED_NEW))
        new["paths"]["/load-balancers/{id}"]["get"]["parameters"] = []
        problems = run_check(new, ALL_PREFIXED_OLD)
        self.assert_refused(
            problems,
            "GET /api/v1/load-balancers/{id}: parameter 'verbose' (query) removed",
        )

    def test_v1x_boundary_is_not_folded(self):
        # "/api/v1x" does not start with basePath "/api/v1" at a segment
        # boundary: it stays its own route (folded to /api/v1/api/v1x/agents
        # on both sides), and removing it is still a removal.
        old = json.loads(json.dumps(MIXED_NEW))
        old["paths"]["/api/v1x/agents"] = {
            "get": {"responses": {"200": {"description": "OK"}}},
        }
        problems = run_check(MIXED_NEW, old)
        self.assert_refused(problems, "/api/v1x/agents removed")

    def test_no_basepath_still_compares_raw_keys(self):
        # Without basePath nothing folds: a key flip counts exactly as it
        # did before this fix.
        old = {
            "swagger": "2.0",
            "paths": {
                "/api/v1/agents": {
                    "get": {"responses": {"200": {"description": "OK"}}}
                }
            },
        }
        new = {
            "swagger": "2.0",
            "paths": {
                "/agents": {"get": {"responses": {"200": {"description": "OK"}}}}
            },
        }
        problems = run_check(new, old)
        self.assert_refused(problems, "GET /api/v1/agents removed")

    def test_dangling_scheme_upgraded_to_defined_passes(self):
        # main's load-balancer ops require ApiKeyAuth, which no spec side
        # defines: it enforced nothing. Dev release now requires the defined
        # BearerAuth — an upgrade, not a weakening.
        old = json.loads(json.dumps(ALL_PREFIXED_OLD))
        new = json.loads(json.dumps(MIXED_NEW))
        for spec in (old, new):
            del spec["securityDefinitions"]["Bearer"]  # the old dangling name
            spec["securityDefinitions"]["BearerAuth"] = {
                "type": "apiKey", "in": "header", "name": "Authorization",
            }
            spec["security"] = []  # so the inherited requirement stays equal
        old["paths"]["/api/v1/load-balancers"]["get"]["security"] = [
            {"ApiKeyAuth": []},
        ]
        new["paths"]["/load-balancers"]["get"]["security"] = [
            {"BearerAuth": []},
        ]
        self.assertEqual(run_check(new, old), [])

    def test_defined_scheme_dropped_for_dangling_is_refused(self):
        # The reverse is still a real weakening: a defined scheme the old
        # spec required must not silently become a dangling name.
        old = json.loads(json.dumps(MIXED_NEW))
        new = json.loads(json.dumps(MIXED_NEW))
        old["paths"]["/load-balancers"]["get"]["security"] = [{"Bearer": []}]
        new["paths"]["/load-balancers"]["get"]["security"] = [{"ApiKeyAuth": []}]
        problems = run_check(new, old)
        self.assert_refused(problems, "GET /api/v1/load-balancers: auth weakened")


class TestAllowances(unittest.TestCase):
    """BAR-12243: a removal recorded in spec/regen-allow-removals.json turns
    its refusal into a notice; an entry that matches nothing is stale
    (notice, never error); anything not covered by an entry refuses as
    before. The mechanism must stay fail-closed: a typo'd entry can only
    under-allow (the removal then still refuses), never over-allow."""

    OP_ENTRY = {
        "kind": "operation",
        "method": "POST",
        "route": "/clusters",
        "reason": "route dead in code since P3 AG0; the stale annotations were removed with it",
        "card": "BAR-12758",
        "backend_pr": "bare-metal-cloud/backend#5932",
    }

    @staticmethod
    def spec_without_clusters_post():
        new = json.loads(json.dumps(BASE_SPEC))
        del new["paths"]["/clusters"]["post"]
        return new

    def test_allowed_removal_passes_with_a_notice(self):
        refusals, notices, stale = check_regen.allow(
            run_check(self.spec_without_clusters_post(), BASE_SPEC),
            [dict(self.OP_ENTRY)],
        )
        self.assertEqual(refusals, [])
        self.assertEqual(stale, [])
        self.assertEqual(len(notices), 1)
        self.assertIn("POST /clusters removed", notices[0])
        self.assertIn("BAR-12758", notices[0])
        self.assertIn("route dead in code since P3 AG0", notices[0])

    def test_other_response_code_removed_still_refused(self):
        # The entry blesses the 200's removal; the 404's removal on the same
        # operation is still a refusal (and the entry goes stale).
        new = json.loads(json.dumps(BASE_SPEC))
        del new["paths"]["/clusters/{id}"]["get"]["responses"]["404"]
        entry = {
            "kind": "response", "method": "GET", "route": "/clusters/{id}",
            "code": "200", "reason": "unused success shape",
            "card": "BAR-11788", "backend_pr": "backend#0",
        }
        refusals, notices, stale = check_regen.allow(run_check(new, BASE_SPEC), [entry])
        self.assertTrue(
            any("GET /clusters/{id}: response 404 removed" in p for p in refusals),
            f"expected the 404 removal to refuse; got {refusals}",
        )
        self.assertEqual(notices, [])
        self.assertEqual(len(stale), 1)

    def test_removal_matching_no_entry_still_refused(self):
        # A route no entry names refuses exactly as before.
        refusals, notices, stale = check_regen.allow(
            run_check(self.spec_without_clusters_post(), BASE_SPEC),
            [{
                "kind": "operation", "method": "DELETE", "route": "/clusters",
                "reason": "n/a", "card": "BAR-0", "backend_pr": "backend#0",
            }],
        )
        self.assertTrue(
            any("POST /clusters removed" in p for p in refusals),
            f"expected the POST removal to refuse; got {refusals}",
        )
        self.assertEqual(notices, [])
        self.assertEqual(len(stale), 1)

    def test_stale_entry_is_a_notice_not_an_error(self):
        # Nothing removed at all: the entry matches nothing, is reported
        # stale so the next person deletes it, and the spec still passes.
        refusals, notices, stale = check_regen.allow(
            run_check(json.loads(json.dumps(BASE_SPEC)), BASE_SPEC),
            [dict(self.OP_ENTRY)],
        )
        self.assertEqual(refusals, [])
        self.assertEqual(notices, [])
        self.assertEqual(len(stale), 1)
        self.assertIn("POST /clusters", stale[0])

    def test_parameter_response_and_scheme_entries_match(self):
        # Cookie is defined but required by nothing, so deleting it yields
        # exactly the scheme problem (EncryptionKey is still required by the
        # GET, so deleting THAT scheme is also an auth weakening — covered
        # by test_auth_weakening_has_no_entry_kind_and_always_refuses).
        new = json.loads(json.dumps(BASE_SPEC))
        new["paths"]["/clusters/{id}"]["get"]["parameters"] = []
        del new["paths"]["/clusters/{id}"]["get"]["responses"]["404"]
        del new["securityDefinitions"]["Cookie"]
        entries = [
            {
                "kind": "parameter", "method": "GET", "route": "/clusters/{id}",
                "name": "verbose", "where": "query", "reason": "r",
                "card": "BAR-1", "backend_pr": "b#1",
            },
            {
                "kind": "response", "method": "GET", "route": "/clusters/{id}",
                "code": "404", "reason": "r", "card": "BAR-2", "backend_pr": "b#2",
            },
            {
                "kind": "scheme", "name": "Cookie", "reason": "r",
                "card": "BAR-3", "backend_pr": "b#3",
            },
        ]
        refusals, notices, stale = check_regen.allow(run_check(new, BASE_SPEC), entries)
        self.assertEqual(refusals, [])
        self.assertEqual(len(notices), 3)
        self.assertEqual(stale, [])

    def test_parameter_entry_without_where_matches_any_location(self):
        new = json.loads(json.dumps(BASE_SPEC))
        new["paths"]["/clusters/{id}"]["get"]["parameters"] = []
        refusals, notices, stale = check_regen.allow(
            run_check(new, BASE_SPEC),
            [{
                "kind": "parameter", "method": "GET", "route": "/clusters/{id}",
                "name": "verbose", "reason": "r", "card": "BAR-4", "backend_pr": "b#4",
            }],
        )
        self.assertEqual(refusals, [])
        self.assertEqual(len(notices), 1)
        self.assertEqual(stale, [])

    def test_auth_weakening_has_no_entry_kind_and_always_refuses(self):
        # Rocky's format covers operation/response/parameter/scheme/property;
        # no kind blesses a weaker auth requirement, by design.
        new = json.loads(json.dumps(BASE_SPEC))
        new["paths"]["/clusters/{id}"]["get"]["security"] = [{"EncryptionKey": []}]
        entries = [dict(self.OP_ENTRY)]
        refusals, _, _ = check_regen.allow(run_check(new, BASE_SPEC), entries)
        self.assertTrue(
            any("auth weakened" in p for p in refusals),
            f"expected the auth weakening to refuse; got {refusals}",
        )

    def test_allowance_file_loading(self):
        with tempfile.TemporaryDirectory() as d:
            missing = os.path.join(d, "absent.json")
            self.assertEqual(check_regen.load_allowances(missing), [])

            path = os.path.join(d, "allow.json")
            with open(path, "w") as f:
                json.dump({"entries": [self.OP_ENTRY]}, f)
            self.assertEqual(check_regen.load_allowances(path), [self.OP_ENTRY])

            with open(path, "w") as f:
                f.write('{"entries": "broken"}')
            with self.assertRaises(ValueError):
                check_regen.load_allowances(path)

    def test_repo_allowance_file_is_well_formed(self):
        # The file this PR adds: exactly one entry, the agent install-commands
        # operation removal (BAR-12758). Keeps the live file parseable.
        entries = check_regen.load_allowances(
            os.path.join(HERE, "..", "spec", "regen-allow-removals.json")
        )
        self.assertEqual(len(entries), 1)
        e = entries[0]
        self.assertEqual(e["kind"], "operation")
        self.assertEqual(e["method"], "POST")
        self.assertEqual(e["route"], "/api/v1/agent/install/commands")
        self.assertEqual(e["card"], "BAR-12758")
        self.assertTrue(e.get("reason"))

    # ---- BAR-11788: schema definitions and properties ----

    DEF_SPEC = dict(BASE_SPEC, definitions={
        "services.DatabaseConnectionInfo": {
            "type": "object",
            "properties": {
                "host": {"type": "string"},
                "port": {"type": "integer"},
                "password": {"type": "string", "x-sensitive": True},
                "password_source": {"type": "string", "enum": ["escrow", "user"]},
            },
        },
        "services.DatabaseProbe": {
            "type": "object",
            "properties": {"status": {"type": "string"}},
        },
    })

    def test_dropped_property_refused_bar_11786(self):
        """The BAR-11786 drop: password_source vanished from
        services.DatabaseConnectionInfo; the guard must refuse."""
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseConnectionInfo"]["properties"]["password_source"]
        problems = run_check(new, self.DEF_SPEC)
        self.assertTrue(
            any("definition 'services.DatabaseConnectionInfo': property 'password_source' removed" in p for p in problems),
            f"expected the drop to refuse; got {problems}",
        )

    def test_renamed_property_refuses_as_a_removal(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        props = new["definitions"]["services.DatabaseConnectionInfo"]["properties"]
        props["password_origin"] = props.pop("password_source")
        problems = run_check(new, self.DEF_SPEC)
        self.assertTrue(
            any("property 'password_source' removed" in p for p in problems),
            f"the old name must report as a removal; got {problems}",
        )

    def test_removed_definition_refused(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseProbe"]
        problems = run_check(new, self.DEF_SPEC)
        self.assertTrue(
            any("definition 'services.DatabaseProbe' removed" in p for p in problems),
            f"expected the removal to refuse; got {problems}",
        )

    def test_added_property_and_definition_stay_allowed(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        new["definitions"]["services.DatabaseConnectionInfo"]["properties"]["tls_note"] = {"type": "string"}
        new["definitions"]["services.DatabaseExtra"] = {"type": "object", "properties": {"n": {"type": "integer"}}}
        self.assertEqual(run_check(new, self.DEF_SPEC), [])

    def test_widened_type_stays_allowed(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        props = new["definitions"]["services.DatabaseConnectionInfo"]["properties"]
        props["port"]["minimum"] = 1  # validation loosened, property kept
        del props["password"]["x-sensitive"]
        self.assertEqual(run_check(new, self.DEF_SPEC), [])

    def test_property_allowance_blesses_exact_drop(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseConnectionInfo"]["properties"]["password_source"]
        entry = {
            "kind": "property",
            "definition": "services.DatabaseConnectionInfo",
            "name": "password_source",
            "reason": "deliberate API removal",
            "card": "BAR-XXXX",
            "backend_pr": "bare-metal-cloud/backend#0000",
        }
        refusals, notices, stale = check_regen.allow(run_check(new, self.DEF_SPEC), [entry])
        self.assertEqual(refusals, [])
        self.assertEqual(len(notices), 1)
        self.assertIn("password_source", notices[0])
        self.assertEqual(stale, [])

    def test_property_allowance_for_wrong_definition_goes_stale(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseConnectionInfo"]["properties"]["password_source"]
        entry = {"kind": "property", "definition": "services.OtherInfo", "name": "password_source"}
        _, _, stale = check_regen.allow(run_check(new, self.DEF_SPEC), [entry])
        self.assertEqual(len(stale), 1, "an entry naming the wrong definition must not bless the drop")

    def test_definition_allowance_blesses_exact_removal(self):
        """A deliberate removal of a whole definition is recorded with
        kind=definition and the definition's name."""
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseProbe"]
        entry = {
            "kind": "definition",
            "name": "services.DatabaseProbe",
            "reason": "deliberate API removal",
            "card": "BAR-XXXX",
            "backend_pr": "bare-metal-cloud/backend#0000",
        }
        refusals, notices, stale = check_regen.allow(run_check(new, self.DEF_SPEC), [entry])
        self.assertEqual(refusals, [])
        self.assertEqual(len(notices), 1)
        self.assertIn("services.DatabaseProbe", notices[0])
        self.assertEqual(stale, [])

    def test_definition_allowance_for_wrong_name_goes_stale(self):
        new = json.loads(json.dumps(self.DEF_SPEC))
        del new["definitions"]["services.DatabaseProbe"]
        entry = {"kind": "definition", "name": "services.OtherProbe"}
        refusals, _, stale = check_regen.allow(run_check(new, self.DEF_SPEC), [entry])
        self.assertEqual(len(refusals), 1, "an entry naming the wrong definition must not bless the removal")
        self.assertEqual(len(stale), 1)


if __name__ == "__main__":
    unittest.main()
