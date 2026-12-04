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



class TestCheckRegenBasePathCanonicalization(unittest.TestCase):
    """swag writes a route with or without the declared basePath prefix
    depending on the @Router annotation (normalize-spec.py defect 5). A
    spelling change between regenerations is a rename, not an operation
    removal — and a real removal under either spelling is still refused."""

    PREFIXED = {
        "swagger": "2.0",
        "basePath": "/api/v1",
        "securityDefinitions": {
            "Bearer": {"type": "apiKey", "in": "header", "name": "Authorization"},
        },
        "security": [{"Bearer": []}],
        "paths": {
            "/api/v1/clusters/{id}/load-balancer": {
                "parameters": [
                    {"name": "id", "in": "path", "type": "string", "required": True},
                ],
                "get": {
                    "tags": ["clusters"],
                    "security": [{"Bearer": []}],
                    "parameters": [{"name": "verbose", "in": "query", "type": "boolean"}],
                    "responses": {"200": {"description": "OK"}},
                },
                "delete": {
                    "tags": ["clusters"],
                    "responses": {"204": {"description": "No Content"}},
                },
            },
            "/clusters": {
                "post": {"tags": ["clusters"], "responses": {"201": {"description": "Created"}}},
            },
        },
    }

    def test_route_spelling_change_passes(self):
        # BAR-8393 flipped the annotation to base-relative: same operations,
        # written relative to the declared basePath.
        new = json.loads(json.dumps(self.PREFIXED))
        item = new["paths"].pop("/api/v1/clusters/{id}/load-balancer")
        new["paths"]["/clusters/{id}/load-balancer"] = item
        self.assertEqual(run_check(new, self.PREFIXED), [])

    def test_operation_removed_under_either_spelling_is_refused(self):
        new = json.loads(json.dumps(self.PREFIXED))
        del new["paths"]["/api/v1/clusters/{id}/load-balancer"]["delete"]
        problems = run_check(new, self.PREFIXED)
        self.assertTrue(
            any("DELETE /clusters/{id}/load-balancer removed" in p for p in problems),
            problems,
        )

    def test_parameter_removal_is_caught_across_spellings(self):
        new = json.loads(json.dumps(self.PREFIXED))
        item = new["paths"].pop("/api/v1/clusters/{id}/load-balancer")
        del item["get"]["parameters"]
        new["paths"]["/clusters/{id}/load-balancer"] = item
        problems = run_check(new, self.PREFIXED)
        self.assertTrue(
            any("parameter 'verbose' (query) removed" in p for p in problems),
            problems,
        )

    def test_missing_path_item_does_not_crash_lookup(self):
        new = json.loads(json.dumps(self.PREFIXED))
        del new["paths"]["/api/v1/clusters/{id}/load-balancer"]
        problems = run_check(new, self.PREFIXED)
        self.assertTrue(any("removed" in p for p in problems), problems)

if __name__ == "__main__":
    unittest.main()
