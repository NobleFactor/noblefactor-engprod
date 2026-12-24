# SPDX-License-Identifier: Apache-2.0
# Copyright Noble Factor. All rights reserved.

"""The check of gh's access that every command talking to GitHub makes first, failing with the one fix it finds.

Ruled 2026-10-26 (noblefactor-engprod#377): the extension checks access, and when the login is missing or stale or
access is denied, it exits with specific instructions. It never signs in itself: star captures a command's output, so
gh's one-time code would never reach the user, and the sessions that run star must not change credentials. The user
signs in and adds a scope; GitHub issues the token and refuses what it cannot do. Loads nothing, so that model.star
can load it without scheme.star.

#621: a failed check is diagnosed from what actually stopped it. gh prints "The token in keyring is invalid" for a login
it couldn't check, even when no request reached GitHub, so that line decides nothing; the login's "- Error:" line, or a
call's own output, does. A connection failure, DNS, a timeout, a refused or reset connection, or TLS, is named as one
and recommends no change to any credential. Only a 401 or "Bad credentials" is a rejected token. Anything else is
quoted, with no fix claimed. Every call after the login's stops the same way when its exit status isn't 0.

#741: the check holds the sign-in to everything the command needs, NEEDS, before the command reads or writes anything,
and names all that is missing at once, with the steps that add it for that kind of sign-in: a gh login, a token in a
variable, or an app. A person's command makes no request for it that it didn't make before; an app's makes one.

#745: the check also asks what the sign-in can reach, since GitHub refuses no one who sees part of an account: it leaves
the rest out and gives no error. Work on a whole account takes its owner, one more request, and an app takes every
repository. A command that changes issues finds out from what it reads whether it may change each one, and refuses before
its first write (steps.star, refuse_unwritable).
"""

# access.star

# ── what each kind of work needs ────────────────────────────────────────────

# What a command that reads needs of an app: issues with their types and fields, the teams, and the projects.
_APP_READS = {
    "metadata": "read",
    "issues": "read",
    "issue_fields": "read",
    "issue_types": "read",
    "members": "read",
    "organization_projects": "read",
}

# What a command that writes issues and their project rows needs of an app.
_APP_WRITES = dict(_APP_READS, issues = "write", organization_projects = "write")

# Both kinds of account.
_EITHER = ["organization", "user"]

# What each kind of work needs of a sign-in, the one list of it (#741): a command names its kind to check_access. A gh
# login and a classic token hold scopes; an app holds permissions, each at a level. The scopes are listed whole, those a
# gh login always has among them, since a token in a variable has only what it was made with. None for the permissions is
# work that takes a person's sign-in.
#
# owner_of is the kinds of account the work takes the owner of, since it reads or changes the whole of one (#745).
#
# The daily credentials check proves a token or an app before any work needs it, from
# workflow-templates/credentials-check.json, and a new app is made with templates/automation-app.json. The tests hold
# both to this list.
NEEDS = {
    # The gets, the lists and the report of schedules and scenarios.
    "read": {"scopes": ["repo", "read:org", "read:project"], "permissions": _APP_READS, "owner_of": []},
    # The commands that write issues and their project rows.
    "write": {"scopes": ["repo", "read:org", "project"], "permissions": _APP_WRITES, "owner_of": []},
    # The Triage sweep, which writes the same over every repository and Triage project of an account.
    "sweep": {"scopes": ["repo", "read:org", "project"], "permissions": _APP_WRITES, "owner_of": _EITHER},
    # plan link, which reads plans' files too, and writes issues but no project row.
    "link": {
        "scopes": ["repo", "read:org", "read:project"],
        "permissions": dict(_APP_READS, contents = "read", issues = "write"),
        "owner_of": [],
    },
    # model get, diff and backup, which read the whole model. GitHub lists an organization's secrets to admin:org alone.
    "model": {"scopes": ["repo", "admin:org", "read:project"], "permissions": None, "owner_of": _EITHER},
    # model apply and restore.
    "configure": {"scopes": ["repo", "project", "admin:org", "workflow"], "permissions": None, "owner_of": _EITHER},
    # token make. A user account's token is made on GitHub's own page, signed in there as the account.
    "token": {"scopes": ["repo", "admin:org"], "permissions": None, "owner_of": ["organization"]},
}

# The scopes only an organization's data needs. A user account has no teams, so work on one goes without them.
_ORGANIZATION_SCOPES = ["read:org", "admin:org"]

# The scopes of a user account's classic token, which its workflows write issues and project rows with.
USER_TOKEN_SCOPES = [s for s in NEEDS["write"]["scopes"] if s not in _ORGANIZATION_SCOPES]

# The broader scopes that give a scope: GitHub lists the broadest alone.
_GIVEN_BY = {"read:org": ["write:org", "admin:org"], "read:project": ["project"]}

# What an app needs to show its own permissions, which its token doesn't list: GitHub lists them with the organization's
# installations.
_APP_SHOWS = {"organization_administration": "read"}

_LEVELS = {"read": 1, "write": 2, "admin": 3}

# A permission and a level as the app's page on GitHub names them.
_PERMISSION_NAMES = {
    "contents": "Repository permissions > Contents",
    "issue_fields": "Organization permissions > Issue Fields",
    "issue_types": "Organization permissions > Issue Types",
    "issues": "Repository permissions > Issues",
    "members": "Organization permissions > Members",
    "metadata": "Repository permissions > Metadata",
    "organization_administration": "Organization permissions > Administration",
    "organization_projects": "Organization permissions > Projects",
}
_LEVEL_NAMES = {"read": "Read-only", "write": "Read and write", "admin": "Admin"}

# The end of an app's login, and the login of the token GitHub gives each workflow run.
_BOT = "[bot]"
_RUN_TOKEN = "github-actions" + _BOT

_GUIDE = "https://github.com/NobleFactor/noblefactor-engprod/blob/develop/docs/reference/issue-tracking-credentials.md"

# ── what a failure says ─────────────────────────────────────────────────────

# What a connection failure says, as gh and Go's network stack word it, in lower case.
_CONNECTION = [
    "no such host",
    "i/o timeout",
    "timeout",
    "timed out",
    "connection refused",
    "connection reset",
    "network is unreachable",
    "no route to host",
    "tls:",
    "x509:",
    "certificate",
    "eof",
]

# What a rejected credential says.
_REJECTED = ["401", "bad credentials"]

# The prefixes GitHub gives its tokens, scrubbed from any line a message quotes, and the characters a token holds.
_TOKEN_PREFIXES = ["ghp_", "gho_", "ghu_", "ghs_", "ghr_", "github_pat_"]
_TOKEN_CHARACTERS = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_"

def _run(command):
    """A shell command's exit status and its output, standard error with it: (status, output)."""
    out = shell.exec(command = "{ " + command + "; } 2>&1; echo \"__star_exit=$?\"").stdout
    cut = out.rfind("__star_exit=")
    if cut < 0:
        return 1, out
    code = out[cut + len("__star_exit="):].strip()
    return (int(code) if code.isdigit() else 1), out[:cut]

def _scrub(line):
    """A line of gh's with anything shaped like a GitHub token replaced by <token>, so that a message can quote it.

    A token is one of GitHub's prefixes, wherever it starts, and every token character after it: inside an assignment,
    quotes, a URL's credentials or anything else, the text around it kept (#621).
    """
    out = ""
    rest = line
    for _ in range(len(line) + 1):
        at = -1
        prefix = ""
        for p in _TOKEN_PREFIXES:
            i = rest.find(p)
            if i >= 0 and (at < 0 or i < at):
                at = i
                prefix = p
        if at < 0:
            break
        end = at + len(prefix)
        for c in rest[end:].elems():
            if c not in _TOKEN_CHARACTERS:
                break
            end += 1
        out += rest[:at] + "<token>"
        rest = rest[end:]
    return out + rest

def _diagnose(text):
    """What a failure's text says stopped it: ("connection", line), ("rejected", line), or ("unknown", line).

    The text's error lines decide: gh's "- Error: ..." in auth status, or a call's output. They are read scrubbed, so
    that a token's characters never read as a word, and a line is quoted scrubbed.
    """
    lines = [x.strip() for x in text.replace("\r", "").split("\n") if x.strip() != ""]
    errors = [x for x in lines if x.lstrip("- ").lower().startswith("error")] or lines
    line = _scrub(errors[-1].lstrip("- ")) if errors else "no answer"
    said = _scrub(" ".join(errors)).lower()
    for s in _CONNECTION:
        if s in said:
            return "connection", line
    for s in _REJECTED:
        if s in said:
            return "rejected", line
    return "unknown", line

def _active_login(status):
    """The block of gh auth status's output for the login in use, or None when there is none.

    It is {ok, account, source, scopes, error}, error the block's "- Error:" line, or "" when there is none. scopes is
    None when gh lists none, as for a GitHub App's token, which holds permissions rather than scopes (#738).
    """
    for block in status.replace("\r", "").split("\n\n"):
        lines = [line.strip() for line in block.split("\n") if line.strip() != ""]
        if not [line for line in lines if line == "- Active account: true"]:
            continue
        head = [line for line in lines if line.startswith("✓ ") or line.startswith("X ")]
        if not head:
            continue
        login = {"ok": head[0].startswith("✓ "), "account": "", "source": "", "scopes": None, "error": ""}
        if " account " in head[0]:
            login["account"] = head[0].split(" account ", 1)[1].split(" (", 1)[0]
        if "(" in head[0]:
            login["source"] = head[0].rsplit("(", 1)[1].rstrip(")")
        for line in lines:
            if line.startswith("- Token scopes:"):
                login["scopes"] = [s.strip().strip("'") for s in line[len("- Token scopes:"):].split(",") if s.strip()]
            if line.startswith("- Error:"):
                login["error"] = line
        return login
    return None

def _holds(scopes, scope):
    """Whether a token's scopes give scope, itself or through a broader one."""
    return len([s for s in [scope] + _GIVEN_BY.get(scope, []) if s in scopes]) > 0

def _unreachable(command, line, rerun):
    """The failure for GitHub not reached: what gh said, and the network to check; no credential is at fault."""
    fail("GitHub can't be reached from this machine, so " + command + " can't use it: " + line + "\n" +
         "No credential is at fault: check the network, a proxy (HTTPS_PROXY) or a VPN, " + rerun)

def _rejected(login, rerun):
    """The failure for a token GitHub refused: replace the variable's, or renew gh's login."""
    source = login["source"]
    if source == "GH_TOKEN" or source == "GITHUB_TOKEN":
        fail("GitHub refused the token in " + source + " (401: bad credentials); it has expired or been revoked.\n" +
             "Replace it, or unset " + source + " to use your gh login, " + rerun)
    fail("GitHub refused gh's token" + (" for " + login["account"] if login["account"] else "") +
         " (401: bad credentials); it has expired or been revoked.\n" +
         "Renew your login:  gh auth refresh --hostname github.com\n" + rerun)

def _stopped(command, login, what, text, rerun):
    """The failure for a call that stopped: a connection failure, a rejected token, or gh's own words."""
    kind, line = _diagnose(text)
    if kind == "connection":
        _unreachable(command, line, rerun)
    if kind == "rejected":
        _rejected(login, rerun)
    fail("gh couldn't " + what + ": " + line + "\nNo fix is known for that answer; " + rerun)

def _lacks(command, login, missing, rerun):
    """Fail naming every scope a sign-in lacks, and how to add them: to gh's login, or to the token in a variable."""
    who = login["account"] or "this login"
    source = login["source"]
    one = len(missing) == 1
    lacks = " lacks the scope" + ("" if one else "s") + " " + command + " needs: " + ", ".join(missing) + ".\n"
    add = "Add " + ("it" if one else "them") + ":  "
    if source == "GH_TOKEN" or source == "GITHUB_TOKEN":
        fail("The token in " + source + ", " + who + "'s," + lacks + add + "signed in to GitHub as " + who +
             ", open https://github.com/settings/tokens, select the token, tick " + ", ".join(missing) +
             ", and select Update token,\n" + rerun)
    fail("Your gh login as " + who + lacks + add + "gh auth refresh --hostname github.com --scopes " +
         ",".join(missing) + "\n" + rerun)

def _check_name(account, rerun):
    """Stop on a name that can't be an account's, before a request is made of it."""
    if [c for c in account.elems() if not (c.isalnum() or c == "-")]:
        fail(account + " isn't a GitHub account's name: one is letters, digits and hyphens.\n" + rerun)

def _kind(command, login, account, kinds, rerun):
    """An account's kind, "organization" or "user", as GitHub says; kinds keeps each answer, so that it is asked once.

    An account GitHub doesn't have stops the command.
    """
    if account in kinds:
        return kinds[account]
    _check_name(account, rerun)
    code, kind = _run("gh api graphql -f query='query starOwner { repositoryOwner(login: \"" + account + "\") " +
                      "{ __typename login id } }' --jq '.data.repositoryOwner.__typename // \"\"'")
    if code != 0:
        _stopped(command, login, "look up the account " + account, kind, rerun)
    kind = kind.strip()
    if kind == "":
        fail("GitHub has no account named " + account + " that " + (login["account"] or "this login") + " can see.\n" +
             "Check the name, " + rerun)
    kinds[account] = {"Organization": "organization", "User": "user"}.get(kind, kind)
    return kinds[account]

def _permission_lines(needed):
    """Each permission of needed on a line of its own, as the app's page on GitHub names it, sorted."""
    lines = ["  " + _PERMISSION_NAMES[p] + ": " + _LEVEL_NAMES[needed[p]] for p in needed]
    return "\n".join(sorted(lines)) + "\n"

def _check_app(command, login, organization, needed, rerun):
    """Stop, naming every permission an app lacks in an organization, and whether it has every repository, with the fixes.

    An app given some repositories sees no others, and GitHub gives no error for them (#745), so its work would pass over
    them. The same answer says both, in one request (#741).
    """
    if login["account"] == _RUN_TOKEN:
        fail("A workflow run's own token reaches only its repository, never a project, so it can't run " + command +
             ".\nSign in with the organization's app, or a user account's classic token: " + _GUIDE + "\n" + rerun)
    _check_name(organization, rerun)
    app = login["account"][:-len(_BOT)]
    code, answer = _run("gh api --paginate 'orgs/" + organization + "/installations?per_page=100' --jq " +
                        "'.installations[] | select(.app_slug == \"" + app + "\") | {permissions, repository_selection, html_url} | tojson'")
    page = "https://github.com/organizations/" + organization + "/settings/installations"
    steps = ("An owner of " + organization + " grants them in two steps:\n" +
             "  1. Set and save them: https://github.com/organizations/" + organization + "/settings/apps/" + app + "/permissions\n" +
             "  2. Accept them for the organization: ")
    if code != 0 and "(HTTP 404)" in answer:
        fail("The app " + app + " can't see an organization named " + organization + ".\n" +
             "A user account's issues take its classic token, never an app: " + _GUIDE + "\n" + rerun)
    if code != 0 and ("(HTTP 403)" not in answer or "rate limit" in answer.lower()):
        _stopped(command, login, "read the permissions of the app " + app + " in " + organization, answer, rerun)
    if code != 0:
        fail("The app " + app + " can't show which permissions it has in " + organization + ", so " + command +
             " can't tell which it lacks. It needs all of these:\n" + _permission_lines(dict(needed, **_APP_SHOWS)) +
             steps + page + "\n" + rerun)
    installed = [json.decode(data = line) for line in answer.split("\n") if line.strip() != ""]
    if not installed:
        fail("The app " + app + " isn't installed on " + organization + ".\n" +
             "Install it on all repositories: https://github.com/apps/" + app + "/installations/new\n" + rerun)
    granted = installed[0].get("permissions") or {}
    page = installed[0].get("html_url") or page
    short = {p: needed[p] for p in needed if _LEVELS.get(granted.get(p), 0) < _LEVELS[needed[p]]}
    problems = []
    if short:
        problems.append("The app " + app + " lacks permissions " + command + " needs in " + organization + ":\n" +
                        _permission_lines(short) + steps + page)
    if installed[0].get("repository_selection") != "all":
        problems.append("The app " + app + " has only some of " + organization + "'s repositories, and GitHub leaves out the " +
                        "others without an error.\n" +
                        "An owner of " + organization + " gives it all of them, under Repository access: " + page)
    if problems:
        fail("\n".join(problems) + "\n" + rerun)

def _check_needs(command, login, needs, accounts, kinds, rerun):
    """Stop, naming everything the sign-in lacks for this kind of work on these accounts, and how to add it (#741)."""
    if login["scopes"] == None:
        # An app's token lists no scopes, and neither does a fine-grained one, which GitHub shows no permissions of: that
        # one goes on, and GitHub refuses what it doesn't permit.
        if not login["account"].endswith(_BOT):
            return
        if needs["permissions"] == None:
            fail(command + " takes a person's sign-in, and this one is the app " + login["account"][:-len(_BOT)] + "'s.\n" +
                 "Sign in with gh as a person who has the scopes " + ", ".join(needs["scopes"]) + ", " + rerun)
        for account in accounts:
            _check_app(command, login, account, needs["permissions"], rerun)
        return
    missing = [s for s in needs["scopes"] if not _holds(login["scopes"], s)]
    if [s for s in missing if s in _ORGANIZATION_SCOPES]:
        if not [a for a in accounts if _kind(command, login, a, kinds, rerun) == "organization"]:
            missing = [s for s in missing if s not in _ORGANIZATION_SCOPES]
    if missing:
        _lacks(command, login, missing, rerun)

def _check_owner(command, login, account, owner_of, kinds, rerun):
    """Stop, for work on the whole of an account, unless the sign-in owns it (#745).

    GitHub shows an account's owner all of it, and anyone else a part, with no error for the rest: a secret team, or a
    private repository or project. So a model anyone else read would be short, and nothing would say so. An app has what
    its installation gives it instead (_check_app). A user account's own sign-in takes no request; another takes one.
    """
    if not owner_of or login["account"].endswith(_BOT):
        return
    _check_name(account, rerun)
    who = login["account"] or "this login"
    kind = "user"
    owns = login["account"].lower() == account.lower()
    if not owns:
        code, answer = _run("gh api graphql -f query='query starAccess { repositoryOwner(login: \"" + account + "\") " +
                            "{ __typename ... on Organization { viewerCanAdminister } ... on User { isViewer } } }' --jq " +
                            "'.data.repositoryOwner | \"\\(.__typename) \\(.viewerCanAdminister == true or .isViewer == true)\"'")
        if code != 0:
            _stopped(command, login, "ask whether " + who + " owns " + account, answer, rerun)
        answer = answer.strip().split(" ")
        kind = {"Organization": "organization", "User": "user"}.get(answer[0], "")
        owns = answer[-1] == "true"
    if kind == "":
        _kind(command, login, account, kinds, rerun)
    if kind not in owner_of:
        return
    if login["scopes"] == None:
        fail("GitHub shows nobody what a fine-grained token can reach, and " + who + " is signed in with one, so " + command +
             " can't tell whether it would see all of " + account + ".\n" +
             "Sign in with gh auth login, or with a classic token, " + rerun)
    if owns:
        return
    if kind == "user":
        fail(command + " works on all of " + account + "'s account, and " + who + " isn't " + account + ".\n" +
             "GitHub shows anyone else only part of it, with no error for the rest, such as a private repository or project.\n" +
             "Sign in as " + account + ":  gh auth login --hostname github.com\n" + rerun)
    fail(command + " works on all of " + account + ", and " + who + " doesn't own it.\n" +
         "GitHub shows anyone else only part of it, with no error for the rest, such as a secret team, or a private repository or project.\n" +
         "An owner of " + account + " runs it, or makes " + who + " an owner: https://github.com/orgs/" + account + "/people\n" + rerun)

def _limited(head, answer):
    """Whether an answer is GitHub's rate limit: a 429, or a 403 with a Retry-After, no requests left, or the words."""
    said = answer.lower()
    if " 429 " in head + " ":
        return True
    if " 403 " not in head + " ":
        return False
    return "retry-after:" in said or "x-ratelimit-remaining: 0" in said or "rate limit" in said

def _header(answer, name):
    """The value of an answer's header, its name in lower case, or ""."""
    for line in answer.replace("\r", "").split("\n"):
        if line.lower().startswith(name + ":"):
            return line.split(":", 1)[1].strip()
    return ""

def _local_time(seconds):
    """A time given in seconds since the epoch, as local time, or "" when it isn't one."""
    if not seconds.isdigit():
        return ""
    shape = " '+%Y-%m-%d %H:%M %Z'"
    _, at = _run("date -d @" + seconds + shape + " 2>/dev/null || date -r " + seconds + shape)
    return at.strip()

def _check_organization(command, login, org, rerun):
    """Stop, saying why, when a login can't reach an organization a command names, though its token has every scope (#626)."""
    code, answer = _run("gh api -i orgs/" + org)
    head = answer.replace("\r", "").split("\n")[0].strip()
    if not head.startswith("HTTP"):
        if code != 0:
            _stopped(command, login, "read the organization " + org, answer, rerun)
        return
    if _limited(head, answer):
        wait = _header(answer, "retry-after")
        until = "" if wait else _local_time(_header(answer, "x-ratelimit-reset"))
        when = ", for " + wait + " seconds" if wait else (", until " + until if until else "")
        fail("GitHub's rate limit stopped the check reading the organization " + org + when + ".\n" +
             "No access or token needs changing: rerun " + command + (" after that." if when else " later."))
    if " 401 " in head + " ":
        _rejected(login, rerun)
    if " 404 " in head + " " or " 403 " in head + " ":
        who = login["account"] or "this login"
        fail(who + " cannot see the organization " + org + " (GitHub answered " + head.split(" ", 1)[-1] +
             "), though the token holds every scope " + command + " needs.\n" +
             "No command here fixes this: an owner of " + org + " must grant " + who + " access to it.")

    # Any other failed answer, a server error among them, proves nothing about the token, and stops the command.
    if code != 0:
        fail("gh couldn't read the organization " + org + ": GitHub answered " + _scrub(head.split(" ", 1)[-1]) +
             ".\nNo fix is known for that answer; " + rerun)

def check_access(command, work, account = "", accounts = [], dry_run = False):
    """Fail with the fix when gh cannot do what command needs.

    It checks, in order: gh is there, signed in, with a live token; GitHub's rate limit; that the sign-in has everything
    the command's kind of work needs, naming all it lacks at once (#741); the account a command names: that GitHub has
    it, and, for an organization, that this login can reach it (#626); and, for work on the whole of an account, that the
    sign-in owns it (#745). A check that can't reach GitHub stops the command, named as a connection failure (#621).

    Args:
      command: the command as the user typed it, star github <...>, named in every message.
      work: the kind of work it does, a key of NEEDS.
      account: the account the command reads, an organization or a user, checked when given.
      accounts: the accounts whose issues the command reads or writes, when it names none to check: what the work needs
        depends on whether one of them is an organization.
      dry_run: under star's --dry-run every shell.exec is skipped, so nothing can be checked and nothing is.

    Returns:
      The account's kind, "organization" or "user"; "" when no account is given, or under --dry-run.
    """
    if dry_run:
        return ""
    rerun = "then rerun " + command + "."

    _, found = _run("command -v gh >/dev/null && echo yes || echo no")
    if found.strip() != "yes":
        fail("gh is not on PATH on this machine.\nInstall it: https://cli.github.com/\n" + rerun)

    _, status = _run("gh auth status --hostname github.com")
    login = _active_login(status)
    if login == None:
        fail("You are not signed in to github.com with gh on this machine.\n" +
             "Sign in:  gh auth login --hostname github.com\n" + rerun)

    if not login["ok"]:
        if login["error"] == "":
            _rejected(login, rerun)
        what = "check its login" + (" for " + login["account"] if login["account"] else "")
        _stopped(command, login, what, login["error"], rerun)

    who = login["account"] or "this login"
    code, rate = _run("gh api rate_limit --jq '.resources.core | \"\\(.remaining) \\(.reset)\"'")
    if code != 0:
        _stopped(command, login, "read GitHub's rate limit", rate, rerun)
    rate = rate.strip().split(" ")
    if len(rate) == 2 and rate[0] == "0" and rate[1].isdigit():
        _, at = _run("date -d @" + rate[1] + " '+%Y-%m-%d %H:%M %Z' 2>/dev/null || " +
                     "date -r " + rate[1] + " '+%Y-%m-%d %H:%M %Z'")
        fail("GitHub's rate limit for " + who + " is spent; it resets at " + at.strip() + ".\n" +
             "Rerun " + command + " after that.")

    kinds = {}
    needs = NEEDS[work]
    named = {a: True for a in ([account] if account else accounts) if a}
    _check_needs(command, login, needs, named.keys(), kinds, rerun)

    kind = ""
    if account:
        kind = _kind(command, login, account, kinds, rerun)
        if kind == "organization":
            _check_organization(command, login, account, rerun)
    for a in named.keys():
        _check_owner(command, login, a, needs["owner_of"], kinds, rerun)
    return kind
