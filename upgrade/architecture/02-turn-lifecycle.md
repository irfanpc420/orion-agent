# 02 · The task contract

Target design. All limits below are proposed starting policies unless stated as owner targets. [Current entry points](01-current-state.md) remain adapters during migration. Separate language decisions from mechanical delivery, policy and proof. No ingress component guesses a domain from text.

## Receipt and ownership

|Source|Durable uniqueness key|What it may do|
|---|---|---|
|Telegram|bot identity, surface, chat, sender, update ID|Create one task after private-owner authorization. Preserve message ID for reply binding|
|CLI|owner OS principal, session UUID, submitted request UUID|Use the same queue and policy, reconnect by request ID|
|Timer or watcher|schedule ID, revision, nominal instant in UTC|Run approved scope only. Missed executions follow its explicit catch-up rule|
|Proactive event|rule revision, device, source event ID|Coalesce pending notices. No unsolicited authority|
|Child completion|parent ID, child ID, result revision|Resume an existing wait once, never start a new conversational turn|

Authenticate before parsing attachments. Persist receipt and queue slot atomically, then advance the contiguous Telegram offset. Duplicate delivery returns the existing task. A crash before commit leaves work eligible for redelivery. An edit to an already acted-on message requests a new revision, never silently changes a pending approval. A callback carries a one-use opaque reference. Check actor, task, message, action digest, expiry and revision before resolving it. No bearer permission in message text.

One FIFO executor per chat, one local writer for task state and an exclusive physical-seat lease across CLI, Telegram and background work. Independent reads can overlap. Priority for stop and approval callbacks bypasses a saturated work queue. Each new message is a new task unless the owner explicitly selects “add to this task” or responds to its bound clarification. A queued message owns its own delivery slot. A full queue gets a truthful refusal. No invisible concatenation or answering new input with an old result.

Stop button, CLI interrupt and an exact protocol command cancel the task context immediately. Natural-language interruptions are interpreted by the provider through a bounded, non-acting control request charged to the new message. If unavailable, offer stop/queue buttons. Cancel in-flight reads, revoke unspent grants, stop child contexts, release locks and reconcile any possibly dispatched action. A stop after a click cannot undo it. Return the known effect or uncertainty. An owner wait releases compute and seat, preserves a checkpoint and expires its grant. Revalidate target on resume.

## Durable state and the model boundary

|Transition|Write before moving on|Forbidden shortcut|
|---|---|---|
|Received → queued → active|Task ID, sender, deadline, locale preference, delivery slot, immutable policy generation|Reusing a mutable global current task|
|Active → proposed|Plan revision, provider attempt receipt, claim class and typed next operation|Executing partial streamed arguments|
|Proposed → waiting or ready|Exact arguments digest, resources, required proof, approval status|Assuming a revealed tool is authorized|
|Ready → dispatched|Commit unique action ID and intent before external I/O|Dispatch after failed journal write|
|Dispatched → observed|Receipt, effect uncertainty and redacted observation references|Retrying an uncertain mutation|
|Observed → active or sealed|Postconditions per goal and remaining budget|Using previous-task evidence as current|
|Sealed → delivered|Closure marker, final view revision, delivery receipt|Repeating an action because a reply failed|

The write-ahead dispatch marker means “possibly sent.” On restart, reconcile it even if the process may have stopped before sending. A lease epoch prevents a superseded worker from updating state. External systems cannot generally guarantee exactly-once execution. Use a remote idempotency key where supported. Otherwise accept an unknown outcome until independent readback resolves it.

## One first call, multiple possible endings

A provider step is one completed language decision. Retries are separately metered physical attempts. A tool batch counts each dispatched operation and each observation separately. Track all three. Proposed caps are 4 decisions and 8 actions for ordinary tasks, 10 and 24 for explicitly approved multi-stage work. One repair per distinct invalid proposal, at most one transport retry on a leg and two per task. A cap never grants extra tokens. Timer and byte ceilings apply even to deterministic chains.

1. Build an immutable turn frame from the current request, short closed history, available capability handles and approved profile. For the first call skip generated summaries, selector, separate language detection and speculative tools. Reserve the physical attempt.
2. The provider may emit **answer**, **clarify**, **act** or **plan**. It labels the required basis as conversation, supplied material, current external fact or observable effect. Ordinary greetings, explanations, translation and rewriting can finish after one call with zero tools. The menu is present but no full domain schema is required. A tool-free model can use the same validated structured envelope. A model unable to reliably emit it is limited to conversational work.
3. The provider must request fresh evidence for news, prices and weather. A final marked current requires a valid observation ID, source, as-of time, location or market and matching units. An effect requires a verifier receipt. Missing fields produce one repair or an explicit unknown. A model can mislabel a current question as conversation. Without semantic classification outside the model this remains a real failure mode. Measure it with adversarial evals, restrict unreliable routes and withhold unsupported claims. Never install a language classifier in Go to hide it.
4. For a single read, the provider proposes a typed operation directly. For dependent goals it supplies a bounded list of goals, prerequisites, resource handles, success tests and stop conditions. Store only decisions, never private reasoning. Go validates dependencies, performs authorized primitives and returns compact observations. A changed page or failed premise goes back to the provider. No automatic text-to-shell conversion.
5. Reflect only on new evidence. Compare action signature, target generation and observation digest. An identical no-progress proposal returns the previous result once, then stops. A denial ends that authority path, including aliases. Invalid or unknown tool gets the valid operation summary once. A failed read may use another authorized sensor. A possibly applied write gets readback only.
6. Seal each goal as verified, failed, blocked, cancelled or unknown. A mixed result lists both finished and unresolved items. The local renderer can finish directly from structured evidence and the provider-selected language template. No mandatory “please summarize” call. If a final synthesis adds unsupported facts, drop those claims and render the receipts.

## Rendering and delivery

A task owns one serialized outbox. For fast conversation, send the final directly. For longer work atomically claim one Telegram message, then edit it through short progress, clarification, approval and final states. Debounce updates, respect retry-after and ignore older revisions. Never expose streamed plans, tool dumps or raw model chunks. CLI may stream escaped prose in a replaceable region. Delete buttons and progress on final. Once sealed, late events can update diagnostics only.

Use a small document tree of text, emphasis, code, safe links and lists. Parse supported Markdown once. Emit escaped Telegram HTML or entities with tested Unicode offsets and CLI plain text or terminal styles. On rejection retry the same edit as plain text without formatting delimiters. A long reply gets a concise complete answer with an owner-only CLI reference to the local remainder. No automatic message splitting, public links or silent truncation. Footer contains only **tokens** and **cache hit**. Show unavailable as unknown, never substitute zero. The content above the footer is entirely final.

A text message cannot be assumed convertible into every Telegram media or voice type. Strict mode prepares the requested media locally before the first send, then sends one supported media message with caption as the sole reply. If approval or progress has already claimed a text message, edit that message with the verified local artifact reference. Mark Telegram file delivery incomplete. Offer a separate explicit retrieval task. Inline approvals may use that same message. A second file send requires an owner-approved exception. Verify editability and receipt on the real client before claiming support. Voice input uses consented transcription, preferring local, with ambiguity confirmed before action. Voice output uses the same verified final and an authorized TTS path. Cancel and delete transient audio on expiry.

For ambiguous send acknowledgement, do not send a second message speculatively. Persist delivery unknown for local review. An expired or deleted message does not authorize a replacement. Retry only a known editable message. No network API can guarantee a visible reply through all outages.

## Language and examples

Provider mirrors Bengali script, Banglish, English or the requested mix. Default to natural Bengali when unclear. Personality controls warmth, address, sentence length and script. Core instructions own authority, factual basis and stop rules. Personality is editable data with no tool policy. A failed provider uses the already selected locale or the Bengali default.

- “কেমন আছো?” → provider chooses conversation → one direct answer. No memory write.
- “কাল ঢাকায় বৃষ্টি হবে?” → provider specifies Dhaka and tomorrow. Go resolves local calendar date, retrieves approved forecast, verifies units and computes displayed values. If the endpoint fails, “ঢাকার আগামীকালের বৃষ্টির পূর্বাভাস যাচাই করতে পারিনি।” Never fabricate a number.
- “গানটা চালাও” after an aborted setup task → only a current media reference can resolve “গানটা”. Absent one, ask which song. Do not reuse an earlier setup reply.
- Account change accepted by the site, final provider returns 429 → local readback reports the actual state. “নবায়ন বন্ধ হয়েছে। বর্তমান প্ল্যানের মেয়াদ এখনো শেষ হয়নি।” Use only when both claims have receipts.

For 400 repair the adapter once if justified, for 429 obey the bounded delay or an approved alternate, for 402 disable that route pending owner action. No provider failure discards existing evidence. Persist a terminal record even on panic, timeout or cancellation. Only closed, scoped exchanges enter subsequent history. Unresolved effects survive separately for reconciliation.

## Worked trace · one task survives a failed final model call

Design exercise only. Identifiers are symbolic and the events are not a laptop recording.

|Sequence|Decision owner|Recorded outcome|
|---|---|---|
|Receipt T|Telegram adapter|Same owner update delivered twice. One durable task, one queued item, one delivery slot|
|Attempt A|Provider|Interprets “বাংলা গান চালাও” as a request for playback. Selects play_media, Bengali music constraints, permitted player and Bengali script|
|Proposal P|Coordinator|Validates player handle. If the provider has no suitable handle, ask for source selection or obtain a non-acting catalog observation first|
|Wait W|Owner|An app would become visible. Show the app name and effect on the existing message. Wait without spending or retaining seat control|
|Action X|Adapter|After approval recheck focus and queue generation. Commit the dispatch marker. Open once and record the target instance. Do not attach to an unrelated existing player|
|Action Y|Adapter|Check current track and playback first. If already playing the match, do nothing. Otherwise dispatch the approved play operation once|
|Observation O|Verifier|Match track, player and progress across timed samples. Record output-route evidence separately. An empty first observation triggers another authorized sensor|
|Optional attempt B|Provider transport|Only if additional narrative was requested and budget allows. Suppose it returns 429. Preserve O and record unknown usage if the attempt lacks a trustworthy receipt|
|Closure|Local renderer|Produce the scoped Bengali result from O, explicitly distinguish audible output from observed playback. Footer remains unknown if unresolved. Replace progress on the original message and close T|

If power fails after Y but before O, the restarted worker is allowed to observe the player. It is not allowed to press play a second time merely because the result record is missing. If playback or authority cannot be recovered, close as unknown. A fresh Telegram task begins from its own input. It never consumes T's unsealed text as the question.
