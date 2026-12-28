# Upstream provenance

P4 CLI Proxy API (P4 CPA) starts its independent release line at **1.0.0**.
The web panel, manager service, and proxy core share that product version.
Dependency, protocol, database-schema, and provider-model versions retain their
original meanings and are not reset.

## Imported baseline

| Component | Original project | Imported release | Source commit |
| --- | --- | --- | --- |
| Proxy core (`cpa/`) | [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI) | v8.0.11 | e2bff0107bb307337aaa19018ccddd55f64253d5 |
| Manager (`manager/`) | [CPA Manager Plus](https://github.com/seakee/CPA-Manager-Plus) | v1.14.2 | 05ebb7f275dbe575211cb886436d4b99936c1cd9 |

The imported sources and Git subtree history remain available for attribution,
reference, and deliberate future integration. Their release numbers are provenance,
not P4 CPA product versions. The `cpa-upstream` and `manager-upstream` remotes and
`scripts/sync-upstream.sh` are optional maintenance tools, not release authorities.

## P4 CPA 1.0.1 integration

Version **1.0.1** integrates CLIProxyAPI **v8.0.32**
(`911f49cbd49f4fe2516979754a7488a3fd14fe64`) and CPA Manager Plus **v1.14.7**
(`64ce94e6aa1af691555429a3211e67c59c0480ad`). The original import baselines above
remain the historical provenance. Use these new source commits as the comparison
base for the next upstream integration.

This update includes credential refresh and cooldown concurrency fixes, Claude
MCP tool handling and prompt-cache fixes, config reload/write concurrency guards,
quota reset reconciliation, retained usage-history checks, corrected cache-token
accounting, and background refresh improvements. P4's reset-first routing,
extra-usage controls, HTTP-default Codex transport, branding, settings layout,
and disabled upstream update polling remain in place. The unused historical
`cpa/assets/aiberm.png` asset is retained.

Before deployment, take a consistent backup of the persistent database and archives.
Manager automatically corrects eligible historical accounting on restart, which
can change usage and cost rollups. Validate this against a database copy without
starting a second stack against the shared provider accounts. The new latency
covering index uses deferred offline maintenance on existing non-empty databases;
its absence postpones the performance benefit but does not block correctness
fixes or startup. Follow the stopped-service maintenance procedure in
[hosting.md](hosting.md). No database maintenance runs as part of source integration.

## P4 CPA 1.0.2 integration

Version **1.0.2** integrates CLIProxyAPI **v8.0.67**
(`8bba7a77c6bcbfd993516d26606bfecaa4ff49d0`) and CPA Manager Plus **v1.14.10**
(`a67ed8834a914ab24c36d2490fa6bb6d4166724c`). Use these source commits as the
comparison base for the next upstream integration.

This update includes request-log path traversal and log-injection fixes, bounded
zstd request-log decompression, unauthenticated body descriptor limits, credential
header stripping on cross-origin plugin redirects, Claude Fable 5.2 handling,
Codex SIWC credential renewal fixes, per-API-key connection pools, stream truncation
detection, structured usage capture, and watcher protection against credential loss
during incomplete writes. Upstream proxy JSON handling moved from gjson/sjson to
moego. Manager adds quota and usage-history scoping fixes, pinned credentials, the
read-only v8 API-key group view, and dependency security patches.

P4's reset-first routing, extra-usage controls, subscription quota blocks, redacted
WebSocket URLs in logs, HTTP-default Codex transport, branding, and disabled update
polling remain in place. CLIProxyAPI now keeps a local bbolt key-value store at
`<auth-dir>/kv.db` by default, inside the persisted auths directory, and compresses
downstream responses only when a client requests zstd or gzip. Take the usual cold
backup before deployment.

## P4 CPA 1.0.3 integration

Version **1.0.3** integrates CLIProxyAPI **v8.0.77**
(`a5e8f69e56309e1ef6d6872e667da81fdfbce2ce`). CPA Manager Plus has no release after
**v1.14.10** (`a67ed8834a914ab24c36d2490fa6bb6d4166724c`), so the manager baseline is
unchanged. Use these source commits as the comparison base for the next upstream
integration.

This update includes GPT-6.2 and Gemini 4 model entries, path, regex, role and user
text targets for payload replace rules, payload rules enforced as the final request
barrier, Retry-After and RetryInfo handling for Codex and Gemini cooldowns, terminal
handling of expired Claude refresh tokens, backoff for rejected refresh recovery,
PDF, audio and tool-result media translation fixes, zero-output stream failures before
response commit, an opt-in `server.shutdown-timeout` for draining requests, and the
Muse Code relay. Upstream proxy code now uses moego JSON and regexp packages.

P4's reset-first routing, extra-usage controls, subscription quota blocks, branding,
HTTP-default Codex transport, and disabled update polling remain in place. Two
upstream tests fail on the pristine v8.0.77 source as well as here:
`TestModelsWithClientVersionReturnsCodexCatalog` and the timing-sensitive
`internal/wstunnel` hub tests. No database maintenance is required.

P4 CPA 1.0.3 also adds an average output tokens-per-second measure to the Usage
Analytics model summary, model table and model detail. It divides total output
tokens by total request latency over successful requests that report both, so it
is the latency-weighted mean of the per-request TPS shown in realtime monitoring.
The manager computes it from retained raw usage events only when the Models tab
requests `model_throughput`.

## P4 CPA 1.0.4 integration

Version **1.0.4** keeps CLIProxyAPI at **v8.0.77**, which is still its latest release.
From CPA Manager Plus `main` after **v1.14.10** it takes two security fixes:
Go **1.26.11** for GO-2026-6859, a `net/http` standard-library vulnerability, and the
npm audit dependency overrides. The proxy builder moves to Go 1.26.11 as well,
because the same standard library is compiled into it. The other unreleased
upstream manager commits only change docs, sponsor links and the docs site.

P4 CPA 1.0.4 shows Claude limit resets in the account Quota tab. Anthropic documents
the feature, but not its API. The manager reads the `cedar_ember` block from
`/api/oauth/usage?cedar_ember=1&skip_spend=1`, the request Claude Code sends. It counts
a grant only when it has resets left, is not paused, and is inside its start and end
window. Because the endpoint is rate limited harder than plain usage, the manager
fetches it in a separate request at most once an hour per credential, backs off on
429 and errors, and never lets it affect the quota windows. Resets are redeemed on
claude.ai; the manager does not spend them.

## P4 CPA 1.0.5

Version **1.0.5** keeps the 1.0.4 upstream baselines. It detects the Claude Ultra
plan (formerly Max 20x) from the profile's `default_claude_max_20x` rate-limit tier,
shows the Codex-style limit-reset counter on Claude rows in the account list, and
keeps `https` (and P4 Code on the shared port) serving during backups: only the
proxy and manager stop briefly while the data is cloned, and compression runs after
they restart.

## P4 CPA 1.0.6 integration

Version **1.0.6** integrates CLIProxyAPI **v8.1.18**
(`4b6f627dd4bd86c76248fd5f3e1fbbc01545bdc2`) and CPA Manager Plus **v1.14.11**
(`25742824a612662c358db3ec440897d7037f158c`). Use these source commits as the
comparison base for the next upstream integration.

Squash merges do not keep upstream parents, so `git subtree pull` picks a stale
merge base and reports hundreds of false conflicts. Merge against the recorded
source commit instead: build trees that replace the prefix with the old and new
upstream commits, then run `git merge-tree --merge-base=<old> HEAD <new>`.

The proxy update adds the GitHub Copilot provider, per-model
`session-affinity-rebind-on-models`, a v8 endpoint that releases session-affinity
bindings, configurable Claude cloak entrypoint and OAuth scope, Codex session
instruction management, atomic auth file writes, gzip request bodies on Claude
routes, auto-disable of Claude credentials whose refresh reports `account_on_hold`,
and a large set of credential cooldown, stream cancellation and Antigravity fixes.
Upstream now rejects Antigravity login emails that are not plain addresses instead
of hashing them into a filename, which replaces the P4 hashing fix. The manager
update hardens Codex cooldown recovery and reset-credit consumption, bills Codex
Fast from the proxy's `effective_service_tier`, and drops the bundled VitePress docs
site, so `manager/apps/docs/` is gone.

P4's reset-first routing (including rebinding to an account with an earlier weekly
reset, now marked as a cross-account move), extra-usage controls, subscription quota
blocks, cookie redaction in logs, branding, HTTP-default Codex transport and disabled
update polling remain in place. Existing configuration keys are unchanged. No
database maintenance is required.

## P4 CPA 1.0.7 integration

The next comparison bases are CLIProxyAPI **v8.1.39**
(`3fd0027da3ff6dd85e2f8d9e5d07a7c0e0908789`) and CPA Manager Plus **v1.14.14**
(`ef83c0815203a9d595dbf0537bab6361458ec832`). Manager stays on the stable
1.x line. The P4 CPA product version is **1.0.7**.

The proxy shares credential and model rules through its SDK, adds Claude 5.6
support and improves refresh backoff and Codex WebSocket fallback. P4 keeps
reset-first routing, subscription limits and extra-usage controls, HTTP by
default for Codex, model filtering and log redaction. The config checker now
accepts all three reset-first aliases.

Keep Antigravity Unified OAuth credentials out of the source tree on future
imports. P4 reads `ANTIGRAVITY_UNIFIED_CLIENT_ID` and
`ANTIGRAVITY_UNIFIED_CLIENT_SECRET` at runtime and defaults to consumer PKCE
for new logins unless both are set.

Manager adds explicit management key replacement, request body limits, collector
retries and pricing coverage diagnostics. P4 branding, model throughput and
disabled release polling remain in place. Both services build with Go 1.26.12.
Take the usual cold backup before deployment. No manual migration is required.
The optional hourly usage repair is separate from startup.

## Independent releases

P4 CPA no longer displays upstream release links, latest-version badges, or update
notifications. The upstream update page redirects to System Info. Automatic manager
release polling is disabled in our image and Compose configuration. Update-library
source remains for historical reference; there is no P4 CPA update feed configured.

Set the same product version in `docker-compose.yml`, the manager workspace package
versions and lockfile, and Dockerfile version defaults for future releases. The web
build uses the explicit `VERSION` input or its package version, never upstream Git tags.
Build source commit identifiers continue to identify imported code where appropriate;
they are not rewritten as fabricated product commits.

Update through reviewed P4 CPA source and rebuild our images. Do not install upstream
release packages over this fork. Any future upstream integration is a deliberate
source change followed by compatibility checks and a P4 CPA release.

## Attribution and compatibility

Original MIT licenses and copyright notices remain in `cpa/LICENSE`,
`manager/LICENSE`, and [NOTICE](../NOTICE). Use [hosting.md](hosting.md) for this
stack's operations.

Go module paths, API headers, storage identifiers, environment variable names and
Compose service names retain compatibility. They are not user-facing product names.
