# 01 · Verified migration anchors

Source tree [U = 834f8e43cdaccb8767c665e3afba4c81d20782e8](https://github.com/irfan420x/orion-agent/tree/834f8e43cdaccb8767c665e3afba4c81d20782e8), captured at commit time 22 Dec 13:47:49 Singapore. References are repository-relative at U. C = `internal/core/`, T = `internal/tools/`, M = `internal/messaging/`. [Fork F](https://github.com/irfanpc420/orion-agent/tree/ba4eb93a7091f0db8f6e882e4e88ecd297f78304) has the older runtime from a0c7578. Do not apply U line numbers to F. See the [first audit](../audit/README.md), [second](../audit/2026-12-22/README.md), [prior workload reports](../audit/ACCEPTANCE.md), [failure table](../audit/2026-12-22/CI.md) and [previous plan](../audit/2026-12-22/PLAN.md). Their format, task, budget, browser and Telegram findings are dated. The owner correction supersedes their language routing assumptions.

## Census

Read all regular entries of git archive U, group by exact parent directory and suffix. Count physical lines with splitlines including comments and blanks, independent of build tags. 1,720 entries, 386 non-test Go files / 186,831 lines including utilities, 1,204 Go test files / 226,468 lines. 5,546 declarations matching `^func Test\w*\(` in Go text. No inference from declaration count to execution. Directory rows cover all production Go directories. The repository root adds 14 test-only files including `ci_workflow_test.go` and `readme_counts_test.go`.

|Directory evidence|Non-test Go|Lines|Test files|Responsibility|
|---|---:|---:|---:|---|
| `cmd/orion/` | 14 | 4341 | 48 | Owner CLI, access and rendering |
| `cmd/oriond/` | 4 | 3095 | 27 | Daemon, gateways, schedules |
| `internal/accessmode/` | 1 | 56 | 1 | Access policies |
| `internal/app/` | 13 | 9527 | 79 | Composition, per-chat agents, roles and child wiring |
| `internal/backup/` | 1 | 823 | 5 | Archive and recovery |
| `internal/browserargs/` | 3 | 938 | 15 | Shared browser argument types |
| `internal/budget/` | 1 | 1112 | 10 | Usage limits |
| `internal/config/` | 1 | 3178 | 44 | Settings and validation |
| `internal/controlui/` | 1 | 556 | 2 | Control UI code, outside target |
| `internal/core/` | 71 | 21521 | 230 | Turn loop, context, deferral and journal |
| `internal/cost/` | 2 | 685 | 6 | Cost calculation |
| `internal/coststats/` | 1 | 578 | 2 | Usage summaries |
| `internal/debug/` | 1 | 264 | 2 | Diagnostics |
| `internal/egress/` | 2 | 335 | 3 | Outbound trust controls |
| `internal/errlog/` | 1 | 482 | 5 | Error records |
| `internal/failstats/` | 1 | 702 | 5 | Failure statistics |
| `internal/filelock/` | 1 | 174 | 2 | Process locks |
| `internal/hooks/` | 1 | 833 | 3 | Lifecycle hooks |
| `internal/inbox/` | 1 | 423 | 3 | Queued messages |
| `internal/launchargs/` | 1 | 281 | 3 | Launch arguments |
| `internal/mcp/` | 5 | 1893 | 5 | External protocol client |
| `internal/memory/` | 14 | 7881 | 24 | Facts, retrieval and migration |
| `internal/messaging/` | 37 | 18173 | 111 | Gateways, stream, approval, voice |
| `internal/model/` | 26 | 7133 | 53 | Provider, stream, usage and fallback |
| `internal/origin/` | 1 | 369 | 3 | Origin handling |
| `internal/permissions/` | 8 | 4352 | 55 | Tool classification, rules and approval |
| `internal/review/` | 6 | 3610 | 18 | Review engine |
| `internal/roles/` | 2 | 586 | 5 | Role definitions |
| `internal/room/` | 3 | 1122 | 7 | Room orchestration, deferred |
| `internal/runs/` | 1 | 359 | 2 | Run records |
| `internal/sandbox/` | 2 | 1858 | 9 | Process containment |
| `internal/sandbox/cmd/launcher/` | 1 | 61 | 1 | Sandbox helper |
| `internal/security/` | 12 | 27366 | 48 | Scanning and protective filters |
| `internal/selfheal/` | 1 | 623 | 3 | Recovery logic |
| `internal/session/` | 1 | 1185 | 9 | Transcript and lock |
| `internal/skills/` | 3 | 4257 | 19 | Skill loading and defaults |
| `internal/subagent/` | 4 | 2309 | 16 | Child work and persistence |
| `internal/taskid/` | 1 | 119 | 0 | Task identity |
| `internal/tools/` | 133 | 51113 | 304 | Registry, drivers and tool implementations |
| `internal/version/` | 1 | 82 | 1 | Build identity |
| `tools/deploymanifest/` | 1 | 1189 | 1 | Release manifest |
| `tools/testinventory/` | 1 | 1287 | 1 | Test event inventory |

## The current path through U

1. M/telegram_stream.go:299 PollStream, M/debounce.go, M/inbox_queue.go and M/callback_router.go lead into cmd/oriond/main.go:1465–1577 and internal/app/chats.go:565–639,1470. CLI entry is cmd/orion/main.go and cmd/orion/cli_turn_render.go:23. Scheduled jobs also have cmd/oriond/watcher.go:83. internal/taskid/taskid.go:18–111 defines, rebinds and stamps identities. C/taskidentity.go:21–43 wraps context. Do not assume every background leg has an identity.
2. C/agent.go:445–603 enters the loop and begins budget tracking. Weather classification at 705 influences both recall lanes at 905–928. C/agent_history.go and C/compact.go manage history. internal/memory/file_store.go:270–422 stores messages and facts. internal/memory/pipeline.go:84–176 has heuristic candidates, internal/memory/gate.go:46–90 filters, internal/memory/bm25.go provides ranking. Coexisting old and typed recall need one shared cap. Natural-language memory triggers belong in the migration too.
3. C/agent.go:945–1086 preselects tools, C/skills.go:231–276 assembles definitions, C/agent.go:1571,1654–1656 sends a streaming or nonstreaming request. internal/model/provider.go and types.go sit above openai.go, anthropic.go and ollama.go in that package. internal/model/freepool.go, failover.go, fallback.go and sidecall.go give multiple places to retry. The actual selected provider, plan and laptop settings are UNVERIFIED.
4. C/agent.go:1759,2027 can replace provider choices. C/parallel_tools.go:140 schedules a batch, C/agent_tools.go:241 calls internal/permissions/gate.go:1709, T/registry.go:188,316,338 handles registration, definitions and execution. C/tooljournal.go records operations. internal/permissions/gate_browsergrant647.go:113–156 now accepts task identity and consumes expiring grants. internal/security/scanner.go, internal/egress/trusted.go, internal/sandbox/sandbox.go and seccomp.go are separate controls. Presence does not prove containment.
5. T/browser_session.go:201,1051–1090 handles session and BiDi. T/browser_tabhold875.go:51 prefers a unique matching origin but can still choose the first context on ambiguity. T/cdp.go:421,523 is transport, T/browser_profile565.go manages profile concerns. T/browser_verify650.go, browser_verify862.go and browser_penddate867.go cover assertions and pending-date handling. T/ground.go, input.go, screenshot.go, sensitive_union.go, ground_atspi.py, ground_kwin.py and portal_screenshot.py separate observation from input incompletely at the package level. Actual logged-in control is UNVERIFIED.
6. C/agent.go:713–815 folds usage and emits completion. C/taskbudget860.go:143–207,312–337 has idempotent accounting but main and vision use Record after use. C/sidecall.go:131–145 reserves message text, reconciles an aggregate. C/agent_state.go:247 includes outstanding estimates. These are different views, summing them double charges. M/turn_message863.go:1–22,68–176 now shares a message between progress and final, still describes fresh sends, cards and files. M/telegram_send.go and M/render.go remain delivery seams. A one-message guarantee is UNVERIFIED.

## Counted steering and conflicting ownership

In production C/*.go, count anchored function declarations after optional receiver by identifier. **19** ending in Intent plus digits, **12** starting preReveal, **2** starting rewrite. This metric excludes other spellings. It counts functions, not phrases or independent goals.

|Path under C|Pre-reveal and related logic|
|---|---|
|acctsteer654.go, stepwaste379.go, computeruse561.go|Account, browser, computer use|
|appinput588.go, applaunch582.go, bright894.go, dlopen865.go|Typing, launch, brightness, folder|
|mediaplay580.go, mediacontrol581.go, winstate587.go, winclose585.go|Play, control, window state, close|
|weather663.go|Weather, multi-intent check and rewrite|
|shot549.go, mediachain583.go|Screenshot arming and media rewrite outside that list of twelve|
|browserchaindet427.go, browserchaindet429.go, browserchainforce404.go, detfinal459.go|Five intent declarations affecting chains and finality|

T/tool_search.go:58–115,142–207,315–359 has 11 core names, up to 5 results, a generated deferred catalog and word search. C/deferral.go:38–121 retains up to 10 recent reveals. T/*.go contains 44 Description methods, with T/cron.go:1737–1751 providing two named variants. Running registry membership depends on setup. Registration, visibility and permission are three different sets.

**Disposition.** The steering predicates and provider currently share routing responsibility. Remove language rewrites in stages. Collapse dual accounting only after reconciliation. M/discord.go, internal/room/engine.go and internal/controlui/controlui.go are outside target scope. Their presence does not prove they run. No function is certified dead from a filename. Require call-site, registration, build-tag and coverage checks before deletion.

## Executed evidence

[U workflow 50984206853](https://github.com/irfan420x/orion-agent/actions/runs/50984206853) from `.github/workflows/ci.yml`. Build 157399231215, format 157399231270 and vet 157399230776 passed. [Ordinary test job](https://github.com/irfan420x/orion-agent/actions/runs/50984206853/job/157399231197) gave 5,456 pass / 18 fail / 64 skipped top-level and 3,057 / 1 / 0 subtests. [Scanner](https://github.com/irfan420x/orion-agent/actions/runs/50984206853/job/157399231646) failed with GO-2026-7052, 7051, 7049, 7039, 7038 and 7037. [Race-enabled job 157399232071](https://github.com/irfan420x/orion-agent/actions/runs/50984206853/job/157399232071) later finished with 5,455 pass, 19 fail and 64 skipped top-level. These are Actions results. No local Go toolchain run, laptop test, deployment or claim about unobserved skipped tests. Compare named failures in the evaluation chapter, never just totals.
