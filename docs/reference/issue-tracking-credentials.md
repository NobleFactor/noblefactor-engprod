---
title: "Issue-tracking credentials"
type: Guide
status: Draft
updated: 2026-12-24
---

# Issue-tracking credentials

Every account that issue tracking runs in has one token, which its Triage workflow signs in with: a GitHub App for an organization, a classic personal access token for a user account. `star github model apply` and `restore` refuse an account whose model doesn't identify that token, or whose token isn't where the model says, and write nothing. This guide says what each account needs, how to make it, how to name it to `star`, and how to check and renew it.

It's for the accounts that Noble Factor runs. For an account that somebody sets up with `git install-issue-tracking`, the script makes the token, stores it under names of its own, and renews it ([Setting up an account](../architecture/issue-data-model/11-setting-up-an-account.md)).

The design is [section 4, § 4.1 Credentials](../architecture/issue-data-model/4-storage-and-reach.md#triage), and the work that made the rule is [#451](https://github.com/NobleFactor/noblefactor-engprod/issues/451).

<a id="what-each-account-needs"></a>

## 1. What each account needs

| Account kind | Token | GitHub holds it as | Made by |
| --- | --- | --- | --- |
| Organization | A GitHub App of the organization's own, installed on all its repositories | The organization secrets the Triage workflow template names, `NOBLEFACTOR_AUTOMATION_APP_ID` and `NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY`, visible to every participating repository | An owner of the organization |
| User account | One classic token with the `repo` and `project` scopes | The repository secret the template names, `ADD_TO_PROJECT_PAT`, on each participating repository | The account itself, signed in as it |

A Triage workflow also uses the `GITHUB_TOKEN` GitHub gives every run. Nobody makes or renews it.

What a token is used for and which permissions it carries change as the work does. The model records neither: it records which token the account has and where its value comes from.

### Configure the organization’s App client ID

Open the organization’s **Settings → Developer settings → GitHub Apps**, select its automation App, and copy **Client ID** from **General**. Use this page for both new and existing Apps. In the organization’s **Settings → Secrets and variables → Actions → Variables**, set `ISSUE_TRACKING_CLIENT_ID` to that value and choose **All repositories**. Keep the numeric App ID and private key in their existing secrets. Remove a repository-level override if it shadows the organization’s value.

For `star github model diff`, `apply`, and `restore`, a command-line value takes precedence over `STAR_GITHUB_CLIENT_ID`, which takes precedence over the GitHub extension’s configuration. For example, set shell variables `model`, `organization` and `client_id`, then use either command.

```bash
star github model diff "$model" "$organization" --client-id "$client_id"
STAR_GITHUB_CLIENT_ID="$client_id" star github model diff "$model" "$organization"
```

To use configuration, set the GitHub extension field in `$XDG_CONFIG_HOME/star/config.yaml`.

```yaml
github:
  client_id: "<client-id>"
```

Star verifies the ID against the organization’s own installed automation App. If GitHub holds the numeric ID, star identifies the App by its documented name, `<lowercase-organization>-automation`, and verifies its owner and installation. Diff reports a missing or incorrect ID, an unverified identity, or restricted variable visibility. Apply and restore require a verified identity, then set the organization variable and read back its value and visibility before installing Triage. User accounts use their classic token.

<a id="the-token-record"></a>

## 2. The token record

An account's model names its token in a `token` record:

```yaml
token:
  kind: github-app
  secrets:
    NOBLEFACTOR_AUTOMATION_APP_ID: held
    NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY: held
```

- `kind` is `github-app` for an organization, `classic-token` for a user account.
- `secrets` names each secret the Triage workflow signs in with, and where its value comes from:
  - `env:<NAME>`, an environment variable set for the run;
  - `file:<path>`, a file only its owner can read, mode 600 or stricter;
  - `vault:<vault>/<name>`, a secret in Azure Key Vault, which `star` reads with `az`, signed in;
  - `held`, a secret GitHub already holds everywhere a workflow reads it.
- `star github model get` writes the record from what GitHub holds. For each secret held everywhere, it keeps the source the account's current backup records, or writes `held`. It leaves out a secret GitHub doesn't hold everywhere.
- A reference model names the kind alone. Applying one takes each secret's source from `--token`.

`--token` names a source on the command line, `<SECRET>=env:<NAME>`, `<SECRET>=file:<path>` or `<SECRET>=vault:<vault>/<name>`, comma-separated, and replaces what the record names. A token's value is never taken on the command line. Key Vault names a token's secrets `<account>--<SECRET>`, the secret's underscores made hyphens.

<a id="what-apply-checks"></a>

## 3. What apply checks first

Before its first write, `apply`, and `restore`, check each place a workflow reads each secret:

- in a user account, the repository secret in each participating repository;
- in an organization, the organization secret, which must reach each participating repository, or that repository's own secret of the same name.

They refuse, write nothing, and say how to fix it when:

- the model, or `--token`, names no source for a secret the template signs in with;
- a secret recorded as `held` is missing at any of those places;
- GitHub refuses to list the secrets at a place, because the account `gh` is signed in as can't administer it; this is reported apart from a missing secret;
- a named source can't be read: the variable isn't set, the file is readable by others, `az` isn't signed in, or the vault lacks the secret;
- an organization's app isn't installed on it, when its ID comes from a source `star` can read;
- the record's kind doesn't match the account's.

`star github model diff` reports a secret the record names no source for as a `token` record, `unidentified`, beside the `secret` records for anything missing or unreadable.

<a id="making-a-token-with-star"></a>

## 4. Making a token with star

`star github token make <account> --vault <vault>` makes the account's token where GitHub allows it and stores each value in the vault. It asks nothing at a prompt: a code or a token comes from a source you name, `env:<NAME>` or `file:<path>`, so let your shell do the asking with `read -rs`. Each run says what exists and the next command, and running it again finishes what is left; nothing is ever rolled back or deleted.

**An organization,** in three runs:

1. `star github token make <organization> --vault <vault>` writes the app's manifest, with the permissions of § 5, and opens a page that posts it to GitHub. Confirm there.
2. GitHub then shows the organization's page with `code=` in its address, good for one hour. Put the whole address in a variable and run the next command:

   ```bash
   read -rs CODE && export CODE
   star github token make <organization> --vault <vault> --code env:CODE
   ```

   It checks the address came from the first run, exchanges the code for the app's ID and private key, stores both, and opens the app's install page. Install it on all repositories.
3. `star github token make <organization> --vault <vault>` again finds the app installed and prints the token record to put in the account's model.

If the private key is lost, generate a new one on the app's page and store it with `--from file:<key>.pem`; then delete the lost one there.

**A user account,** in two runs. GitHub offers no way to make a classic token from a script:

1. `star github token make <account> --vault <vault>` opens GitHub's new-token page with the note and the `repo` and `project` scopes filled in. Generate the token there, signed in as the account.
2. Put it in a variable and store it:

   ```bash
   read -rs TOKEN && export TOKEN
   star github token make <account> --vault <vault> --from env:TOKEN
   ```

   It checks the token belongs to the account and has both scopes, reads its expiry, stores it with that expiry, and prints the token record.

A token already in the vault under those names is adopted: checked, and its record printed. `--replace` makes a new one as new versions of the same vault secrets, leaving GitHub's secrets as they are until `apply` runs; revoke the old one only after every workflow works on the new one.

<a id="making-an-organizations-token"></a>

## 5. Making an organization's token by hand

1. Sign in to github.com as an owner of the organization. Click your profile picture, then **Your organizations**, then **Settings** beside the organization, then **Developer settings** and **GitHub Apps** in the left sidebar, then **New GitHub App**.
2. Fill in the form:
   - **GitHub App name:** `<organization>-automation`, in lowercase.
   - **Homepage URL:** `https://github.com/<organization>`.
   - **Webhook:** clear **Active**. Workflows mint tokens from the app; it answers no events.
   - **Repository permissions:** Contents, read and write. Issues, read and write. Pull requests, read and write. Metadata, read-only, which GitHub sets itself.
   - **Organization permissions:** Projects, read and write. Issue Fields, Issue Types, Members and Administration, read-only.
   - **Where can this GitHub App be installed?** Only on this account.
3. Select **Create GitHub App**, and copy the **App ID** and **Client ID** from the page that opens. Set the client ID as described in § 1.
4. Under **Private keys**, select **Generate a private key**. A `.pem` file downloads.
5. Select **Install App**, then **Install** beside the organization, with **All repositories**. `star` refuses an app that has only some of them, since GitHub would leave out the rest without an error.
6. Name both values to `apply`, the key by its file:

   ```bash
   chmod 600 ~/Downloads/<key>.pem
   read -rs APP_ID && export APP_ID
   star github model apply <model> <organization> \
       --token NOBLEFACTOR_AUTOMATION_APP_ID=env:APP_ID,NOBLEFACTOR_AUTOMATION_APP_PRIVATE_KEY=file:<path-to-key>
   ```

   `apply` sets both as organization secrets, visible to all repositories. Store the key where you keep secrets, then delete the downloaded file.

NobleFactor's app has these permissions, and others for work outside issue tracking. The Triage workflow needs only Issues, Projects and Issue Fields. The daily Triage sweep also reads the issue types, the teams with Members, and its own permissions with Administration. Contents and Pull requests are for the workflows that write files. The organization test account's app gets the same permissions, so that a proof there means what it would in production. A GitHub test account never installs a production app or holds a production key.

<a id="making-a-user-accounts-token"></a>

## 6. Making a user account's token by hand

1. Sign in to github.com as the account. The token must be made by the account it serves: a classic token acts as the account that made it, and reaches everything that account can.
2. Open `https://github.com/settings/tokens/new`, the page for a classic token.
   - **Note:** `ADD_TO_PROJECT_PAT for <account>'s Triage workflow`.
   - **Expiration:** your choice. Record the date; renewal is due then.
   - **Scopes:** `repo` and `project`.
3. Select **Generate token**, and copy it.
4. Name it to `apply`:

   ```bash
   read -rs TOKEN && export TOKEN
   star github model apply <model> <account> --token ADD_TO_PROJECT_PAT=env:TOKEN
   ```

   `apply` sets it on each participating repository.

GitHub offers no way to make a classic token from a script, so making it is always by hand; `star github token make` opens the page and stores what you make (§ 4).

<a id="checking"></a>

## 7. Checking

List what each account holds, by name. GitHub never shows a secret's value.

```bash
gh secret list --org <organization>
gh secret list --repo <owner>/<repository>
gh variable list --repo <owner>/<repository>
gh api "orgs/$organization/actions/variables/ISSUE_TRACKING_CLIENT_ID" --jq '{value, visibility}'
star github model diff <model> <account>
```

Every `star github` command, the daily Triage sweep among them, first checks that its sign-in has everything the work needs, and says what is missing and how to add it ([section 6, § 8](../architecture/issue-data-model/6-the-asset-and-its-sync.md#access)).

A secret can be present and still wrong, so the proof is the repository's daily credentials check, which signs in with it. Run it on demand, and read how it ended:

```bash
gh workflow run credentials-check.yml --repo <owner>/<repository>
gh run list --repo <owner>/<repository> --workflow credentials-check.yml --limit 5
```

Besides the secrets each account needs (§ 1), the check reads these:

| Setting | Kind | What it holds | Set on |
| --- | --- | --- | --- |
| `ISSUE_TRACKING_CLIENT_ID` | Organization variable, All repositories | Client ID of the organization’s issue-tracking App (§ 1) | Each organization |
| `TOKEN_ROTATION_DUE` | Organization variable | The date the app's key is next rotated, YYYY-MM-DD | Each organization |
| `TOKEN_CHECK_WATCH` | Repository variable | The other repositories whose daily check this one watches, comma-separated | noblefactor-engprod |
| `TOKEN_CHECK_TARGETS` | Repository variable | The other repositories in the organization this one's workflows write to with the app, comma-separated | A repository whose workflows write elsewhere: devlore-cli and devlore-registry |
| `AZURE_STATIC_SITE` | Repository variable | The static site the repository deploys to Azure | devlore.noblefactor.com |
| `AZURE_CREDENTIALS_EXPIRES` | Repository variable | The date the Azure service principal's secret expires, YYYY-MM-DD | Wherever `AZURE_STATIC_SITE` is set |
| `AZURE_CREDENTIALS`, `AZURE_STATIC_WEB_APPS_API_TOKEN` | Repository secrets | The service principal's JSON, as `azure/login` reads it, and the site's deployment token | Wherever `AZURE_STATIC_SITE` is set |

A workflow that signs in also checks its credentials the moment it fails, with the two steps it ends with, and a bad one raises its alert, naming the workflow (§ 8). The steps skip a run that can't read the repository's secrets, Dependabot's on any event and a fork's pull request, so that such a failure raises no false alert.

<a id="alerts"></a>

## 8. Alerts

Every participating repository checks its token each day and opens an issue, `Token alert: <condition>`, labeled `token-alert` and assigned to you, when something is wrong. GitHub notifies you of each. While the condition holds, the issue gets one comment a day; when the next check finds it gone, the issue closes itself. Closing one by hand doesn't fix anything: the next check opens it again. One alert is different: "New issues aren't reaching Triage" opens when a new issue isn't added to the Triage project though the token is fine, and closes only when a later issue is added.

| Alert | What it means | What to do |
| --- | --- | --- |
| `missing` | The secret the workflows read isn't set | Make the token and name it to `apply` (§§ 4 to 6) |
| `refused` | GitHub refused the token or the app's key, or wouldn't mint an installation token | Renew or regenerate it (§ 9) |
| `client-id` | The repository sees an empty or incorrect issue-tracking client ID | Compare the App’s Client ID with the organization variable (§ 1), check repository overrides, and rerun the credentials check. It clears the alert after a verified match. |
| `not-installed` | The organization's app isn't installed on the organization | Install it on all repositories |
| `short` | The token lacks permissions or scopes the workflows need; the alert names each one | Follow the alert's steps. For an app: set each permission on the app's page and save, then accept the change on the organization's installation page. For a classic token: tick each scope on the token's page, and select **Update token** |
| `unreachable` | The app can't reach this repository, or one the repository variable `TOKEN_CHECK_TARGETS` names | Add the repository to the app's installation, on the organization's Installed GitHub Apps page, or correct the variable |
| `wrong-account` | The classic token signs in as another account | Make it signed in as the account it serves |
| `expiring`, `expired` | The classic token expires within 14 days, or has | Regenerate it (§ 9) |
| `rotation-due`, `rotation-overdue` | The app key's rotation, `TOKEN_ROTATION_DUE`, is within 14 days, or past | Rotate the key, and set the next date |
| "New issues aren't reaching Triage" | A new issue wasn't added to the Triage project, and the token checked fine; each further miss is a comment | Read the run it names and fix the cause, then rerun each missed issue's run from its page. It closes when a later issue reaches Triage, listing the issues missed earlier, to check. When the run failed before it could tell where the issue belongs, it says the issue may not have been placed |
| `azure-missing`, `azure-refused` | A site's Azure service principal, `AZURE_CREDENTIALS`, isn't set, or Azure refuses it | Make a new secret for it in Azure, and store the JSON `azure/login` reads |
| `azure-expiring`, `azure-expired` | Its secret expires within 14 days, or has, by `AZURE_CREDENTIALS_EXPIRES` | Make a new secret, store it, and set the variable to its expiry date |
| `azure-expiry-unset` | The repository variable `AZURE_CREDENTIALS_EXPIRES` isn't set, or isn't a date | Set it to the date the service principal's secret expires, YYYY-MM-DD |
| `azure-short` | The service principal can't read the site named by `AZURE_STATIC_SITE` | Grant it access to the site's resource group, or correct the variable |
| `deploy-token-missing`, `deploy-token-stale` | `AZURE_STATIC_WEB_APPS_API_TOKEN` isn't set, or isn't the site's current deployment token | Copy the site's deployment token from Azure into the secret |
| `no-recent-check in <repository>` | That repository's daily check has stopped running | Re-enable its workflow on its Actions page |

When a workflow that signs in fails, its alert gets a line naming the workflow and its run: rerun it once the cause is fixed. A failure whose credentials check fine raises nothing.

An alert closes only when the check proves its own condition gone: fixing one thing closes another's alert only once the check can test it. GitHub not reached, a rate limit or a GitHub server error raises no alert and closes none: the run fails, and the next day's check tries again. A run that can't write an alert fails too, so a failed check run is worth reading even when no alert is open. Two runs at once can open the same alert twice; the later is closed as a duplicate of the earlier, its Resolution set to Duplicate.

<a id="renewing"></a>

## 9. Renewing

- **A GitHub App's private key doesn't expire.** To rotate it, generate a new key on the app's page, name it to `apply` with `--token`, verify every workflow that signs in with it, and only then delete the old key on the app's page.
- **A classic token expires on the date chosen when it was made.** GitHub emails the account a week before. Open the token at `https://github.com/settings/tokens` and select **Regenerate token**, which keeps its note and scopes, then name it to `apply` with `--token`.
- **An Azure service principal's secret expires** on the date chosen when it was made. Add a new one with `az ad app credential reset --id <appId> --append --years 1`, store the JSON `azure/login` reads, with `clientId`, `clientSecret`, `subscriptionId` and `tenantId`, in the repository secret `AZURE_CREDENTIALS`, and set the repository variable `AZURE_CREDENTIALS_EXPIRES` to the new secret's expiry, YYYY-MM-DD. Once the site deploys with it, delete the old secret with `az ad app credential delete`.
- **A static site's deployment token** doesn't expire, but a reset in Azure makes the stored one stale. Copy the current one with `az staticwebapp secrets list --name <site> --query properties.apiKey -o tsv` into the repository secret `AZURE_STATIC_WEB_APPS_API_TOKEN`.
- **A `gh` login** is whatever credential stands behind it. Renew one from the browser sign-in with `gh auth refresh -h github.com -s project,admin:org,workflow`, signed in as the account.

<a id="why"></a>

## 10. Why these credentials

- **A workflow's own token can't reach a project.** `GITHUB_TOKEN` reaches only the run's repository. A project belongs to the account, so adding an issue to the Triage project needs a credential of the account.
- **An organization uses a GitHub App.** An app acts as itself, with exactly the permissions its installation grants. Triage mints a token from the App’s client ID and private key with `actions/create-github-app-token`. The token expires within an hour. The daily check uses the numeric App ID and private key to authenticate independently and verify the client ID Triage sees.
- **A user account uses a classic token.** A GitHub App can't be granted a user account's projects, and a fine-grained token can't reach them either; only a classic token with the `project` scope can, with `repo` for a private repository. One token serves all the account's participating repositories.
- **The `gh` logins** are what `star` runs as: `repo` for private repositories and their issues, `project` for projects, `admin:org` for an organization's secrets and variables, and `workflow` to land workflow files. The `model` commands, `token make` for an organization, and a Triage sweep you run yourself also take the account's owner: GitHub shows anyone else only part of an account, without an error. To check a sign-in, run `star github access check <account> --for model`; [section 6 of the design, § 8](../architecture/issue-data-model/6-the-asset-and-its-sync.md#access) lists the kinds of work.

Any NobleFactor workflow that must write beyond its own repository can mint a token the same way, from the same two organization secrets. It gets exactly the app's permissions. An owner adds a new permission on the app's page, and then accepts it on each installation, production's and the test account's alike.
