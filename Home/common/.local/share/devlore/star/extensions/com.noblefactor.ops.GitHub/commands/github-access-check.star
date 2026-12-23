# SPDX-License-Identifier: Apache-2.0
# Copyright Noble Factor. All rights reserved.

"""star github access check: whether the gh sign-in can do a kind of work on an account's issues.

Every star github command makes this check before its own first request (#741). This command makes it and nothing else,
for a program that makes requests of its own: git deliver-pr finish runs it before it reads or writes anything (#742),
so that one list says what each kind of work needs, and one set of messages says how to add what is missing.
"""

# github-access-check.star

load("commands/access.star", "NEEDS", "check_access")
load("commands/model.star", "refuse_dry_run")

_COMMAND = "star github access check"

def run(_command, ctx):
    """Make the check: return the account, its kind and the work when nothing is missing, and fail with the fix when it is.

    Args:
      _command: the command as star names it.
      ctx: the invocation: ctx.args carries the account, --for and --command; ctx.dry_run, star's --dry-run, which the
        check refuses until NobleFactor/devlore-cli#1170 lets a dry run read.
    """
    refuse_dry_run(ctx.dry_run)
    account = (ctx.args.get("account") or "").strip()
    if account == "":
        fail("name the account: " + _COMMAND + " <account> [--for <work>]")
    work = (ctx.args.get("for") or "").strip()
    if work not in NEEDS:
        fail("--for is a kind of work, " + ", ".join(NEEDS.keys()) + ", not " + work)
    command = (ctx.args.get("command") or "").strip() or _COMMAND
    return [{"account": account, "kind": check_access(command, work, account = account, dry_run = ctx.dry_run), "for": work}]
