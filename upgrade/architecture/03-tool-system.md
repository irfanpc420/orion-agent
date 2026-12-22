# 03 · How a provider gets the right tool

**Decision.** Show one compact typed entry on a cold task. It names capabilities and describes the common first actions. Let the provider choose the operation, supply arguments and optionally request the next precise schema in that same decision. Execute the validated first operation now. Attach the requested schema to the next call only if one is needed. Offer full schemas selectively on an explicitly continued session. Never scan the owner's prose to pick a bundle.

## Measurements at U

[Baseline and path aliases](01-current-state.md). CT means the local estimator in `internal/model/types.go:430–490`. Counts below measure a reconstructed static fixture. They are estimates of tokens, **not** provider usage. Native adapters, role lists, runtime extensions, history and system content change the actual cost. No live latency or accuracy gain is assumed.

|Offering|Description CT|Wire bytes|Wire CT|
|---|---:|---:|---:|
| Full | 6480 | 54079 | 16353 |
| All except discovery | 5991 | 51699 | 15770 |
| Core | 1215 | 9338 | 2819 |
| Core + browser | 1587 | 12055 | 3670 |
| Menu | 194 | 1269 | 414 |
| web | 835 | 6179 | 1914 |
| device | 1789 | 14483 | 4290 |
| files | 629 | 5930 | 1947 |
| compute | 531 | 4618 | 1468 |
| places | 870 | 6770 | 2204 |
| schedule | 1094 | 8226 | 2471 |
| plan | 877 | 7949 | 2574 |
| delegate | 763 | 6207 | 1779 |
| create | 349 | 2757 | 848 |
| browser | 566 | 3986 | 1265 |
| screenshot | 640 | 4674 | 1354 |
| screenshot ground | 921 | 6976 | 1974 |
| browser screenshot | 1012 | 7391 | 2205 |
| input | 822 | 6933 | 2171 |
| web_search | 285 | 1985 | 633 |

Full includes search. Core is the 11-name map. Core + browser is the current deferred strategy after a successful reveal. Every row after Menu includes Menu plus the listed bundle or sticky names. Descriptions include sorted name, colon, space and actual description separated by LF. For Menu use its description alone. The JSON array includes schema overhead. These columns must never be summed.

**Interpretation.** An ordinary chat saves an estimated 2,405 schema CT versus Core under these fixtures. A two-decision cold browser interaction would send 2,819 + 3,670 = 6,489 CT under search then core-plus-browser, compared with 414 + 1,265 = 1,679 CT for first observation then sticky browser. That difference excludes search results, tool observations, optional repairs and common context. A first operation that already solves the task uses no second decision. For a task requiring the full device bundle, 4,290 is worse than Core alone. Use individual device tools. For repeated browsing, two sticky calls cost 2,530 CT. Keeping a sticky browser on unrelated chat would waste 851 CT per call.

### Reproduction without runtime changes

Read T/tool_search_test.go:20 onward for the fullTestRegistry shape, T/defer_grep_test.go:83–106 for the wire wrapper and T/registry.go:297–315 for sorted order. Reconstruct Name, Description and Definition.Parameters from each receiver below. Select non-full branches, both cron variants, sorted T/location.go:1424 categories, no appended role names per T/subagent.go:585, and the exact catalog intro plus sorted purpose entries from T/tool_search.go:265–359. Expand the string-schema helper at T/browser.go:268. Use compact UTF-8 JSON in array order, type then function, name then description then parameters, sorted map keys, Go HTML escaping, integral floats as integers. Menu goes first. Digest of full reconstructed wire is `18dba8a6e365bfc5c6adab420f2f7992833544451c770875af4440d6bb4665ec`. Core is `5a6a02012958585c22443fab891acd293d9314677bbee6f38ab4b30aad53818e`.

Count Unicode letter/decimal runs. With at most two distinct characters charge ceiling(length/4), otherwise one up to length 12 and ceiling(2×length/3) above. Charge each other non-space rune one. A reconstruction with F descriptions yielded 2,913 core CT, matching [the earlier test log](https://github.com/irfan420x/orion-agent/actions/runs/50920826985/job/157188839586). That check supports the method. U binary equality is **UNVERIFIED**. Have Vega compare the serialized byte digests and actual provider input deltas before rollout.

This is the exact proposed **measurement fixture**, a protocol example, not executable code. The menu index alone contributes 134 CT. New composite actions in it require adapters in migration. Do not advertise unavailable operations. Actual catalogs must omit disabled capabilities or mark availability in a separate trusted capability vector.

```json
[{"type":"function","function":{"name":"begin","description":"Choose a supported first action or prepare one named capability. Search public sources, forecast a place and date, observe the bound tab or seat, capture with consent, read a scoped file, or play requested media. No action for conversation. Missing scope requires clarification.\nweb: web_search web_fetch browser\ndevice: screenshot ground input launch process_list\nfiles: file_read file_list file_edit file_write grep glob\ncompute: calculator datetime shell_exec code_exec self_setup\nplaces: geocode reverse_geocode place_search place_nearby route\nschedule: cron_schedule cron_once cron_list cron_cancel cron_enable\nplan: ask_user_question enter_plan_mode exit_plan_mode task_create task_get task_list task_update todo_write\ndelegate: skill subagent_spawn subagent_list subagent_result subagent_stop\ncreate: image_generate text_to_speech","parameters":{"type":"object","properties":{"op":{"type":"string","enum":["search","forecast","observe_tab","observe_seat","capture","read_file","play_media","prepare"]},"subject":{"type":"string"},"date":{"type":"string"},"target":{"type":"string"},"capability":{"type":"string"},"locale":{"type":"string"}},"required":["op"],"additionalProperties":false}}}]
```

### Selection, reveal and cache

1. Build the signed-in owner's capability snapshot from registry version, installed drivers, policy, surface and model format. Sort stable names. Do not leak presence of private sites, titles or content. Menu text is curated, reviewed and versioned. Tool descriptions are semantic documentation, never example lists of Bengali spellings.
2. Provider chooses no action or a typed operation. Search takes subject, forecast takes normalized place and date, read_file takes a scoped path handle, observe_tab takes a bound target, observe_seat or capture takes the consented seat, play_media takes a provider-selected request and player scope. Locale is for output. Reject fields outside each operation's allowlist, missing scope, invented handles, arbitrary nested arguments, and ambiguity. Apply all underlying gates independently. A composite never grants permission.
3. A provider requesting capture and naming ground as the next capability gets capture evidence and the ground definition on the next normal step. No tool_search exchange. For an unfamiliar operation, prepare requires an exact capability ID and may return a safe readiness observation with that schema. No generic execution by name. If nothing useful is observable, pay one schema-only turn and measure it as a miss. Do not pretend all round trips disappear.
4. Proposed per-request wire target ≤2,300 CT including Menu. Use requested operations in dependency order then one recent successful schema if it fits. A larger bundle splits at operation boundaries. Never truncate a schema. Change the model-visible version if projection changes. On insufficient space return a typed constraint and let the provider choose a smaller plan. Budget gate accounts for actual serialization.
5. Keep one successful operation sticky within a task. Across tasks carry it only for explicit continuation of the same session, with a proposed ten-minute idle expiry. Clear on owner, policy, profile, model format, capability version, scope or session change. A grant never travels with it. Stable menu first, volatile definitions after, dynamic observations last. Some providers serialize tools ahead of all text. Measure actual common prefix per adapter.
6. Test the full, deferred, bundle and sticky variants on identical prompts with cold and warm state. A provider that cannot handle a small menu may get a provider-selected full bundle if it fits and passes the same eval. Extra model steps can erase schema savings. Select by all-in cost per verified task, unsafe calls, missed tasks and delay.

## Contract and invocation

One authoritative manifest per version has a unique snake_case verb/object or established compatibility name, concise purpose, exclusion, required inputs with units, output evidence, risk, OS capabilities, timeout, size bound, resource keys, retry class, allowed origins and verifier. Keep canonical schema independent of native transport. Reject duplicate keys, unknown properties, unbounded arrays, unexpected URL schemes, out-of-range numbers and mismatched units. Resolve untrusted references only through a task resource table. Bind all defaulted arguments before showing approval.

A good short description for the proposed observe_tab operation is “Read the current document of the bound live tab. Returns origin and document evidence. Cannot establish login from cookies.” The safety contract remains in Go even if wording changes.

A result carries task, action, attempt, effect (read, no-effect, mutation or unknown), dispatch stage, proof status, timestamp, target generation, compact values with units, evidence IDs, continuation handle and a safe next constraint. Separate machine-only proof from a bounded untrusted excerpt. Treat a successful process exit as acknowledgement. Never let returned text create an approval, memory rule or executable plan.

|Result code|Allowed recovery|
|---|---|
|invalid_arguments, unknown_capability|One schema-grounded correction|
|permission_required, denied, sensitive|Wait for an exact grant or stop. No alias retry|
|missing_capability, empty_observation|Try another preapproved sensor for the same predicate|
|stale_target, wrong_origin, conflict|Discard old references, reobserve and reauthorize if scope changes|
|transient_read, throttled|Bounded retry within remaining time and cost|
|effect_unknown, timeout_after_dispatch|Reconcile, never repeat blindly|
|verification_failed, insufficient_evidence|Return mismatch or unknown. Provider may revise the plan within scope|

Proposed laptop defaults are at most two independent reads, one seat writer, no nested child workers. Batch dependencies are explicit action IDs. Reject cycles. Record responses by original call ID in order even when parallel reads finish out of order. Never parallelize shared-tab actions, dependent writes or approvals. Acquire resource leases in canonical order. Release before waiting on the owner, then recheck freshness. Initial deadlines are 10 seconds for local observation and 30 seconds for remote reads, bounded by task deadline. Cancel descendants and close pipes on timeout. Mark partially dispatched effects unknown.

Use the same action ID for reconciliation, a new attempt ID for each safe retry. Gate at proposal and again at dispatch. The action digest includes version, resource generation, canonical arguments and principal. Policy denies outrank approval. Batch only homogeneous low-risk operations, show count and scope. High-impact writes and account changes need individual approval. For sandbox and egress decisions see chapter 07.

## Proof by family

|Family|Minimum observation for success|Failure branch|
|---|---|---|
|Public search, fetch, weather|Fresh cited source, matching object, units, date and location|Alternate approved source or unknown. Public fetch never proves current tab|
|File read, write, edit|Scoped handle and expected version, atomic replace then reopen and compare size and content digest|Conflict stops. Never overwrite a changed file|
|Shell or code|Authorized execution identity, exit and independent requested postcondition|Bound output and resources. No unsandboxed fallback on error|
|Browser|Profile, target, origin, account, new document and exact field|Resample same target or ask on ambiguity|
|Window and input|Correct seat, app, focus, target and observed change|Empty census triggers next supported oracle, never blind input|
|Media|Correct track, advancing position, unpaused player and output state|Separate playback evidence from audibility|
|Schedule, goal, memory|Read back committed ID, revision, scope and next occurrence where applicable|Cancel duplicate proposal, return prior revision|
|Image, speech, transfer|Readable intended artifact and distinct delivery receipt|Local generation alone cannot prove delivery|
|Child, skill, extension|Scoped structured receipt, independently checked by parent|Untrusted prose is data. Parent owns final claim|

MCP adapters use namespaced IDs, pinned schema digest, reviewed summaries and an owner-authorized process or endpoint. Any schema change suspends grants. Load a skill through an explicit typed call, provide only its bounded body as advisory data, charge its context and validate every proposed operation normally. A child receives a minimal brief, subset of capabilities, separate context, shared ledger and expiry. It cannot grant itself permissions or contact the owner. Defer delegation unless independence and budget justify it.

## Description and wire evidence per name

Each single wire number includes its own array brackets. Use group serialization for totals. T = internal/tools/.

|Name|Description method|Body CT|Single-tool wire CT|
|---|---|---:|---:|
| ask_user_question | T/ask_user_question.go:131 | 186 | 429 |
| browser | T/browser.go:264 | 370 | 852 |
| calculator | T/misc.go:41 | 37 | 141 |
| code_exec | T/code_exec.go:138 | 50 | 295 |
| cron_cancel | T/cron.go:2255 | 111 | 221 |
| cron_enable | T/cron.go:2403 | 105 | 219 |
| cron_list | T/cron.go:2139 | 170 | 227 |
| cron_once | T/cron.go:1744 | 244 | 685 |
| cron_schedule | T/cron.go:1744 | 250 | 710 |
| datetime | T/misc.go:437 | 25 | 181 |
| enter_plan_mode | T/plan_mode.go:482 | 105 | 420 |
| exit_plan_mode | T/plan_mode.go:969 | 62 | 121 |
| file_edit | T/files.go:1212 | 40 | 204 |
| file_list | T/files.go:1391 | 34 | 126 |
| file_read | T/files.go:828 | 62 | 248 |
| file_write | T/files.go:1096 | 46 | 167 |
| geocode | T/location.go:1055 | 92 | 226 |
| glob | T/search.go:688 | 138 | 325 |
| grep | T/search.go:131 | 95 | 469 |
| ground | T/ground.go:1523 | 279 | 621 |
| image_generate | T/image_generate.go:148 | 67 | 205 |
| input | T/input.go:599 | 626 | 1758 |
| launch | T/launch.go:710 | 215 | 487 |
| place_nearby | T/location.go:1723 | 228 | 597 |
| place_search | T/location.go:1240 | 110 | 413 |
| process_list | T/misc.go:490 | 19 | 74 |
| reverse_geocode | T/location.go:1316 | 58 | 188 |
| route | T/location.go:1957 | 172 | 371 |
| screenshot | T/screenshot.go:464 | 444 | 941 |
| self_setup | T/selfsetup.go:377 | 171 | 268 |
| shell_exec | T/shell.go:1143 | 38 | 174 |
| skill | T/skill.go:84 | 149 | 353 |
| subagent_list | T/subagent.go:298 | 46 | 101 |
| subagent_result | T/subagent.go:368 | 85 | 186 |
| subagent_spawn | T/subagent.go:172 | 239 | 597 |
| subagent_stop | T/subagent.go:539 | 32 | 133 |
| task_create | T/planning.go:840 | 64 | 253 |
| task_get | T/planning.go:971 | 29 | 135 |
| task_list | T/planning.go:1041 | 69 | 227 |
| task_update | T/planning.go:1150 | 34 | 247 |
| text_to_speech | T/text_to_speech.go:219 | 78 | 231 |
| todo_write | T/planning.go:729 | 96 | 336 |
| tool_search | T/tool_search.go:344 | 485 | 584 |
| web_fetch | T/web.go:921 | 174 | 431 |
| web_search | T/web.go:1211 | 87 | 220 |
