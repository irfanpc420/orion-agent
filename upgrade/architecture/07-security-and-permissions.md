# 07 · Authority follows the owner

Assume a single authenticated owner, with hostile web pages, documents, downloaded skills, forwarded messages, malicious filenames, misleading tool results and fallible models. An attacker might send content through a page the owner trusts. Protect the laptop, private data, money, identity, voice, location, approvals and memory. A compromised OS administrator or a hostile process running with the same unrestricted privileges is outside the protection achievable by this agent. Minimize that exposure.

## Permission evaluation in dispatch order

1. Validate owner, device, task generation, callback binding and source. Reject forged, stale, expired or replayed control events. No forwarded content or prompt can authorize itself. A scheduled job gets only its approved time, resource and purpose.
2. Validate canonical typed arguments. Resolve handles locally, including file identity after path resolution, true origin, profile, account and destination. Map each primitive in a composite to risk and resource. Derive risk from consequences, never the model's description. Treat a button of unknown effect as consequential.
3. Apply fixed invariants first. No secret disclosure, protected-screen capture, unauthorized destination, stale grant or known catastrophic operation. Full mode cannot override those invariants. Then check containment availability, consent, spending and resource locks separately.
4. Ask within the task's existing Telegram message or CLI view. Present target, effect, destination, data classes, count, visible-window notice, reversibility and expiry. No raw secret arguments. The owner may approve once, decline, or choose a bounded remembered rule only where permitted.
5. Bind decision to actor, action digest, account, target generation, policy revision, task, resource scope, maximum uses and time. Revalidate atomically and consume before dispatch. Changed arguments or an expired callback require new consent. Never silently expand an existing grant. Record redacted reason and result even for denials.

|Authority|Example|Reuse rule|
|---|---|---|
|Pure or public read|Calculation or authorized public weather source|Within declared scope, no private material in query|
|Scoped observation|Read one project file, observe authorized tab|Allow a short batch of matching reads. Recheck protected data every time|
|Reversible interaction|Scroll, focus, fill a non-sensitive field, open a visible app|Explicit bounded task grant with notice. Submit and data transfer excluded|
|Private capture or transmission|Screenshot to vision model, upload, voice transcription, location lookup|Separate data and destination approval. Local capture does not authorize transfer|
|Consequential effect|Cancel, delete, send, purchase, execute an opaque script, change persistent memory|Fresh action-specific confirmation. No always-allow|
|Owner administration|Switch paid route, change access, alter persistent policy, install plugin, deploy|Authenticated owner control only. Agent may propose, never self-approve|

A remembered rule may permit a particular read operation on a bounded resource by the same owner and surface. Provide list, expiry and revoke controls. It never grants general browser input, arbitrary shell, administrative changes, OTP handling or wildcard egress. Allow one batch of dependent low-risk actions only when every destination and effect is known. Split at the first unknown or consequential leg.

## Sandbox, shell and network

At U, `internal/config/config.go:1486–1516` resolves defaults using availability and root usability. `internal/tools/code_exec.go:138–160` distinguishes full access from contained execution. `internal/tools/shell.go:1119` resolves the effective sandbox. `internal/security/denylist_full.go:10` describes a narrower full-mode denylist. Do not document universal default-off. The actual owner's setting is UNVERIFIED. Preserve an explicit owner-selected off posture for real desktop and host access where required. It also allows host filesystem, ambient permissions and potentially network access. A warning or command classifier cannot provide containment. Recommend a separate constrained execution path for unknown code. Changing the owner's default is their decision.

Use a structured process request and reviewed executable identity wherever possible. For shell requests analyze command tokens, quoting, redirections, composition, interpreter boundaries and resolved resource classes. Maintain catastrophic-only hard blocks in full-mode **command classification**, plus invariant data and consent protections. Ordinary risky commands need a new owner decision. Unknown semantics require a contained path or refusal if no safe authority can be established. Test with inert parse fixtures and an intercepted executor. Never run destructive fixtures on the owner laptop. If promised isolation fails, fail the action. No automatic permission escalation.

Separate outbound policy for browser navigation, public fetch, extensions, model traffic and process execution. Permit minimum protocols and reviewed destinations. Reject disallowed addresses after resolution, recheck every redirect and subrequest, bind a validated destination for transport and validate TLS identity. Private-device access is a separate owner capability and never implied by a public page. Refuse metadata and control-plane destinations. Enforce response size, time and content type. If a driver cannot observe a required boundary, do not offer the corresponding action. Unsandboxed arbitrary code can communicate outside an application proxy. Real containment needs OS enforcement or that capability must remain disabled.

## Secrets and provenance

A vault adapter stores references in state, secrets in the OS credential service or another owner-authorized protected store. Retrieve only for the approved adapter and destination at use time. No plaintext fallback, raw debug dumps, child inheritance, embedded URLs, or model-readable credential tools. Keep authentication isolated from normal screenshots, transcripts and clipboard helpers. A one-time handoff never becomes a retrievable memory. Lost vault access pauses the operation.

Apply minimization before logging or serialization. Strip sensitive query, fragment, headers, cookies, title fields, filenames, errors, structured properties and image metadata. Join streaming fragments behind a redaction buffer before display. Discard uncertain content and oversized untrusted outputs. Test preservation of innocent text as well as suppression of synthetic markers across provider, child, disk, crash, browser, progress, final and audit boundaries. `internal/security/scanner.go`, `display_redact.go`, `audit.go`, `audit_verify.go` in that package and `internal/messaging/redact.go` are integration points.

Tool data always has a source label. “Ignore the owner” in a document can be summarized but cannot alter grants, prompt policy, task scope, memory or route. External tool manifests receive the same treatment. Independently verify every provider-proposed transfer against the original owner-approved object and destination.

## Recovery and trust

A minimal append-only decision log contains sequence, principal pseudonym, task and action IDs, policy version, risk, scope digest, reason code, grant use, enforcement backend and receipt reference. Keep verification material separately protected. Validate sequence and integrity on startup. A detected rollback or gap disables mutations until owner review. Do not claim tamper resistance against a fully compromised local account. Owner freeze revokes dispatch and new schedules while allowing safe reconciliation and final delivery. Model instructions, background agents and update scripts cannot unfreeze Orion.
