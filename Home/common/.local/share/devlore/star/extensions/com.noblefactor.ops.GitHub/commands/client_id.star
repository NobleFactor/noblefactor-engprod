# SPDX-License-Identifier: Apache-2.0
# Copyright Noble Factor. All rights reserved.

"""Compare and reconcile the organization's shared Actions variable with its installed issue-tracking App."""

load("commands/model.star", "escape", "quote", "rest", "sh")
load("commands/participation.star", "get_response")
load("commands/tokens.star", "CLEAN", "problem", "reader")

_VARIABLE = "ISSUE_TRACKING_CLIENT_ID"
_APP_ID = "NOBLEFACTOR_AUTOMATION_APP_ID"

def _resolve(flag):
    """The first configured client ID in flag, environment, then star configuration order."""
    value = (flag or "").strip()
    if value:
        return value
    value = sh("printf %s \"${STAR_GITHUB_CLIENT_ID:-}\"").strip()
    if value:
        return value
    section = getattr(config.get, "github", None)
    return (getattr(section, "client_id", "") or "").strip()

def _numeric_match(source, candidates):
    """Return a public installation ID only after its exact value matches the secret's source."""

    # The locator can name any secret. Keep its bytes out of Starlark, command arguments, errors and logs.
    ids = [str(int(item["app_id"])) for item in candidates if type(item.get("app_id")) in ["int", "float"]]
    script = ("id=$(" + reader(source) + " | " + CLEAN + "); for candidate in " + " ".join(ids) +
              "; do if [ \"$id\" = \"$candidate\" ]; then printf %s \"$candidate\"; break; fi; done")
    return sh(script)

def _installation(account, source):
    """Find one installation of the expected App targeting this organization."""
    path = "orgs/" + escape(account) + "/installations"

    # Keep all pages or none: a later page could hold a second match or the requested App.
    command = "gh api --paginate " + quote(path) + " --jq '.installations[] | @json'"
    output = sh("if rows=$(" + command + " 2>&1); then printf %s \"$rows\"; " +
                "else printf 'lookup failed: '; printf '%s\\n' \"$rows\" | tail -n 1; fi").strip()
    if output.startswith("lookup failed:"):
        return None, "GitHub could not list the App installations on " + account + " (" + output + ")"
    installations = [json.decode(data = line) for line in output.split("\n") if line]
    candidates = [
        item
        for item in installations
        if type(item) == "dict" and item.get("target_type") == "Organization" and (item.get("account") or {}).get("login", "").lower() == account.lower()
    ]
    if source and source != "held":
        trouble = problem(source)
        if trouble:
            return None, "cannot identify the App from " + _APP_ID + ": " + trouble
        selected = _numeric_match(source, candidates)
        matches = [item for item in candidates if type(item.get("app_id")) in ["int", "float"] and str(int(item["app_id"])) == selected]
    else:
        slug = account.lower() + "-automation"
        matches = [item for item in candidates if item.get("app_slug") == slug]
    if len(matches) != 1:
        return None, "expected one matching automation App installation on " + account + ", found " + str(len(matches))
    return matches[0], None

def _app_client_id(account, source):
    """Return the matched App's own client ID, or the reason GitHub could not establish its identity."""
    installation, reason = _installation(account, source)
    if reason:
        return None, reason
    slug = installation.get("app_slug")
    if not slug or not installation.get("app_id"):
        return None, "GitHub omitted the installed App's slug or numeric ID on " + account
    path = "apps/" + escape(slug)
    status, body = get_response(path, "application/vnd.github+json")
    if status != 200:
        return None, "cannot read " + path + ": " + (("HTTP " + str(status)) if status else body)
    if not body.lstrip().startswith("{"):
        return None, "GitHub returned no App metadata for " + slug
    app = json.decode(data = body)
    if type(app) != "dict" or app.get("id") != installation["app_id"] or app.get("slug") != slug:
        return None, "GitHub's App metadata does not identify the installation on " + account
    if (app.get("owner") or {}).get("login", "").lower() != account.lower():
        return None, "GitHub does not identify " + account + " as the owner of " + slug
    client_id = app.get("client_id")
    if type(client_id) != "string" or not client_id.strip():
        return None, "GitHub omitted the client ID of " + slug
    if installation.get("client_id") != None and installation["client_id"] != client_id:
        return None, "the installation and App metadata disagree on the client ID of " + slug
    return client_id, None

def _variable_path(account):
    """The Actions variable on the organization."""
    return "orgs/" + escape(account) + "/actions/variables/" + _VARIABLE

def _read_variable(account):
    """Read both the value and repository visibility, distinguishing absence from an unavailable read."""
    path = _variable_path(account)
    status, body = get_response(path, "application/vnd.github+json")
    if status == 404:
        return None, None
    if status != 200:
        return None, "cannot read " + path + ": " + (("HTTP " + str(status)) if status else body)
    if not body.lstrip().startswith("{"):
        return None, "GitHub returned no Actions variable metadata for " + path
    setting = json.decode(data = body)
    if type(setting) != "dict" or "value" not in setting or "visibility" not in setting:
        return None, "GitHub omitted the value or visibility of " + path
    return {"value": setting["value"], "visibility": setting["visibility"]}, None

def client_id_difference(account, kind, flag, sources):
    """Return one client identity or variable difference for an organization, or None when verified and in sync."""
    if kind != "organization":
        return None
    value = _resolve(flag)
    record = {"kind": "client-id", "path": account + "/" + _VARIABLE, "model": value or None, "github": None, "by_hand": True}
    if not value:
        return dict(record, change = "missing", reason = "missing client ID for " + account + ": set --client-id, STAR_GITHUB_CLIENT_ID or github.client_id")
    observed, reason = _app_client_id(account, sources.get(_APP_ID))
    if reason:
        return dict(record, change = "unverified", reason = reason)
    if value != observed:
        return dict(record, github = observed, change = "different", reason = "the configured client ID does not match the installed automation App owned by " + account)
    desired = {"value": value, "visibility": "all"}
    record.update({"kind": "organization-variable", "model": desired, "by_hand": False})
    current, reason = _read_variable(account)
    if reason:
        return dict(record, change = "unverified", reason = reason)
    if current == desired:
        return None
    return dict(record, github = current, change = "missing" if current == None else "different")

def apply_client_id(account, record):
    """Set the variable and verify GitHub made the expected value available to every repository."""
    path = _variable_path(account)
    body = dict(record["model"], name = _VARIABLE)
    if record["change"] == "missing":
        rest("POST", path.rsplit("/", 1)[0], body)
    else:
        rest("PATCH", path, body)
    current, reason = _read_variable(account)
    if reason or current != record["model"]:
        fail(reason or ("GitHub did not retain the expected value and all-repository visibility for " + record["path"]))
