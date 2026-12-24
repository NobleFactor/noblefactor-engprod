---
title: "Docker Sandboxes (sbx) proxy capabilities"
type: Reference
status: Draft
created: 2026-12-05
updated: 2026-12-05
---

<a id="docker-sandboxes-sbx-proxy-capabilities"></a>

# Docker Sandboxes (`sbx`) proxy capabilities

[Up: Documentation](../index.md) · [Workstation control plane](../architecture/workstation/1-control-plane.md#66-configuration-delegation-canonical-egress-policy-governance-and-retention-classes-i7) · [Control-plane decisions](../architecture/workstation/1-control-plane.decisions.md)

This reference catalogs the built-in host-proxy, network-policy, secret-injection, auditing, and daemon-setting capabilities observed directly from `sbx v0.55.0` (`4e3a1998da25c1634f14e4c6ddc6ccefc9904449`, build `46438929366.1`) and [Docker's network and HTTP rule syntax](https://docs.docker.com/ai/governance/reference/network-rules/) and [kit capability reference](https://docs.docker.com/ai/sandboxes/customize/author/capabilities/) on 2026-12-05. Entries marked `✅` are the capabilities adopted by the workstation control plane under `WCP-006`, `WCP-007`, and `WCP-008`; entries marked `—` are intentionally unused. Refresh this sheet whenever the workstation upgrades its pinned `sbx` version.

<a id="1-network-filtering-and-rules"></a>

## 1. Network filtering and rules

Configured through `sbx policy` and sandbox kit capabilities (`network-policy@1` and `network-policy@2`), enforced by `sandboxd`'s host-side proxy (`gateway.docker.internal:3128`).

| Use | Capability | What `sbx` provides | How the workstation uses it |
| :-: | --- | --- | --- |
| ✅ | Default stance: `deny-all` | Blocks all outbound traffic except explicit allow rules (`sbx policy init deny-all`) | Default baseline stance (`WCP-007`) |
| — | Default stances: `balanced` / `allow-all` | Pre-populated developer allow list or unrestricted outbound access | Unused; the control plane manages explicit allow lists |
| ✅ | Host and wildcard allow/deny | Exact hostname, single-label `*`, multi-label `**`, and optional `:port` | Core outbound allow and deny rules (`WCP-007`) |
| ✅ | IPv4 and IPv6 CIDR rules | Allow or deny IP ranges (for example, `10.0.0.0/8`) | Blocking private/LAN ranges or allowing explicit host endpoints |
| ✅ | Global, kit, and per-sandbox scopes | Global rules, kit-declared rules (`network-policy@1`/`@2`), and `--sandbox`-scoped rules | Maps to the seven-level precedence table and per-sandbox host-listener rules |
| ✅ | L7 HTTP method, path, and query rules | `--method`, `--path` glob (`*`/`**`), and `--query name=value`; proxy decrypts and checks each HTTP request | Restricts specific API endpoints where needed (local sandboxes only; unsupported on IP/CIDR) |
| — | Outbound UDP (`--protocol udp`) | Experimental outbound UDP filtering (ICMP is always blocked) | Unused; TCP-only unless a future tool requires UDP |
| — | Remote Docker org governance profiles | `sbx policy profile` pushed from Docker cloud org governance | Unused; the local control plane owns policy |

<a id="2-secret-and-token-injection"></a>

## 2. Secret and token injection

Configured through `sbx secret`, keeping host credentials outside the microVM while injecting headers on allowed outbound requests.

| Use | Capability | What `sbx` provides | How the workstation uses it |
| :-: | --- | --- | --- |
| ✅ | Built-in service secret injection | Proxy injects auth headers for `anthropic`, `copilot`, `cursor`, `devin`, `droid`, `github`, `google`, `groq`, `mistral`, `nebius`, `openai`, `openrouter`, and `xai` (global or `--sandbox`) | Injects AI model API keys and the non-push `noblefactor-agents` GitHub token (`WCP-006`) |
| ✅ | Custom secret injection (`set-custom`) | Exposes a placeholder env var inside the sandbox; proxy substitutes the real secret in named `--header` fields for exact or wildcard `--host` patterns (global or `--sandbox`) | Injects host-managed tokens for non-built-in APIs (`WCP-006`) |
| ✅ | Dynamic secret resolvers (`--ref`, `--command`, `--refresh`) | Resolves secrets on the host on demand or on a refresh TTL from 1Password (`op://`), AWS Secrets Manager ARNs, or an absolute host helper outside writable mounts | Lets the control plane mint and rotate short-lived tokens (such as non-push GitHub App tokens) without static keys |
| ✅ | Container registry credentials (`--registry`) | Host-only by default for pulling private kits and templates, or proxy-injected into sandboxes (`--sandbox` or `--all-sandboxes`, with optional `--registry-auth-endpoint`) | Pulls private `ghcr.io` workstation kits on the host (and read-only inside sandboxes if needed) |
| — | Built-in OAuth secret storage (`--oauth`) | Stores global OpenAI OAuth tokens locally (`openai` and `anthropic` on cloud) | Unused; interactive VS Code tunnel and agent subscription logins remain separate (`WCP-006`) |

Privileged credentials that could bypass control-plane authorization — specifically `noblefactor-agents` Git push credentials and Owner GitHub credentials — are never injected through `sbx secret`; those operations run strictly on the host (`WCP-006`, `WCP-009`).

<a id="3-inspection-checking-and-logging"></a>

## 3. Inspection, checking, and logging

Built-in daemon verification and audit surfaces exposed by `sbx policy`.

| Use | Capability | What `sbx` provides | How the workstation uses it |
| :-: | --- | --- | --- |
| ✅ | Built-in policy check (`sbx policy check network` / `http`) | Read-only check evaluated by the same daemon authorizer that enforces live sandbox traffic | Backs and verifies control-plane `CheckPolicy` previews (`WCP-007`) |
| ✅ | Built-in allow/block audit log (`sbx policy log --json`) | Reports allowed and blocked destinations, matching rule, proxy type, and request counts per sandbox | Feeds passive network audit logs in a retention store separate from work backups (`WCP-007`) |
| — | Interactive network approval prompts (`sbx policy approval`) | Blocks requests and waits for manual `ls`, `inspect`, and `respond` approvals | Unused; the control plane defaults to passive allow/deny enforcement and logging (`WCP-007`) |

<a id="4-upstream-proxy-and-tls-settings"></a>

## 4. Upstream proxy and TLS settings

Host-daemon settings managed through `sbx settings`.

| Use | Capability | What `sbx` provides | How the workstation uses it |
| :-: | --- | --- | --- |
| ✅ | Post-quantum TLS (`tls.postQuantumKeyExchange`) | Offers ML-KEM post-quantum key exchange on outbound TLS (enabled by default) | Keep default enabled |
| — | Upstream proxy and `no_proxy` (`proxy.*`, `no_proxy.*`) | Chains `sandboxd` and sandboxes behind an enterprise HTTP proxy | Unused on local Mac mini and Minisforum sandbox hosts |
| — | Integrated proxy authentication (`proxy.integratedAuth`) | Enterprise NTLM and Kerberos upstream proxy authentication | Unused |
| — | Cloud SSH direct dial (`proxy.sshDirect`) | Dials the Docker cloud SSH gateway directly instead of through an upstream proxy | Unused; workstation runs local sandboxes |
| — | Negative-serial TLS certificates (`tls.allowNegativeSerial`) | Relaxes TLS certificate serial validation | Keep disabled |

<a id="5-documented-limitations-and-boundaries"></a>

## 5. Documented limitations and boundaries

1. **Shared-IP hostname limitation:** Per `sbx policy --help`, host-level rules match the hostname a connection names (TLS SNI or HTTP `Host`). On connections the proxy does not decrypt with an HTTP rule, a denied domain that shares an IP address with an allowed domain can remain reachable through that shared IP, cleartext HTTP checks only the first request's `Host` on a connection, and an IP-only connection is allowed if any hostname resolved to that IP is allowed.
2. **Kit creation boundary:** Per Docker's kit capability reference, `sbx kit add` refuses host-level `deny` rules, `credential@1`, `long-running@1`, `port@1`, `resources@1`, `volume@1`, and generated `lifecycle@1` files; the workstation control plane treats all kit changes uniformly as requiring sandbox replacement (`WCP-007`).
3. **Host-side management boundary:** Rule compilation, seven-level precedence enforcement, TTL expiration, live kit-edit rejection, and separate retention storage belong to the workstation control plane rather than a custom packet-inspection proxy (`WCP-007`).
