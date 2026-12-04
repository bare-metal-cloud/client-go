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


def _run(spec):
    """Returns (spec read back from disk, log, main()'s exit code)."""
    with tempfile.TemporaryDirectory() as tmp:
        path = os.path.join(tmp, "swagger.json")
        with open(path, "w") as f:
            json.dump(spec, f)
        out = io.StringIO()
        old_argv = sys.argv
        sys.argv = ["normalize-spec.py", path]
        try:
            with contextlib.redirect_stdout(out):
                code = normalize_spec.main()
        finally:
            sys.argv = old_argv
        with open(path) as f:
            return json.load(f), out.getvalue(), code


def run(spec):
    normalized, log, _code = _run(spec)
    return normalized, log


def run_code(spec):
    return _run(spec)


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


# BAR-9634, defect 5: a small cut-down spec with the key shapes that matter
# for the basePath re-key: two keys still carrying the prefix, one already
# base-relative, and one that only looks like a prefix match ("/api/v1x" is
# not under basePath "/api/v1" — no segment boundary).
BASEPATH_SPEC = {
    "swagger": "2.0",
    "basePath": "/api/v1",
    "paths": {
        "/api/v1/admin/agents": {
            "get": {
                "tags": ["admin"],
                "operationId": "GetApiV1AdminAgents",
                "responses": {"200": {"description": "OK"}},
            }
        },
        "/api/v1/admin/agents/{id}": {
            "get": {
                "tags": ["admin"],
                "operationId": "GetApiV1AdminAgentsId",
                "responses": {"200": {"description": "OK"}},
            }
        },
        "/admin/agents/count": {
            "get": {
                "tags": ["admin"],
                "operationId": "GetAdminAgentsCount",
                "responses": {"200": {"description": "OK"}},
            }
        },
        "/api/v1x/agents": {
            "get": {
                "tags": ["admin"],
                "operationId": "GetApiV1xAgents",
                "responses": {"200": {"description": "OK"}},
            }
        },
    },
}


class NormalizeSpecBasePath(unittest.TestCase):
    """Defect 5: keys still carrying the basePath prefix are re-keyed."""

    def test_prefixed_keys_stripped_operation_ids_unchanged(self):
        normalized, log = run(json.loads(json.dumps(BASEPATH_SPEC)))
        self.assertEqual(
            sorted(normalized["paths"]),
            ["/admin/agents", "/admin/agents/count", "/admin/agents/{id}", "/api/v1x/agents"],
        )
        # main carries 59 ApiV1* ids; they must not change (no SDK renames).
        self.assertEqual(
            normalized["paths"]["/admin/agents"]["get"]["operationId"],
            "GetApiV1AdminAgents",
        )
        self.assertEqual(
            normalized["paths"]["/admin/agents/{id}"]["get"]["operationId"],
            "GetApiV1AdminAgentsId",
        )
        self.assertEqual(
            normalized["paths"]["/admin/agents/count"]["get"]["operationId"],
            "GetAdminAgentsCount",
        )
        # The segment boundary: /api/v1x is not under /api/v1.
        self.assertEqual(
            normalized["paths"]["/api/v1x/agents"]["get"]["operationId"],
            "GetApiV1xAgents",
        )
        self.assertIn("/api/v1/admin/agents -> /admin/agents (basePath /api/v1)", log)
        self.assertIn("/api/v1/admin/agents/{id} -> /admin/agents/{id}", log)
        self.assertNotIn("/api/v1x/agents ->", log)

    def test_missing_operation_id_derived_from_key_before_stripping(self):
        # A fresh backend spec carries no operationIds; deriving from the
        # STRIPPED key would produce GetAdminAgents and rename the SDK
        # method. It must come from the key before stripping.
        spec = json.loads(json.dumps(BASEPATH_SPEC))
        del spec["paths"]["/api/v1/admin/agents"]["get"]["operationId"]
        normalized, log = run(spec)
        self.assertEqual(
            normalized["paths"]["/admin/agents"]["get"]["operationId"],
            "GetApiV1AdminAgents",
        )
        self.assertIn("(+operationId GetApiV1AdminAgents, from the key before stripping)", log)

    def test_collision_with_existing_relative_key_refused(self):
        # The backend flipped one route twice over: both spellings exist.
        spec = json.loads(json.dumps(BASEPATH_SPEC))
        spec["paths"]["/admin/agents"] = {
            "get": {
                "tags": ["admin"],
                "operationId": "GetAdminAgents",
                "responses": {"200": {"description": "OK"}},
            }
        }
        normalized, log, code = run_code(spec)
        self.assertEqual(code, 2)
        self.assertIn("already defines '/admin/agents'", log)
        # Refusal rewrites nothing.
        self.assertIn("/api/v1/admin/agents", normalized["paths"])
        self.assertIn("/admin/agents", normalized["paths"])

    def test_spec_without_basepath_untouched(self):
        # No basePath: behave exactly as before the fix, keys as written.
        spec = {
            "swagger": "2.0",
            "paths": {
                "/api/v1/agents": {
                    "get": {"responses": {"200": {"description": "OK"}}}
                }
            },
        }
        normalized, log = run(spec)
        self.assertEqual(sorted(normalized["paths"]), ["/api/v1/agents"])
        # operationId still derived from the key as written.
        self.assertEqual(
            normalized["paths"]["/api/v1/agents"]["get"]["operationId"],
            "GetApiV1Agents",
        )
        self.assertNotIn("-> ", log)
        self.assertIn("applied 1 fix(es)", log)

    def test_root_basepath_strips_nothing(self):
        # basePath "/" (or "") must not re-key every absolute path.
        spec = json.loads(json.dumps(BASEPATH_SPEC))
        spec["basePath"] = "/"
        normalized, _log = run(spec)
        self.assertEqual(sorted(normalized["paths"]), sorted(BASEPATH_SPEC["paths"]))


if __name__ == "__main__":
    unittest.main()
