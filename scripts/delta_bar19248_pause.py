#!/usr/bin/env python3
"""BAR-19248: author the backups pause/resume spec delta (client-go leg).

The backend branch (bar-18365) has not landed its swagger yet, so this
authors the two doors into spec/swagger.json straight from Imran's ruled
contract (BAR-19235, 30 Dec 20:06): POST .../backups/pause and .../resume,
maintainer tier, typed answer carrying backups_paused {by, by_name, at} |
null, 409 backups_not_enabled, both idempotent 200.

Additive only: check-regen.py refuses removals, and the hourly generate job
overwrites this delta with the backend's own swagger once bar-18365 lands on
dev-release. Delete this script after the real spec lands (keep it until
then; it documents what was authored vs. what the backend published).
"""
import json
import sys

PATH = "spec/swagger.json"

HEADERS = [
    {
        "type": "integer",
        "description": "Organization selector (PAT callers; session callers resolve the org from the session)",
        "name": "X-Org-ID",
        "in": "header",
    },
    {
        "type": "string",
        "description": "Project selector: the database's project (a PAT caller without it: scoped lookup answers 404)",
        "name": "X-Project-Id",
        "in": "header",
    },
    {"type": "integer", "description": "Database ID", "name": "id", "in": "path", "required": True},
]

RESPONSES = {
    "200": {
        "description": "OK",
        "schema": {"$ref": "#/definitions/handlers.databaseBackupsPauseResponse"},
    },
    "400": {"description": "Bad Request", "schema": {"type": "object", "additionalProperties": True}},
    "401": {"description": "Unauthorized", "schema": {"type": "object", "additionalProperties": True}},
    "403": {
        "description": "the caller is below maintainer on the database's project",
        "schema": {"type": "object", "additionalProperties": True},
    },
    "404": {
        "description": "no such database in the caller's org and accessible projects (a wrong-org caller gets the identical body)",
        "schema": {"type": "object", "additionalProperties": True},
    },
    "409": {
        "description": "the database has backups off (backups_not_enabled: nothing to pause/resume), or was deployed by the legacy path",
        "schema": {"type": "object", "additionalProperties": True},
    },
    "500": {"description": "Internal Server Error", "schema": {"type": "object", "additionalProperties": True}},
}

PAUSE = {
    "security": [{"CookieAuth": []}, {"BearerAuth": []}],
    "description": (
        "Pauses this database's scheduled backups and stores who paused and\n"
        "when: the schedule skips while paused (the engine's backup gate skips\n"
        "the firing with the reason \"backups are paused by <name> since <ts>;\n"
        "resume to re-arm the schedule\" and the operator schedule is\n"
        "suspended), while \"Back up now\" and the upgrade safety copy keep\n"
        "working — backup_enabled never changes. Idempotent: pausing an\n"
        "already-paused database answers 200 and keeps the FIRST pauser.\n"
        "Refuses 409 backups_not_enabled when the database has backups off\n"
        "(nothing to pause). Maintainer+."
    ),
    "produces": ["application/json"],
    "tags": ["databases"],
    "summary": "Pause a database's scheduled backups",
    "parameters": HEADERS,
    "responses": RESPONSES,
    "operationId": "PostServicesDatabasesIdBackupsPause",
}

RESUME = {
    "security": [{"CookieAuth": []}, {"BearerAuth": []}],
    "description": (
        "Re-arms this database's scheduled backups: the stored pause verdict\n"
        "is cleared and the next due tick fires on its schedule — no catch-up\n"
        "or backfill run. Idempotent: resuming a database whose backups are\n"
        "not paused answers 200 with backups_paused null. Maintainer+."
    ),
    "produces": ["application/json"],
    "tags": ["databases"],
    "summary": "Resume a database's scheduled backups",
    "parameters": HEADERS,
    "responses": RESPONSES,
    "operationId": "PostServicesDatabasesIdBackupsResume",
}

VERDICT = {
    "type": "object",
    "properties": {
        "by": {
            "type": "integer",
            "description": (
                "By is the id of the user who paused backups. A repeat pause\n"
                "keeps the FIRST pauser."
            ),
        },
        "by_name": {
            "type": "string",
            "description": (
                "ByName is that user's display name, resolved at read time;\n"
                "empty when the user is gone."
            ),
        },
        "at": {
            "type": "string",
            "format": "date-time",
            "description": "At is when the pause was set.",
        },
    },
}

PAUSE_RESPONSE = {
    "type": "object",
    "properties": {
        "backups_paused": {
            "description": (
                "BackupsPaused is the stored pause verdict — who paused backups\n"
                "and when. Null when backups are not paused: a fresh database,\n"
                "and every resume answer that cleared the pause."
            ),
            "allOf": [{"$ref": "#/definitions/handlers.backupsPausedVerdict"}],
        }
    },
}


def main() -> int:
    with open(PATH) as f:
        spec = json.load(f)

    paths = spec["paths"]
    for route, op in [
        ("/services/databases/{id}/backups/pause", PAUSE),
        ("/services/databases/{id}/backups/resume", RESUME),
    ]:
        if route in paths:
            print(f"already present: {route}", file=sys.stderr)
            return 1
    anchor = "/services/databases/{id}/backups"
    if anchor not in paths:
        print(f"anchor route missing: {anchor}", file=sys.stderr)
        return 1
    rebuilt = {}
    for key, value in paths.items():
        rebuilt[key] = value
        if key == anchor:
            rebuilt["/services/databases/{id}/backups/pause"] = {"post": PAUSE}
            rebuilt["/services/databases/{id}/backups/resume"] = {"post": RESUME}
    spec["paths"] = rebuilt

    defs = spec["definitions"]
    if "handlers.backupsPausedVerdict" in defs or "handlers.databaseBackupsPauseResponse" in defs:
        print("definitions already present", file=sys.stderr)
        return 1
    defs["handlers.backupsPausedVerdict"] = VERDICT
    defs["handlers.databaseBackupsPauseResponse"] = PAUSE_RESPONSE
    spec["definitions"] = dict(sorted(defs.items()))

    with open(PATH, "w") as f:
        json.dump(spec, f, indent=2)
        f.write("\n")
    print("delta applied: 2 paths, 2 definitions")
    return 0


if __name__ == "__main__":
    sys.exit(main())
