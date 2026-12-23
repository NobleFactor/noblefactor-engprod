# SPDX-License-Identifier: Apache-2.0
# Copyright Noble Factor. All rights reserved.

"""An account's data model, read from GitHub: the only definitive model there is (ruled 2026-11-09, #426).

docs/architecture/issue-data-model/6-the-asset-and-its-sync.md. read_model enumerates what GitHub holds for an account,
piece by piece, when a command needs it: an organization's issue types, issue fields, teams with the repositories each
maintains, the labels of those repositories and its project templates; a user account's type labels, the labels of the
repositories it owns that carry the topic issue-model, and its copies of the templates. Each template comes with its
fields, options and views, and with the short description its copies share, copy_short_description, each copy's owner
named {owner} (noblefactor-engprod#555); the projects made from the templates are not part of the model otherwise. The
record holds everything star github model apply writes (noblefactor-engprod#437). star github model get returns it; scheme.star derives from it
what the report and the sweep place issues by. Nothing here keeps a copy. The pieces are read one at a time; reading them
in parallel, through a graph, is noblefactor-engprod#471. This module loads nothing, and nothing it reads is a file but
the extension's reference models.
"""

# model.star

EXTENSION = "com.noblefactor.ops.GitHub"
MODEL_VERSION = 1

# A user account's repository takes part in the model when it carries this topic (section 6, § Reference models).
TOPIC = "issue-model"

# A collection type's description begins with this, and a collection has no level (section 6, `types`).
COLLECTION = "Collection:"

# The project field types the model records; GitHub's own (title, assignees, labels, linked pull requests, milestone,
# repository, reviewers, parent issue, sub-issue progress, tracks) are every project's and say nothing of the model.
FIELD_TYPES = {"SINGLE_SELECT": "single-select", "TEXT": "text", "NUMBER": "number", "DATE": "date", "ITERATION": "iteration"}

# A team's privacy as GitHub's REST calls name it, which apply writes a team through; GraphQL's VISIBLE is REST's
# closed.
TEAM_PRIVACY = {"VISIBLE": "closed", "SECRET": "secret"}

# The issue field types the model records.
ISSUE_FIELD_TYPES = {"SINGLE_SELECT": "single-select", "TEXT": "text", "NUMBER": "number", "DATE": "date"}

# What a template's copy_short_description says where each copy names its owner, a team or the user account (#555).
OWNER = "{owner}"

# The characters of a team's slug or an account's login. A copy's text names its owner only as a whole name, with none
# of them on either side: engprod in "engprod's", but a team named it not in "waiting".
_NAME = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

# ── the shell ───────────────────────────────────────────────────────────────

# star's --dry-run skips every shell.exec, reads with writes, until NobleFactor/devlore-cli#1170 lands, and a skipped
# read answers empty, not None: so a command that reads the model refuses --dry-run before it reads (refuse_dry_run).
_DRY_RUN = "star's --dry-run skips every read until NobleFactor/devlore-cli#1170 lands, so the model cannot be read from GitHub under it"

def refuse_dry_run(dry_run):
    """Fails, naming devlore-cli#1170, when star's --dry-run is on: no read of the model can run under it yet."""

    # TODO(NobleFactor/devlore-cli#1170): remove once a dry run runs the reads; the model is then read, and nothing
    # written.
    if dry_run:
        fail(_DRY_RUN)

def sh(command):
    """A shell command's standard output.

    shell.exec raises on a non-zero exit (devlore-cli#824); this fails naming devlore-cli#1170 when star's --dry-run
    skipped the command.
    """
    r = shell.exec(command = command)
    if r == None:
        fail(_DRY_RUN)
    return r.stdout

def quote(s):
    """s as one single-quoted shell word."""
    return "'" + s.replace("'", "'\\''") + "'"

def extension_dir():
    """The deployed extension's directory: ${XDG_DATA_HOME:-$HOME/.local/share}/devlore/star/extensions/<extension>."""
    return sh('printf %s "${XDG_DATA_HOME:-$HOME/.local/share}/devlore/star/extensions/' + EXTENSION + '"')

def read_text(path):
    """A file's text."""
    return sh("cat " + quote(path))

# ── reading GitHub ──────────────────────────────────────────────────────────

def conditional_get(path, etag, what = ""):
    """GET a REST path, sending etag as If-None-Match when there is one: {"status", "etag", "body"}; body is None on 304.

    A list GitHub holds more of than the one page read, as its Link header names a next, fails, naming what, or the path,
    star could not read whole (#484).
    """
    header = ("-H " + quote("If-None-Match: " + etag) + " ") if etag else ""

    # gh exits 1 on a 304, and prints its headers on standard output with -i either way.
    out = sh("gh api -i " + header + quote(path) + " 2>/dev/null; true").replace("\r", "")
    cut = out.find("\n\n")
    head = out[:cut] if cut >= 0 else out
    body = out[cut + 2:] if cut >= 0 else ""
    lines = head.split("\n")
    parts = lines[0].split(" ")
    if len(parts) < 2 or not parts[1].isdigit():
        fail("gh api " + path + ": no HTTP status in its answer: " + lines[0])
    status = int(parts[1])
    new_etag = etag
    more = False
    for line in lines[1:]:
        lowered = line.lower()
        if lowered.startswith("etag:"):
            new_etag = line[len("etag:"):].strip()
        elif lowered.startswith("link:") and "rel=\"next\"" in lowered:
            more = True
    if status == 304:
        return {"status": 304, "etag": etag, "body": None}
    if status != 200:
        fail("gh api " + path + ": HTTP " + str(status) + ": " + body.strip())
    if more:
        fail(_more(what or "at " + path))
    return {"status": 200, "etag": new_etag, "body": json.decode(data = body)}

def graphql(query):
    """A GraphQL query's data, failing on GitHub's errors."""
    out = json.decode(data = sh("gh api graphql -f query=" + quote(query)))
    if out.get("errors"):
        fail("GitHub refused a query: " + json.encode(out["errors"]))
    return out.get("data") or {}

# Whether GitHub holds another page of a connection: star reads each one page deep, and stops at a second (#484).
_PAGE_INFO = " pageInfo { hasNextPage }"

def _more(what):
    """The failure a second page makes, naming what star could not read whole."""
    return "GitHub holds more " + what + " than star reads in one page; star reads an account whole or not at all (#484)"

def page(connection, what, key = "nodes"):
    """A connection's nodes, or its edges; fails, naming what, when GitHub holds more than the one page star reads.

    A model read short is no model of the account: diff would report what it never read as missing, and apply would make
    it again (#484).
    """
    connection = connection or {}
    if (connection.get("pageInfo") or {}).get("hasNextPage"):
        fail(_more(what))
    return connection.get(key) or []

def rest(method, path, body = None):
    """A REST write; its body goes to gh as JSON through a pipe within the one command. Returns the answer, decoded."""
    command = "gh api -X " + method + " " + quote(path)
    if body != None:
        command = "printf %s " + quote(json.encode(body)) + " | " + command + " --input -"
    out = sh(command).strip()
    return json.decode(data = out) if out.startswith("{") else None

def option_literal(o):
    """A project option as GraphQL's input takes it, with its ID when it has one."""
    parts = []
    if o.get("id"):
        parts.append("id: " + json.encode(o["id"]))
    parts.append("name: " + json.encode(o["name"]))
    parts.append("color: " + (o.get("color") or "GRAY"))
    parts.append("description: " + json.encode(o.get("description") or ""))
    return "{" + ", ".join(parts) + "}"

def write_options(field_id, options, operation):
    """A project's single-select field's options written whole, each kept option with its ID, so no row loses its value.

    GitHub's updateProjectV2Field replaces the field's options with those it is sent: an option sent without its ID is
    made anew, and one not sent is deleted, blanking every row that held it. star github model apply writes a field's
    options this way, and star github schedule open and scenario open add one (#509). operation is the mutation's name,
    each caller's own, as every query the extension makes is named for the module that makes it.
    """
    graphql("mutation " + operation + " { r: updateProjectV2Field(input: {fieldId: " + json.encode(field_id) + ", singleSelectOptions: [" +
            ", ".join([option_literal(o) for o in options]) + "]}) { projectV2Field { ... on ProjectV2FieldCommon { id } } } }")

_UNRESERVED = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~"
_HEX = "0123456789ABCDEF"

def escape(s):
    """A name as one segment of a REST path, percent-encoded."""
    out = ""
    for c in s.elems():
        if c in _UNRESERVED:
            out += c
        else:
            for b in c.elem_ords():
                out += "%" + _HEX[b // 16] + _HEX[b % 16]
    return out

def _owner(login, what):
    """One thing GitHub answers about an account: its __typename or its node ID."""
    return sh("gh api graphql -f query=" + quote("query starOwner { repositoryOwner(login: \"" + login + "\") { __typename login id } }") +
              " --jq .data.repositoryOwner." + what).strip()

def owner_id(login):
    """An account's node ID, which a project is made for."""
    return _owner(login, "id")

def owner_kind(login):
    """Whether an account is an organization or a user, as GitHub answers for it: "organization" or "user"."""
    t = _owner(login, "__typename")
    if t == "Organization":
        return "organization"
    if t == "User":
        return "user"
    fail(login + " is neither an organization nor a user on GitHub: " + t)

# A view's layout as GitHub names it, and as the model records it.
VIEW_LAYOUTS = {"TABLE_LAYOUT": "table", "BOARD_LAYOUT": "board", "ROADMAP_LAYOUT": "roadmap"}

# The names of the fields in a connection of a view's fields.
_FIELD_NAMES = "nodes { ... on ProjectV2FieldCommon { name } }" + _PAGE_INFO

# The teams a project is linked to, read in an organization alone: a user account has none, and GitHub refuses a query that
# names a team's slug, whatever it would find, to a token without read:org, which a user account's never needs (#741).
_PROJECT_TEAMS = "teams(first: 20) { nodes { slug }" + _PAGE_INFO + " } "

# What is read of a project besides: its own attributes and links, its fields with their options, and its views; of each
# connection, whether GitHub holds another page (#484).
_PROJECT_SELECTION = (
    "id number title template closed shortDescription readme public " +
    "repositories(first: 50) { nodes { nameWithOwner }" + _PAGE_INFO + " } fields(first: 50) { nodes { " +
    "... on ProjectV2FieldCommon { id name dataType isIssueField } ... on " +
    "ProjectV2SingleSelectField { options { id name color description } } ... on " +
    "ProjectV2IterationField { configuration { duration startDay } } }" + _PAGE_INFO + " } views(first: 25) { " +
    "nodes { id name number layout filter fields(first: 50) { " +
    _FIELD_NAMES +
    "} groupByFields(first: 10) { " +
    _FIELD_NAMES +
    "} verticalGroupByFields(first: 10) { " +
    _FIELD_NAMES +
    "} sortByFields(first: 10) { nodes { direction field { ... on ProjectV2FieldCommon { name } " +
    "} }" + _PAGE_INFO + " } }" + _PAGE_INFO + " }"
)

def _template_names():
    """The templates every account holds, reference/templates.yaml's: a user account keeps copies of them, by name."""
    ref = yaml.decode(data = read_text(extension_dir() + "/reference/templates.yaml")) or {}
    return [p["name"] for p in (ref.get("templates") or []) if type(p) == "dict" and p.get("name")]

def _names(connection, what):
    """The names of the fields in a connection, in its order; what names the connection, for a failure to name."""
    return [n["name"] for n in page(connection, what) if type(n) == "dict" and n.get("name")]

def _view(node, project):
    """One view as the model records it: its name, number, layout and filter, and the fields it shows, groups and sorts by.

    project names the view's project and account, for a failure to name (#484).
    """
    layout = node.get("layout") or ""
    where = " of the view " + node["name"] + " of " + project
    return {
        "name": node["name"],
        "number": int(node["number"]),
        "layout": VIEW_LAYOUTS.get(layout, layout.lower()),
        "filter": node.get("filter") or "",
        "fields": _names(node.get("fields"), "fields shown" + where),
        "group_by": _names(node.get("groupByFields"), "grouping fields" + where),
        "vertical_group_by": _names(node.get("verticalGroupByFields"), "vertical grouping fields" + where),
        "sort_by": [
            {"field": (s.get("field") or {}).get("name"), "direction": (s.get("direction") or "").lower()}
            for s in page(node.get("sortByFields"), "sort fields" + where)
        ],
    }

def _project_selection(kind):
    """What is read of a project of an account of the kind given, "organization" or "user"."""
    return (_PROJECT_TEAMS if kind == "organization" else "") + _PROJECT_SELECTION

def read_all_projects(login, kind):
    """Every open project of the account with its fields, options and views.

    The templates are the model's; diff and apply read the projects made from them too, to hold each to its template.
    When GitHub doesn't give them, the command stops with what GitHub said: check_access has held the sign-in to the
    scopes star knows this takes, so a guess at one here would send the reader after the wrong thing (#741).
    """
    query = ("query starProjects { " + kind + "(login: \"" + login + "\") { projectsV2(first: 50) { nodes { " +
             _project_selection(kind) + " }" + _PAGE_INFO + " } } }")
    out = sh("gh api graphql -f query=" + quote(query) + " 2>/dev/null; true").strip()
    answer = json.decode(data = out) if out.startswith("{") else {}
    account = (answer.get("data") or {}).get(kind)
    if answer.get("errors") or not account:
        said = [e.get("message") for e in answer.get("errors") or [] if e.get("message")] or [answer.get("message")]
        fail(login + "'s projects can't be read. GitHub said: " + (" ".join([s for s in said if s]) or "nothing"))
    projects = []
    for node in page(account["projectsV2"], "projects of " + login):
        if node.get("closed"):
            continue
        projects.append(_project(node, login))
    return sorted(projects, key = lambda p: p["number"])

def _project(node, login = ""):
    """One project as the model records it, with the IDs of all its fields and views.

    The IDs are apply's alone, under names that begin with an underscore, and never reach a record. login, when it is
    known, names the project's account in a failure to read it whole (#484).
    """
    project = "the project " + node["title"] + (" of " + login if login else "")
    fields = []
    for f in page(node["fields"], "fields of " + project):
        field_type = FIELD_TYPES.get(f.get("dataType", ""))
        if field_type == None:
            continue
        field = {"name": f["name"], "id": f["id"], "type": field_type}
        if f.get("isIssueField"):
            field["issue_field"] = True
        if field_type == "single-select":
            field["options"] = [
                {"name": o["name"], "id": o["id"], "color": o.get("color") or "", "description": o.get("description") or ""}
                for o in f.get("options") or []
            ]
        if field_type == "iteration" and f.get("configuration"):
            field["configuration"] = {"duration": f["configuration"].get("duration"), "start_day": f["configuration"].get("startDay")}
        fields.append(field)
    views = sorted([_view(v, project) for v in page(node.get("views"), "views of " + project)], key = lambda v: v["number"])
    return {
        "_field_ids": {f["name"]: f["id"] for f in page(node["fields"], "fields of " + project) if type(f) == "dict" and f.get("name") and f.get("id")},
        "_view_ids": {v["name"]: v.get("id") for v in page(node.get("views"), "views of " + project) if type(v) == "dict" and v.get("name")},
        "name": node["title"],
        "id": node["id"],
        "number": int(node["number"]),
        "template": bool(node["template"]),
        "short_description": node.get("shortDescription") or "",
        "readme": node.get("readme") or "",
        "public": bool(node.get("public")),
        "teams": sorted([n["slug"] for n in page(node.get("teams"), "teams linked to " + project)]),
        "repositories": sorted([n["nameWithOwner"] for n in page(node.get("repositories"), "repositories linked to " + project)]),
        "fields": fields,
        "views": views,
    }

def read_project(project_id, kind):
    """One project by its node ID, as read_all_projects reads each: the one apply has just made or copied.

    kind is its account's, "organization" or "user".
    """
    query = ("query starProject { node(id: \"" + project_id + "\") { ... on ProjectV2 { " + _project_selection(kind) + " } } }")
    node = graphql(query).get("node")
    if type(node) != "dict":
        fail("GitHub has no project " + project_id)
    return _project(node)

def public(project):
    """A project without the IDs apply writes through, as a record holds it."""
    return {k: project[k] for k in project if not k.startswith("_")}

def templates_of(projects, kind):
    """The templates among an account's projects: an organization's marked ones, or a user account's copies, by name.

    A user account cannot mark one, so its templates are its copies of those the user reference names. The projects made
    from them are not part of the model.
    """
    if kind == "organization":
        return [p for p in projects if p["template"]]
    copies = _template_names()
    return [p for p in projects if p["name"] in copies]

def project_owners(model, kind):
    """The owners of the account's projects of a kind: each team that maintains a repository, or the user account.

    A team owns projects of each kind when it maintains a repository: a repository takes part when a team maintains it,
    and its issues reach that team's projects (ruled 2026-11-03). A team that maintains none, an organization's owners,
    owns none. Each owner's project of a kind is "<template>: <owner>".
    """
    if kind != "organization":
        return [model["account"]]
    return [t["slug"] for t in model.get("teams") or [] if t.get("repositories")]

def with_owner(text, owner):
    """A template's copy_short_description for one copy, {owner} its owner's name; any value but a text, as it is."""
    return text.replace(OWNER, owner) if type(text) == "string" else text

def as_owner(text, owner):
    """A copy's short description as its template's copy_short_description says it: its owner's name, whole, {owner}."""
    if not owner:
        return text
    out = ""
    start = 0
    for _ in range(len(text)):
        at = text.find(owner, start)
        if at < 0:
            break
        end = at + len(owner)
        whole = (at == 0 or text[at - 1] not in _NAME) and (end == len(text) or text[end] not in _NAME)
        out += text[start:at] + (OWNER if whole else owner)
        start = end
    return out + text[start:]

def copy_short_description(copies):
    """The short description most of a template's copies share, each one's owner named {owner} (#555).

    Args:
      copies: (owner, project) for each copy of the template.

    Returns:
      The text the most copies share, a tie going to the oldest copy, the one GitHub numbered first; "" when there is no
      copy, as get records any text GitHub holds none of.
    """
    counts = {}
    oldest = {}
    for owner, project in copies:
        text = as_owner(project.get("short_description") or "", owner)
        counts[text] = counts.get(text, 0) + 1
        oldest[text] = min(oldest.get(text, project["number"]), project["number"])
    if not counts:
        return ""
    return sorted(counts.keys(), key = lambda t: (-counts[t], oldest[t]))[0]

def _template(template, projects, owners):
    """A template as the model records it: its own attributes, and the short description its copies share."""
    by_name = {p["name"]: p for p in projects if not p["template"]}
    copies = [(o, by_name[template["name"] + ": " + o]) for o in owners if template["name"] + ": " + o in by_name]
    return dict(public(template), copy_short_description = copy_short_description(copies))

def read_organization(org):
    """An organization's issue fields, each with its options, and its teams, each with the repositories it maintains."""
    query = ("query starOrganizationModel { organization(login: \"" + org + "\") { " +
             "issueFields(first: 50) { nodes { __typename ... on IssueFieldCommon { name dataType description visibility fullDatabaseId } " +
             "... on IssueFieldSingleSelect { id options { id databaseId name color description priority } } ... on IssueFieldText { id } " +
             "... on IssueFieldNumber { id } ... on IssueFieldDate { id } }" + _PAGE_INFO + " } " +
             "issueTypes(first: 50) { nodes { name pinnedFields { ... on IssueFieldCommon { name } } }" + _PAGE_INFO + " } " +
             "teams(first: 100) { nodes { name slug id description privacy notificationSetting parentTeam { slug } " +
             "repositories(first: 100) { edges { permission node { nameWithOwner } }" + _PAGE_INFO + " } }" + _PAGE_INFO + " } } }")
    node = graphql(query).get("organization") or {}
    fields = []
    for f in page(node.get("issueFields"), "issue fields of " + org):
        field_type = ISSUE_FIELD_TYPES.get(f.get("dataType", ""))
        if field_type == None:
            continue
        field = {
            "name": f["name"],
            "id": f["id"],
            "database_id": str(f.get("fullDatabaseId") or ""),
            "type": field_type,
            "description": f.get("description") or "",
            "visibility": f.get("visibility") or "",
        }
        if field_type == "single-select":
            field["options"] = [
                {
                    "name": o["name"],
                    "id": o["id"],
                    "database_id": _id(o.get("databaseId")),
                    "color": o.get("color") or "",
                    "description": o.get("description") or "",
                    "priority": _id(o.get("priority")),
                }
                for o in f.get("options") or []
            ]
        fields.append(field)
    teams = []
    for t in page(node.get("teams"), "teams of " + org):
        edges = page(t.get("repositories"), "repositories of the team " + t["slug"] + " of " + org, key = "edges")
        maintained = [e["node"]["nameWithOwner"] for e in edges if e.get("permission") == "MAINTAIN"]
        teams.append({
            "name": t["name"],
            "slug": t["slug"],
            "id": t["id"],
            "description": t.get("description") or "",
            "privacy": TEAM_PRIVACY.get(t.get("privacy") or "", (t.get("privacy") or "").lower()),
            "notification_setting": (t.get("notificationSetting") or "").lower(),
            "parent": (t.get("parentTeam") or {}).get("slug"),
            "roles": {e["node"]["nameWithOwner"]: (e.get("permission") or "").lower() for e in edges},
            "repositories": sorted(maintained),
        })
    pinned = {}
    for it in page(node.get("issueTypes"), "issue types of " + org):
        pinned[it["name"]] = [f["name"] for f in it.get("pinnedFields") or [] if type(f) == "dict" and f.get("name")]
    return fields, sorted(teams, key = lambda t: t["slug"]), pinned

def _reference_types():
    """The reference model's types for a user account, by label: each one's name and whether it is the unplanned one."""
    ref = yaml.decode(data = read_text(extension_dir() + "/reference/user.yaml")) or {}
    out = {}
    for i, t in enumerate(ref.get("types") or []):
        if type(t) == "dict" and t.get("label"):
            out[t["label"]] = {"name": t["name"], "unplanned": bool(t.get("unplanned")), "order": i}
    return out

def _unplanned_names():
    """The organization reference model's unplanned types, by name.

    GitHub's issue types carry no such mark, so the reference says which type is the one found rather than planned, as
    the user reference does by label.
    """
    ref = yaml.decode(data = read_text(extension_dir() + "/reference/organization.yaml")) or {}
    return [t["name"] for t in (ref.get("types") or []) if type(t) == "dict" and t.get("unplanned")]

def read_user(login):
    """A user account's type labels, as types, and the labels of each repository it owns that carries the topic issue-model.

    A type label is one whose description begins "Level N:" or "Collection:", the convention an organization's types
    follow; each is named as the user account's reference model names it, and the first repository's, in name order,
    stands for a label several carry.
    """
    query = ("query starUserModel { user(login: \"" + login + "\") { repositories(first: 100, ownerAffiliations: OWNER) { nodes { " +
             "nameWithOwner repositoryTopics(first: 20) { nodes { topic { name } }" + _PAGE_INFO + " } labels(first: 100) { nodes { " +
             "id name color description }" + _PAGE_INFO + " } }" + _PAGE_INFO + " } } }")
    node = graphql(query).get("user") or {}
    repos = []
    for r in page(node.get("repositories"), "repositories of " + login):
        if TOPIC in [t["topic"]["name"] for t in page(r.get("repositoryTopics"), "topics of " + r["nameWithOwner"])]:
            repos.append(r)
    repos = sorted(repos, key = lambda r: r["nameWithOwner"])
    reference = _reference_types()
    types = []
    seen = {}
    for r in repos:
        for label in page(r.get("labels"), "labels of " + r["nameWithOwner"]):
            description = label.get("description") or ""
            if label["name"] in seen or (level_of(description) == None and not description.startswith(COLLECTION)):
                continue
            seen[label["name"]] = True
            ref = reference.get(label["name"]) or {"name": label["name"], "unplanned": False, "order": 1000}
            types.append({
                "id": label["id"],
                "name": ref["name"],
                "label": label["name"],
                "color": label.get("color") or "",
                "description": description,
                "unplanned": ref["unplanned"],
                "order": ref["order"],
            })
    repositories = {}
    for r in repos:
        labels_of = page(r.get("labels"), "labels of " + r["nameWithOwner"])
        repositories[r["nameWithOwner"]] = sorted([label_entry(g) for g in labels_of], key = lambda g: g["name"].lower())
    labels = {"organization": [], "teams": {}, "repositories": repositories}
    return sorted(types, key = lambda t: t["order"]), labels

def level_of(description):
    """The N of a description that begins "Level N:", or None."""
    d = (description or "").strip()
    if not d.startswith("Level "):
        return None
    rest = d[len("Level "):]
    colon = rest.find(":")
    if colon <= 0 or not rest[:colon].isdigit():
        return None
    return int(rest[:colon])

def _id(v):
    """A type's id as the asset holds it: a whole number as an int, since encoding/json decodes every number as a float."""
    if type(v) == "float":
        return int(v)
    return v

def merge_types(old, github, notes, conflicts, strict = True):
    """A model's types brought to GitHub's, matched by id: renames kept as renames, levels from the descriptions.

    A type whose description begins "Level N:" is of the hierarchy, at that level; one whose description begins
    "Collection:" is a collection, with no level; any other is a conflict, and read_model stops, naming it. Not strict, as
    diff and apply read an account, such a type is kept with no level, a difference to report rather than a stop.
    """
    by_id = {str(_id(t["id"])): t for t in old}
    seen = {}
    merged = {}
    for g in github:
        enabled = g.get("is_enabled", True) != False
        tid = str(_id(g["id"]))
        seen[tid] = True
        description = g.get("description") or ""
        level = level_of(description)
        o = by_id.get(tid)
        if strict and enabled and level == None and not description.startswith(COLLECTION):
            conflicts.append("type " + g["name"] + " (" + tid + "): its description begins neither \"Level N:\" nor \"" + COLLECTION + "\": " + description)
            continue
        if o != None and o.get("level") != None and level != None and int(o["level"]) != level:
            conflicts.append("type " + g["name"] + " (" + tid + "): its description says level " + str(level) + "; the asset says " + str(o["level"]))
            continue
        t = {"name": g["name"], "id": _id(g["id"])}
        if g.get("label"):
            t["label"] = g["label"]
        if level != None:
            t["level"] = level
        if (o != None and o.get("unplanned")) or g.get("unplanned"):
            t["unplanned"] = True
        t["color"] = g.get("color") or ""
        t["description"] = description
        t["enabled"] = enabled
        what = "level " + str(level) if level != None else "a collection"
        if o == None:
            notes.append("type " + g["name"] + " added, " + what)
        elif o["name"] != g["name"]:
            notes.append("type renamed " + o["name"] + " to " + g["name"] + ", id " + tid + ", " + what + " kept")
        merged[tid] = t
    out = [merged[str(_id(t["id"]))] for t in old if str(_id(t["id"])) in merged]
    out.extend([merged[str(_id(g["id"]))] for g in github if str(_id(g["id"])) in merged and str(_id(g["id"])) not in by_id])
    for t in old:
        if str(_id(t["id"])) not in seen:
            notes.append("type " + t["name"] + " removed, id " + str(_id(t["id"])))
    return out

def label_entry(g):
    """A GitHub label as the model holds it: its ID, the node ID REST and GraphQL both give, its name, color and description."""
    return {"id": g.get("node_id") or g.get("id"), "name": g["name"], "color": g.get("color") or "", "description": g.get("description") or ""}

def repository_labels(repos):
    """The labels of each repository named, read over REST, each sorted by name."""
    out = {}
    for repo in repos:
        body = conditional_get("repos/" + repo + "/labels?per_page=100", "", "labels of " + repo)["body"]
        out[repo] = sorted([label_entry(g) for g in body], key = lambda g: g["name"].lower())
    return out

# ── the model ───────────────────────────────────────────────────────────────

def read_model(account):
    """The account's data model as GitHub holds it now.

    Its version, its account, its types and labels, its projects, and in an organization its issue fields and teams.

    A type whose description begins neither "Level N:" nor "Collection:" fits no model, and stops the read, named; so does
    a token that cannot read projects, since a model without them would be no backup of the account.
    """
    return read_account(account)[0]

def read_account(account, strict = True):
    """The account's model as GitHub holds it, every open project of the account, and the account's kind.

    Args:
      account: the account, an organization or a user.
      strict: stop on a type that fits no model, as get does; diff and apply read one as a difference.

    Returns:
      (model, projects, kind): the model read_model returns; every open project, the templates and the projects made from
      them; "organization" or "user".
    """
    kind = owner_kind(account)
    model = {"version": MODEL_VERSION, "account": account}
    conflicts = []
    pinned = {}
    if kind == "organization":
        github_types = conditional_get("orgs/" + account + "/issue-types", "", "issue types of " + account)["body"]
        fields, teams, pinned = read_organization(account)
        maintained = sorted({r: True for t in teams for r in t["repositories"]}.keys())
        labels = {"organization": [], "teams": {}, "repositories": repository_labels(maintained)}
        model["fields"] = fields
        model["teams"] = teams
    else:
        github_types, labels = read_user(account)
    types = merge_types([], github_types, [], conflicts, strict)
    if conflicts:
        fail(account + "'s model, read from GitHub, does not fit: " + "; ".join(conflicts))
    if kind == "organization":
        unplanned = _unplanned_names()
        types = [dict(t, unplanned = True) if t["name"] in unplanned else t for t in types]
        types = [dict(t, pinned_fields = pinned.get(t["name"]) or []) for t in types]
    projects = read_all_projects(account, kind)
    model["types"] = types
    model["labels"] = labels
    model["projects"] = [_template(p, projects, project_owners(model, kind)) for p in templates_of(projects, kind)]
    return model, projects, kind
