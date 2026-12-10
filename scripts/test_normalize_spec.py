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


def _run_argv(argv):
    """Runs main() with an explicit argv; returns (log, exit code)."""
    out = io.StringIO()
    old_argv = sys.argv
    sys.argv = list(argv)
    try:
        with contextlib.redirect_stdout(out):
            code = normalize_spec.main()
    finally:
        sys.argv = old_argv
    return out.getvalue(), code


def _run(spec, reference=None):
    """Returns (spec read back from disk, log, main()'s exit code)."""
    with tempfile.TemporaryDirectory() as tmp:
        path = os.path.join(tmp, "swagger.json")
        with open(path, "w") as f:
            json.dump(spec, f)
        argv = ["normalize-spec.py", path]
        if reference is not None:
            ref_path = os.path.join(tmp, "reference.json")
            with open(ref_path, "w") as f:
                json.dump(reference, f)
            argv.append(ref_path)
        log, code = _run_argv(argv)
        with open(path) as f:
            return json.load(f), log, code


def run(spec, reference=None):
    normalized, log, _code = _run(spec, reference=reference)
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


# BAR-9634 must-fix (review of 4f0ca8d): upstream can flip a route key to
# base-relative BEFORE this script runs (the four load-balancer routes did),
# and the id derived from the stripped key (GetClustersIdLoadBalancer) renames
# the SDK method main published (GetApiV1ClustersIdLoadBalancer). The optional
# second argument is the spec main carries; every operation whose folded
# absolute route + method it names keeps that id verbatim.
REFERENCE_SPEC = {
    "swagger": "2.0",
    "basePath": "/api/v1",
    "paths": {
        # The four load-balancer routes, in the absolute-key shape main has.
        "/api/v1/clusters/{id}/load-balancer": {
            "get": {
                "operationId": "GetApiV1ClustersIdLoadBalancer",
                "responses": {"200": {"description": "OK"}},
            },
            "post": {
                "operationId": "PostApiV1ClustersIdLoadBalancer",
                "responses": {"201": {"description": "Created"}},
            },
            "delete": {
                "operationId": "DeleteApiV1ClustersIdLoadBalancer",
                "responses": {"204": {"description": "No Content"}},
            },
        },
        "/api/v1/clusters/{id}/load-balancer/verify": {
            "post": {
                "operationId": "PostApiV1ClustersIdLoadBalancerVerify",
                "responses": {"200": {"description": "OK"}},
            }
        },
        # A route main already keys base-relative (478 of its 533 keys).
        "/admin/agents": {
            "get": {
                "operationId": "GetApiV1AdminAgents",
                "responses": {"200": {"description": "OK"}},
            }
        },
    },
}

LB_INPUT_FLIPPED = {
    "swagger": "2.0",
    "basePath": "/api/v1",
    "paths": {
        # Upstream flipped these keys itself: base-relative, no operationIds.
        "/clusters/{id}/load-balancer": {
            "get": {"responses": {"200": {"description": "OK"}}},
            "post": {"responses": {"201": {"description": "Created"}}},
            "delete": {"responses": {"204": {"description": "No Content"}}},
        },
        "/clusters/{id}/load-balancer/verify": {
            "post": {"responses": {"200": {"description": "OK"}}},
        },
        # A route the reference does not know: keeps the derived id.
        "/vms": {"get": {"responses": {"200": {"description": "OK"}}}},
    },
}


class NormalizeSpecReferenceIds(unittest.TestCase):
    """The reference spec pins operationIds (BAR-9634 must-fix)."""

    def test_lb_keys_arrive_base_relative_ids_pinned(self):
        normalized, log = run(LB_INPUT_FLIPPED, reference=REFERENCE_SPEC)
        lb = normalized["paths"]["/clusters/{id}/load-balancer"]
        self.assertEqual(lb["get"]["operationId"], "GetApiV1ClustersIdLoadBalancer")
        self.assertEqual(lb["post"]["operationId"], "PostApiV1ClustersIdLoadBalancer")
        self.assertEqual(lb["delete"]["operationId"], "DeleteApiV1ClustersIdLoadBalancer")
        verify = normalized["paths"]["/clusters/{id}/load-balancer/verify"]
        self.assertEqual(
            verify["post"]["operationId"], "PostApiV1ClustersIdLoadBalancerVerify"
        )
        # Keys stay base-relative (the canonical form): the pin moves ids only.
        self.assertNotIn("/api/v1/clusters/{id}/load-balancer", normalized["paths"])
        self.assertIn("pinned by the reference spec", log)

    def test_route_outside_reference_still_derived(self):
        normalized, _log = run(LB_INPUT_FLIPPED, reference=REFERENCE_SPEC)
        self.assertEqual(
            normalized["paths"]["/vms"]["get"]["operationId"], "GetVms"
        )

    def test_no_reference_argument_renames_lb_method(self):
        # The must-fix as the reviewer caught it: without the reference the
        # derived id renames the method main published. (Derived spec ids
        # carry the swag-era hyphen; the generator strips it in the Go name.)
        normalized, _log = run(LB_INPUT_FLIPPED)
        self.assertEqual(
            normalized["paths"]["/clusters/{id}/load-balancer"]["get"]["operationId"],
            "GetClustersIdLoad-balancer",
        )

    def test_reference_wins_over_a_different_input_id(self):
        spec = json.loads(json.dumps(LB_INPUT_FLIPPED))
        spec["paths"]["/clusters/{id}/load-balancer"]["get"]["operationId"] = (
            "GetClustersIdLoadBalancer"
        )
        normalized, log = run(spec, reference=REFERENCE_SPEC)
        self.assertEqual(
            normalized["paths"]["/clusters/{id}/load-balancer"]["get"]["operationId"],
            "GetApiV1ClustersIdLoadBalancer",
        )
        self.assertIn(
            "(operationId -> GetApiV1ClustersIdLoadBalancer, pinned by the "
            "reference spec)",
            log,
        )

    def test_matching_input_id_logs_nothing(self):
        # Nothing to fix when the input already carries the reference's id:
        # the GET op is silent while the other LB ops still get pinned.
        spec = json.loads(json.dumps(LB_INPUT_FLIPPED))
        spec["paths"]["/clusters/{id}/load-balancer"]["get"]["operationId"] = (
            "GetApiV1ClustersIdLoadBalancer"
        )
        normalized, log = run(spec, reference=REFERENCE_SPEC)
        self.assertEqual(
            normalized["paths"]["/clusters/{id}/load-balancer"]["get"]["operationId"],
            "GetApiV1ClustersIdLoadBalancer",
        )
        self.assertNotIn("GET /clusters/{id}/load-balancer (operationId", log)
        self.assertIn(
            "POST /clusters/{id}/load-balancer (operationId -> "
            "PostApiV1ClustersIdLoadBalancer, pinned by the reference spec)",
            log,
        )

    def test_reference_base_relative_keys_found_via_fold(self):
        # The reference keys /admin/agents base-relative; folding its keys
        # must find it for an input with the same base-relative key.
        normalized, _log = run(
            {
                "swagger": "2.0",
                "basePath": "/api/v1",
                "paths": {
                    "/admin/agents": {"get": {"responses": {"200": {"description": "OK"}}}}
                },
            },
            reference=REFERENCE_SPEC,
        )
        self.assertEqual(
            normalized["paths"]["/admin/agents"]["get"]["operationId"],
            "GetApiV1AdminAgents",
        )

    def test_unreadable_reference_refuses_without_rewriting(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = os.path.join(tmp, "swagger.json")
            with open(path, "w") as f:
                json.dump(LB_INPUT_FLIPPED, f)
            log, code = _run_argv(["normalize-spec.py", path, os.path.join(tmp, "nope.json")])
            self.assertEqual(code, 2)
            self.assertIn("cannot read or parse the reference", log)
            with open(path) as f:
                self.assertEqual(json.load(f), LB_INPUT_FLIPPED)

    def test_usage_without_arguments_exits_2(self):
        log, code = _run_argv(["normalize-spec.py"])
        self.assertEqual(code, 2)
        self.assertIn("Usage:", log)


OCTET_OP = {
    "swagger": "2.0",
    "basePath": "/api/v1",
    "paths": {
        "/things/{id}/raw": {
            "post": {
                "operationId": "PostThingsIdRaw",
                "consumes": ["application/octet-stream"],
                "summary": "Stream raw bytes",
                "responses": {"200": {"description": "OK"}},
            }
        },
    },
}


class NormalizeSpecOctetStreamBackfill(unittest.TestCase):
    """Defect 6: an operation that consumes a byte stream but declares no
    body parameter gets a required binary body (BAR-11151); everything
    else is untouched."""

    def body_params(self, op):
        return [p for p in op.get("parameters", []) if p.get("in") == "body"]

    def test_octet_stream_without_body_gets_required_binary_body(self):
        normalized, log = run(json.loads(json.dumps(OCTET_OP)))
        op = normalized["paths"]["/things/{id}/raw"]["post"]
        bodies = self.body_params(op)
        self.assertEqual(len(bodies), 1, f"want exactly one body param, got {bodies}")
        self.assertTrue(bodies[0]["required"])
        self.assertEqual(bodies[0]["schema"], {"type": "string", "format": "binary"})
        self.assertIn("POST /things/{id}/raw (+body param, binary)", log)

    def test_octet_stream_with_a_body_untouched(self):
        spec = json.loads(json.dumps(OCTET_OP))
        spec["paths"]["/things/{id}/raw"]["post"]["parameters"] = [
            {
                "name": "payload",
                "in": "body",
                "required": True,
                "schema": {"type": "string", "format": "binary"},
            }
        ]
        normalized, log = run(spec)
        op = normalized["paths"]["/things/{id}/raw"]["post"]
        bodies = self.body_params(op)
        self.assertEqual(len(bodies), 1)
        self.assertEqual(bodies[0]["name"], "payload", "the declared body must keep its name")
        self.assertNotIn("(+body param, binary)", log)

    def test_no_octet_stream_untouched(self):
        spec = json.loads(json.dumps(OCTET_OP))
        spec["paths"]["/things/{id}/raw"]["post"]["consumes"] = ["application/json"]
        normalized, log = run(spec)
        op = normalized["paths"]["/things/{id}/raw"]["post"]
        self.assertEqual(self.body_params(op), [], "a JSON op with no body must not gain one")
        self.assertNotIn("(+body param, binary)", log)

    def test_the_four_known_routes_are_backfilled_in_the_committed_spec(self):
        # The four swag defects this rule papers over, pinned on the spec
        # the published client was built from, so losing any backfill
        # (or gaining a fifth silent route) fails here first.
        with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "spec", "swagger.json")) as f:
            spec = json.load(f)
        for route, method in [
            ("/services/databases/{id}/import-dump/upload", "put"),
            ("/agent/support/bundles", "post"),
            ("/git/edge/{org_id}/{project_id}/{repo_ref}/git-receive-pack", "post"),
            ("/runner-runtime/runner-blob", "patch"),
        ]:
            op = spec["paths"][route][method]
            self.assertIn("application/octet-stream", op.get("consumes", []), route)
            bodies = [p for p in op.get("parameters", []) if p.get("in") == "body"]
            self.assertEqual(
                len(bodies),
                1,
                f"{method.upper()} {route}: want the backfilled required binary body",
            )
            self.assertTrue(bodies[0]["required"], route)
            self.assertEqual(bodies[0]["schema"], {"type": "string", "format": "binary"}, route)


if __name__ == "__main__":
    unittest.main()
