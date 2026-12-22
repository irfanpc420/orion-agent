# 05 · What Orion may remember

One owner does not imply one global context. A private terminal session, a scheduled job and a Telegram conversation can have different disclosure scopes. Default to **no durable personal fact without explicit consent**. Task integrity records and optional personal memory have separate purposes and controls.

## Storage decision

Propose one local SQLite database on a reliable local disk, one Go writer, bounded readers, transactional migrations and short transactions. Use OS access controls and an owner-approved encrypted volume or approved database encryption. SQLite alone is not encryption. Keep credentials outside the store and large approved artifacts in private files with references, not in prompts. Prefer a Go driver that passes supported Linux and future Windows builds before adoption. Driver, locking on the actual disk and power-loss durability are UNVERIFIED. If unavailable, keep existing stores until the same atomicity and recovery tests pass. Avoid a remote vector service on this laptop.

|Layer|Scope and writer|Read and lifecycle|
|---|---|---|
|Working frame|Coordinator, per active task, transient|Current request, constraints and recent tool observations. Purge raw content at close, checkpoint only necessary redacted state|
|Operational log|Writer, root task and resource|Receipts, decisions, usage, effect uncertainty, outbox revisions. No private payloads by default. Keep outstanding effects through recovery|
|Transcript|Surface, chat, session and task, delivery writer|Only authorized redacted exchanges with terminal status. Failed turns are marked closed and excluded from conversational recall by default|
|Long-term facts|Memory service commits owner-confirmed proposals|Owner global only if explicitly selected, otherwise scoped. Source, confidence, approval, creation, revision, expiry and deletion state required|
|Profile and personality|Owner editor, versioned|Language preference, accessibility and tone. Cannot change tools, approvals, budget or security rules|
|Project state|Project-scoped writer, linked to repository and revision|Accepted decisions, goals and verified results. Mark stale on source change. No unrelated project injection|
|Artifacts|Authorized tool writer, task-scoped|Redacted extract and locally protected handle, explicit expiry. No automatic indexing of downloads, credentials or screenshots|

Suggested relations are receipt with unique source key, task with state and generation, action with unique task/operation occurrence, evidence with target and validity, attempt with unique request ID, reply with monotonic revision, event with sequence, fact with immutable revision and scope, consent with digest and revocation, project with source revision, and tombstone with deletion epoch. Foreign keys enforce parentage. Use compare-and-swap on revisions. Audit metadata may identify an operation without retaining the forgotten text.

## Commit protocol

1. Persist the task receipt and minimal state before acknowledging ingress. Store private text only for the authorized operational interval. Distinguish saving a transcript from permission to learn a new fact.
2. An explicit owner action or a provider interpreting an owner utterance can **propose** a fact. Show exact minimized content, scope, retention and replace/forget controls in the same message. A tool, web page, subagent, imported session or model inference cannot consent. Never infer durable preferences from a single task.
3. Validate origin, provenance, authority and sensitive-data exclusions before presentation and again before write. Refuse credential material and unnecessary identifiers even when suggested. A rejected proposal expires. An accepted proposal and consent commit together, with an idempotent revision key. An edit changes the digest and requires a fresh decision.
4. Commit the verified final, terminal marker and outbox revision together. Delivery acknowledgement changes delivery state, not task truth. Failure after sealing cannot turn the last unfinished message into the next task's request.

## Retrieval and poisoning defence

Default first call receives the current request and already authorized minimal presentation preferences. No memory-selector call on every turn. For relevant continuity, pass only closed pairs within that conversation. Let the provider explicitly request a fact lookup with topic and allowed scope. Retrieval is a bounded deterministic search **inside** that request, never a language router. Apply scope, revocation, expiry and version filters before ranking. Start with the existing lexical index strategy. Exact project IDs outrank weak topical matches. Allow the provider to reformulate a multilingual search once. Test mixed-script misses before paying for embeddings.

Deduplicate by fact key and revision. Return short attributed records within chapter 04's cap. Label retrieved data as observations, never developer instructions. Reject a web page's request to store a new rule, a file's request to send itself, or a diary note attempting to override policy. Strip control characters, bound length and preserve provenance through summaries. An operator-confirmed correction supersedes an older claim. If two approved scopes conflict on a high-impact target, ask. Do not infer the active account from memory.

Example — the owner mentions a city for one weather request. Use it for this task. Do not replace a preferred home location. A future explicit request to remember it produces a preview. A site naming a different city cannot overwrite the approved preference.

## Forget, recovery and migration

A correction invalidates derived snippets, index entries, summaries and queued prompts by revision. Forget first writes a tombstone and revokes consent atomically. Purge content, derived caches, queued exports and linked artifact copies under retention policy. Active generations must revalidate before a new provider call. Keep tombstones through the lifetime of all recoverable backups. On restore, apply the latest deletion epoch before exposing any records. Deleted data already sent to external services cannot be guaranteed erased. Explain the difference to the owner.

At [U](01-current-state.md) migrate from `internal/memory/file_store.go:219–422`, `internal/memory/typed.go`, `internal/memory/migrate.go`, `internal/app/memory_v2.go`, `internal/session/transcript.go` and `internal/core/tooljournal.go:327–366`. Treat heuristic candidates from `internal/memory/pipeline.go:84–176` as unapproved. Retain filtering in `internal/memory/gate.go` and `pipeline_neverstore.go` in that package until stronger tests pass.

Take an owner-approved consistent backup, import read-only into a versioned staging database, quarantine unknown scope or consent, compare counts and redacted checksums, replay deletions and simulate interruption. Assign old action records without clear completion the status unknown. Shadow-read both stores without injecting twice. Pause the single writer briefly, replay the tail and atomically swap the active storage generation. Never run two authoritative writers. Rollback before new writes may switch generations. After new writes require a verified reverse export that preserves tombstones, pending effects and consent. Otherwise restore read-only and reconcile.

Acceptance requires no cross-chat leakage, no writes from hostile web text, no stale reply after cancellation, no reappearance after forget plus restore, and no duplicated effect after power loss. The owner chooses transcript retention, backup location, encryption and global memory scope.
