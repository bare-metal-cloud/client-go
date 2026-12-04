#!/usr/bin/env python3
"""Unit tests for scripts/normalize-spec.py (stdlib unittest, no dependencies).

Run: python3 scripts/test_normalize_spec.py
"""

import contextlib
import importlib.util
import io
import json
import os
import sys
import tempfile
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))


def load_script():
    spec = importlib.util.spec_from_file_location(
        "normalize_spec", os.path.join(HERE, "normalize-spec.py")
    )
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


normalize_spec = load_script()

# The three fields swag writes from a Go `map[string]any`, at the nesting
# levels they really sit at, next to real object schemas that must not move.
FIXTURE = {
    "swagger": "2.0",
    "definitions": {
        "handlers.deploykitResolveRequest": {
            "type": "object",
            "properties": {
                "input": {"additionalProperties": {}},
                "blueprint": {"$ref": "#/definitions/x.Blueprint"},
                "target": {"type": "string"},
            },
        },
        "handlers.ResolveRequirementRequest": {
            "type": "object",
            "properties": {"payload": {"additionalProperties": {}}},
        },
        "services.Consequence": {
            "type": "object",
            "properties": {"evidence": {"additionalProperties": {}}},
        },
        "typed.Map": {
            "type": "object",
            "properties": {
                "values": {"type": "object", "additionalProperties": {"type": "string"}},
                "refs": {
                    "type": "object",
                    "additionalProperties": {"$ref": "#/definitions/x.Blueprint"},
                },
                "deep": {
                    "type": "object",
                    "properties": {"inner": {"additionalProperties": {}}},
                },
                "nested": {
                    "type": "object",
                    "properties": {"typed": {"type": "object", "additionalProperties": {"type": "integer"}}},
                },
            },
        },
        "x.Blueprint": {"type": "object", "properties": {"id": {"type": "string"}}},
    },
    "paths": {
        "/v1/apps/resolve": {
            "post": {
                "responses": {"200": {"description": "OK", "schema": {"$ref": "#/definitions/services.Consequence"}}},
                "parameters": [
                    {
                        "in": "body",
                        "name": "body",
                        "schema": {
                            "type": "object",
                            "properties": {
                                "input": {"additionalProperties": {}},
                                "facts": {"additionalProperties": {"$ref": "#/definitions/x.Blueprint"}},
                                "allOf": [{"additionalProperties": {}}],
                                "oneOf": [{"additionalProperties": {}}],
                            },
                        },
                    }
                ],
            }
        }
    },
}


def run(spec):
    with tempfile.TemporaryDirectory() as tmp:
        path = os.path.join(tmp, "swagger.json")
        with open(path, "w") as f:
            json.dump(spec, f)
        out = io.StringIO()
        old_argv = sys.argv
        sys.argv = ["normalize-spec.py", path]
        try:
            with contextlib.redirect_stdout(out):
                normalize_spec.main()
        finally:
            sys.argv = old_argv
        with open(path) as f:
            return json.load(f), out.getvalue()


class NormalizeSpecFreeFormMaps(unittest.TestCase):
    """Defect 4: empty-schema additionalProperties becomes `true`."""

    def setUp(self):
        self.normalized, self.log = run(FIXTURE)

    def props(self, name):
        return self.normalized["definitions"][name]["properties"]

    def test_three_known_fields_become_true(self):
        self.assertIs(self.props("handlers.deploykitResolveRequest")["input"]["additionalProperties"], True)
        self.assertIs(self.props("handlers.ResolveRequirementRequest")["payload"]["additionalProperties"], True)
        self.assertIs(self.props("services.Consequence")["evidence"]["additionalProperties"], True)

    def test_found_everywhere_in_the_document(self):
        body = self.normalized["paths"]["/v1/apps/resolve"]["post"]["parameters"][0]["schema"]["properties"]
        self.assertIs(body["input"]["additionalProperties"], True)
        self.assertIs(body["allOf"][0]["additionalProperties"], True)
        self.assertIs(body["oneOf"][0]["additionalProperties"], True)
        typed = self.props("typed.Map")
        self.assertIs(typed["deep"]["properties"]["inner"]["additionalProperties"], True)

    def test_real_object_schemas_untouched(self):
        body = self.normalized["paths"]["/v1/apps/resolve"]["post"]["parameters"][0]["schema"]["properties"]
        typed = self.props("typed.Map")
        self.assertEqual(body["facts"], {"additionalProperties": {"$ref": "#/definitions/x.Blueprint"}})
        self.assertEqual(self.props("handlers.deploykitResolveRequest")["blueprint"], {"$ref": "#/definitions/x.Blueprint"})
        self.assertEqual(typed["values"], {"type": "object", "additionalProperties": {"type": "string"}})
        self.assertEqual(typed["refs"], {"type": "object", "additionalProperties": {"$ref": "#/definitions/x.Blueprint"}})
        self.assertEqual(self.props("x.Blueprint"), {"id": {"type": "string"}})
        self.assertEqual(self.props("handlers.deploykitResolveRequest")["target"], {"type": "string"})

    def test_no_empty_additional_properties_left(self):
        def walk(node):
            if isinstance(node, dict):
                for key, value in node.items():
                    if key == "additionalProperties":
                        self.assertTrue(value is True or value, f"still empty: {node}")
                    walk(value)
            elif isinstance(node, list):
                for value in node:
                    walk(value)

        walk(self.normalized)

    def test_siblings_and_shape_preserved(self):
        expect = json.loads(json.dumps(FIXTURE))
        for d in expect["definitions"].values():
            for p in d["properties"].values():
                if p.get("additionalProperties") == {}:
                    p["additionalProperties"] = True
        inner = expect["definitions"]["typed.Map"]["properties"]["deep"]["properties"]["inner"]
        self.assertEqual(inner["additionalProperties"], {})
        inner["additionalProperties"] = True
        body = expect["paths"]["/v1/apps/resolve"]["post"]["parameters"][0]["schema"]["properties"]
        for p in list(body.values()) + body["allOf"] + body["oneOf"]:
            if isinstance(p, dict) and p.get("additionalProperties") == {}:
                p["additionalProperties"] = True
        # main() also applies defects 1-3 (operationId backfill) to paths.
        expect["paths"]["/v1/apps/resolve"]["post"]["operationId"] = "PostV1AppsResolve"
        self.assertEqual(self.normalized, expect)

    def test_fixes_log_names_each_site(self):
        # 7 rewrites + the fixture operation's backfilled operationId.
        self.assertIn("normalize-spec: applied 8 fix(es)", self.log)
        for site in (
            "definitions.handlers.deploykitResolveRequest.properties.input (additionalProperties {} -> true)",
            "definitions.handlers.ResolveRequirementRequest.properties.payload (additionalProperties {} -> true)",
            "definitions.services.Consequence.properties.evidence (additionalProperties {} -> true)",
        ):
            self.assertIn(site, self.log)


class NormalizeSpecCleanSpec(unittest.TestCase):
    def test_spec_without_defect_is_unchanged(self):
        spec = {
            "swagger": "2.0",
            "paths": {
                "/v1/things": {
                    "operationId": "getThings",
                    "get": {
                        "operationId": "getThings",
                        "responses": {"200": {"description": "OK"}},
                    },
                }
            },
        }
        normalized, log = run(spec)
        self.assertEqual(normalized, spec)
        self.assertIn("applied 0 fix(es)", log)


class NormalizeSpecBasePathStrip(unittest.TestCase):
    """Defect 5: a route carrying the declared basePath prefix (swag writes
    it when the @Router annotation spells the full path) is stripped to the
    one canonical relative spelling, so the rendered spec stops mixing two
    spellings of the same URL and generated clients stop building doubled
    /api/v1/api/v1/... paths (backend#4683)."""

    SPEC = {
        "swagger": "2.0",
        "basePath": "/api/v1",
        "paths": {
            "/api/v1/clusters/{id}/load-balancer": {
                "get": {"responses": {"200": {"description": "OK"}}},
            },
            "/clusters/{id}/load-balancer/verify": {
                "post": {"responses": {"200": {"description": "OK"}}},
            },
            "/api/v1/admin/cloudflare/capacity": {
                "get": {"responses": {"200": {"description": "OK"}}},
            },
        },
    }

    def test_prefixed_routes_are_stripped_to_relative(self):
        normalized, log = run(json.loads(json.dumps(self.SPEC)))
        self.assertEqual(
            sorted(normalized["paths"]),
            [
                "/admin/cloudflare/capacity",
                "/clusters/{id}/load-balancer",
                "/clusters/{id}/load-balancer/verify",
            ],
        )
        self.assertIn(
            "get", normalized["paths"]["/clusters/{id}/load-balancer"]
        )
        self.assertIn("/clusters/{id}/load-balancer (strip basePath)", log)
        self.assertIn("/admin/cloudflare/capacity (strip basePath)", log)

    def test_relative_routes_are_left_alone(self):
        normalized, _ = run(json.loads(json.dumps(self.SPEC)))
        self.assertIn(
            "/clusters/{id}/load-balancer/verify", normalized["paths"]
        )

    def test_basePath_root_route_becomes_slash(self):
        spec = {
            "swagger": "2.0",
            "basePath": "/api/v1",
            "paths": {"/api/v1": {"get": {"responses": {"200": {"description": "OK"}}}}},
        }
        normalized, log = run(spec)
        self.assertIn("/", normalized["paths"])
        self.assertNotIn("/api/v1", normalized["paths"])

    def test_no_basePath_leaves_routes_alone(self):
        spec = json.loads(json.dumps(self.SPEC))
        del spec["basePath"]
        normalized, log = run(spec)
        self.assertIn("/api/v1/clusters/{id}/load-balancer", normalized["paths"])
        self.assertNotIn("strip basePath", log)


if __name__ == "__main__":
    unittest.main()
