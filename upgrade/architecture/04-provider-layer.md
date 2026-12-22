# 04 · Provider attempts, cache and money

### Interface

At [U](01-current-state.md), start from `internal/model/types.go:267`, `provider.go:783–808`, `toolhistory391.go:39,128` in that package. Keep a small port. Capabilities describe supported modalities, tool format, maximum context, stream semantics, cache metadata, usage reliability, cancellation and privacy destination. Prepare returns a validated frozen request, serialized component lengths, estimated input and enforced maximum output. Invoke is exactly **one** transport attempt. Events are text delta, tool fragment, usage observation, finish, refusal or transport error. Finalize yields a single validated answer or proposal plus usage provenance. Transport must not hide retries from the ledger.

|Adapter seam in internal/model|Normalization and conformance test|
|---|---|
|openai.go:106,243–264,545,715,944|Join indexed deltas by choice and call ID, parse string or object arguments once. Test split multibyte text, missing IDs, late usage and incompatible parallel calls|
|anthropic.go:143–157,330,430,724|Map tool_use and tool_result blocks, retain ordering and cache-read/write distinctions. Test mixed images and multiple results in one user block|
|ollama.go:124,174,254|Map object arguments, synthesize stable local correlation only for unambiguous calls. Reject invalid objects. Test absent usage and unavailable local service|
|toolhistory391.go:39,128|Tool-free request uses a clearly delimited data summary. Preserve native paired history on tool-enabled requests|

Stream in memory with byte and nesting bounds. Lock identity on first nonempty call ID. Reject conflicting IDs, duplicate JSON keys, unsupported schema versions, orphan tool results and incomplete finish. A dropped stream authorizes nothing. A usage-only tail can settle an attempt after text completion. Provider retries never replay effects already released by the coordinator.

## Single source of cost

The unit is a **physical model request**. Each row records root task, parent and child scope, logical leg, attempt ID, operation, route, modality, timestamps, reservation, provider request correlation, known input, output, cache read/write, total, provenance and state. Logical purposes are main, selector, extraction, compaction, summary, vision, review, transcription or other side service. Retry and child are dimensions, never extra totals. Non-token speech or monetary fees use separate units with authorization. Include withheld or failed completions if billed. A child's parent gets a reference, not another usage row.

1. Freeze request and choose the stricter of operator limit and task class. Before class is known, keep the first request inside the smallest enabled simple-task ceiling. Apply the provider-declared goal and capability limits to the whole root including that first call. Mixed goals do not stack allowances. Login grace requires an explicit owner decision.
2. Under one ledger transaction calculate exposure = confirmed total + unresolved holds + concurrent reservations. Project the next physical leg as conservative serialized input plus bounded output, image allowance, provider overhead and any indispensable remaining verifier cost. Compare to context capacity independently. Never count cached input twice or subtract it from the owner's all-in target.
3. Require exposure + projection strictly below the ceiling. Reserve by unique attempt before network I/O. Simultaneous siblings see each other's holds. A provider without a reliable hard input bound can only provide a projection. Apply conservative calibration or disable it on strict routes. Never promise a strict hard cap based on a heuristic alone.
4. On completion, settle once. Use provider total when consistent, otherwise the higher defensible known lower bound with discrepancy flagged. Clamp invalid negative fields for arithmetic and mark data suspect. A provider reporting cached input as part of prompt already includes it. Add disjoint cache fields only for adapters that document that split. Use cumulative maxima for repeat cumulative events and add only unique deltas. Keep reasoning tokens inside output if already included.
5. A confirmed pre-send failure releases a hold. A sent request with missing, contradictory or incomplete usage is UNKNOWN, including a crashed or timed-out stream. Retain the conservative hold, expose known subtotal separately, block further unbounded spend and reconcile late authoritative data once. If no reliable bound remains, finish locally. Do not turn an estimate into reported usage or certify an UNKNOWN run. A late overrun disables further attempts and fails acceptance.
6. Sum rows once per root. Compare daily and route limits with the same transaction. Cache hit percentage = total comparable cached input / total comparable input × 100. Missing coverage or zero denominator gives unknown. Do not average percentages. Expose only tokens and cache hit in the final footer. Diagnostics keep missing usage, latency and costs separate.

[Measured fixture](03-tool-system.md) gives a 414 CT menu. The earlier [system reconstruction](../audit/COST.md) is a dated estimate and must be remeasured when instructions change. Neither predicts a provider bill. At U, `internal/core/sidecall.go:131–145` aggregates escalation and `internal/core/taskbudget860.go:312–337` records some calls after completion. Migrate transport accounting in shadow first. Prove a child vision retry cannot appear as both parent side and child total.

## Route policy under unreliable free service

The owner chooses the permitted route set, order, data classes and spend. Within it, the provider can request a stronger reasoning or vision capability. Go checks availability, privacy, authorized cost and declared format. No language regex, hidden model upgrade, automatic funding or sending private screenshots to an alternate. The default path is a single permitted general model. Prefer a local deterministic computation for a provider-selected calculation. A cheap side model earns its place only by lowering measured total cost, with equal proof and end-to-end success.

|Failure|Response|
|---|---|
|400 schema or history incompatibility|Classify structurally. Once, rebuild the smallest compatible paired request. No identical retry. If constraints cannot be expressed, offer only supported reads or finish locally|
|400 context limit|Drop optional context and compact only closed history. Never remove the pending goal or policy|
|Malformed response|One constrained repair with safe validation errors. Never pass through to shell|
|429 or transient capacity|Respect server delay and bounded jitter within task deadline. Open per-route cooldown. Use another already approved route only if evidence, privacy and cost fit|
|402|Stop use of that funded route, preserve work and notify owner. Continue only via independently approved available alternatives|
|Authentication or access denial|Disable failing route pending owner correction. Do not cycle credentials|
|Network loss, partial stream or no usable model|Seal completed evidence locally, state remaining uncertainty, resume from last observation only after explicit continuation|

One retry owner for each physical failure. Put `internal/model/freepool.go`, `fallback.go`, `failover.go` and `sidecall.go` behind that boundary. If language understanding never succeeded, there is no justified automated action. If proof already exists, the user still gets the results.

## Context and cache

Stable per model/profile generation, ordered first where the protocol permits, are format and safety policy, role and personality, compact capability menu and reviewed stable skill index. Then append selected versioned schemas, closed summary, recent complete exchanges, approved relevant facts, active task snapshot, current request and latest evidence in protocol-valid sequence. Original messages keep causal order. Do not hoist tool text into the system role. Keep dates, request IDs, balances, runtime errors and scores out of the stable prefix. Track common serialized prefix length and component boundaries in memory, log only lengths. For provider-managed caching, verify hits through usage.

Proposed simple-turn starting caps in local CT are 1,200 for closed history, 400 for approved facts, 600 for a past summary, 200 for skill index, 800 for new observations and 2,300 for definitions. These are upper bounds, not targets. Leave sections absent on cold chat. Trim duplicate snapshots first, then optional facts and old complete pairs. Summarize only when estimated savings across remaining decisions exceed the charged summary leg and space is still needed. Preserve current user constraints, refusals, evidence IDs, unresolved actions and recent call/result pairs outside the summary. Use a compact typed checkpoint if the model is down. If the irreducible request cannot fit, ask to narrow it. Never silently omit the user's last condition.
