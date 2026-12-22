# 06 · A controller that can prove effects

## One Go contract, different forms of control

The coordinator asks a device adapter for capabilities, observations, a prepared action, dispatch, readback and release. Each call takes a cancellable context, task identity, expected generation and deadline. It returns typed evidence or a reason for uncertainty. The core owns workflow constraints, resource leases, grants, proof rules, budgets and the final claim. The adapter owns OS APIs, accessibility nodes, coordinate transforms, session connections and ephemeral handles. No Linux command lines, display variables, window titles or privileged endpoints in the planner contract.

A resource reference is local, opaque, expiring and scoped to the current task. Browser references include device, profile, process generation, window, tab, frame, document generation, origin and private account handle. Desktop references include device, user session, seat, compositor, monitor geometry, scale, active window and accessibility generation. An observation records capture time and source independently of the model. Bind the reference again at dispatch. If a human moves focus, the monitor layout changes, the page navigates or the lock state degrades, invalidate affected handles.

## Browser broker

At [U](01-current-state.md), T/browser_profile565.go:1–18 describes persistent Chrome extraction, T/browser_session.go:1051–1090 attaches BiDi, T/browser_tabhold875.go:51 selects a tab and T/browser_humanpace563.go plus T/browser_humantype564.go cover pacing. These do not establish feature parity between a logged-in Chromium session and Firefox.

- Keep anonymous public retrieval isolated from owner-authorized logged-in browsing. Reuse a dedicated persistent owner profile after explicit pairing and local login. Do not silently attach a personal default profile, copy cookies, or expose a debugging endpoint to the network. Exclusive profile lock, authenticated local broker and per-task logical leases. A visible launch requires notice and permission before opening.
- Start with the tested Firefox BiDi route when qualified. Develop Chromium CDP to the same contract, including network policy, popup, dialog and download events. Evaluate driver capabilities at attachment, never switch profiles after an uncertain effect. If a requested browser is missing, report that capability and offer authorized setup. Never substitute a public fetch for “what is open now?”
- Keep one connection per leased session with one event reader, correlation IDs and cancellation. Subscribe before an action. Reconnect invalidates all element handles and grants tied to a document. Reacquire only by verified profile, tab and state. A stable origin alone cannot distinguish two accounts. On zero or multiple matches ask the owner to select a tab or explicitly create an isolated one. Never fall back to the first tab.
- Track opener, creation sequence and expected transition for popups. An unrelated human tab must never become the child. A cross-origin identity provider gets a separately authorized scope. Bind top document and frame origins, ports, schemes and redirect chain. Re-resolve actionable nodes from role, accessible name and form at use time. Reject hidden, occluded, stale or ambiguous targets. Recheck scope before each chain leg.
- Prefer supported protocol input. Use pointer approach, measured hit testing, focus, key events and UI-ready conditions with interruptible pacing. Preserve Bengali Unicode and IME composition. Bound waits by deadlines, avoid arbitrary sleeps, and do not use pacing to bypass site controls. A synthetic DOM event is not evidence of trusted input or success.
- Expected dialog handling is one-shot, bound to trigger, context, kind and safe summary. Unexpected prompts suspend. Browser authentication and password entry stay local. File chooser requires user-selected authorized file handles and destination confirmation. Do not reveal local directory contents. Challenges or consent screens needing a human stop at handoff.

### Snapshots and cost

T/browser_leansnap653.go:1–69 describes 2,000 characters and 50 elements. T/browser_verify690.go:26–32 omits the default PASS dump. Keep a full private observation for checking only as long as authorized. Return a small typed delta with origin label, generation, relevant controls and changed fields. Proposed first page of at most 12 controls and 600 local CT, whichever binds first. Return a cursor for an explicit next window. Never clip the proof input and then treat absence as proof. Use separate bounds for local capture and model output. If the local view is incomplete, mark coverage partial. Prefer one final receipt for a successful chain. For a failed leg include only the failing precondition, target and bounded alternatives. Compare prompt CT and verified completion to the old caps on the same fixture.

### Login → account → cancel → verify

|State|Permitted operation|Evidence required to advance|
|---|---|---|
|Bound|Open or attach to the intended account view|Correct profile and top origin, fresh document. A cookie is a hint|
|Identity required|Request code only within approved sign-in, then suspend|Expected challenge, live field, owner and expiry bound to one session|
|Local handoff|Owner enters code through a secure local prompt or directly on site|Broker reports challenge completion, never digits or length. Consume once and clear buffers|
|Account proven|Observe authenticated account and subscription fields|Private owner match, plan, renewal, dates and account-specific controls. No action on a wrong account|
|Prepared|Show effect, billing or access implications and actual target in the same message|Fresh explicit confirmation for the final commit, bound to action digest|
|Possibly changed|Submit once, wait for navigation or response|Journal the attempt. Reconnect means readback only|
|Reconciled|Refresh independently and reobserve the same account|Current entitlement, renewal status and effective date. Contradiction yields unknown|

Use a controlled fixture for repetitions. A real irreversible action needs separate owner approval. Never ask for an OTP in Telegram. T/browser_codehandoff649.go is the adaptation seam. A code already sent into chat may remain with Telegram. Do not promise erasure.

T/browser_verify650.go, T/browser_verify862.go and T/browser_penddate867.go are transition anchors. A task stamp is useful but cannot certify account state. Prefer an authorized structured first-party account read, otherwise use an independently refreshed, site-scoped authenticated subscription panel. Require a trustworthy association between the field and the owner. Reject marketing banners, quoted text, iframe decoys, hidden text, negations, alternate plans and future-tense dates. A page can be misleading. Without a trusted predicate report only “the page displays …”. Distinguish **already free**, **changed to free now**, **renewal disabled with access until date**, **still renewing**, and **unknown**. Only the second proves the requested transition to Free now.

### Downloads

Adapt T/browser_download334.go and T/browser_snapdownload347b.go. Bind an authorized download to task, initiator, final source, MIME and size policy. Hold in a private staging directory, reject traversal or symlink substitution, wait for a completion event and stable length, verify a trusted expected hash if supplied, then atomically place without overwrite unless authorized. Reopen and record the final digest. No automatic execution or upload. Distinguish “file saved” from “Downloads folder visible.”

## Desktop capability ladder

Probe independently for enumeration, visibility, focus, capture, accessibility, text entry, pointer and playback. Return supported, unavailable, denied, empty or inconclusive. Zero windows from a backend that lacks authority is an **inconclusive observation**. Move to the next compatible, already permitted observer for the same goal. Do not route around a refusal, lock or sensitive detection. End with a precise missing capability if none can establish the predicate.

|Session|Preferred observation and action|Safe fallback and limits|
|---|---|---|
|GNOME Wayland|AT-SPI role tree and semantic actions in the real desktop session. Consented portal capture and remote desktop where supported|Combine compositor-supported focus and fresh visual evidence. Authorized synthetic input only when the seat and target are proven. Do not treat KWin or XWayland census as global truth|
|KDE Wayland|KWin observations when available, AT-SPI and portal paths|Cross-check focus with another supported source. No GNOME assumptions|
|X11|Validate session ownership, display and focus, then window tree and accessibility|Use scoped synthetic events only on an authorized display. Recheck after each effect|
|Windows later|UI Automation elements and window handles, supported capture and input APIs|Handle DPI, secure desktop and privilege boundaries in adapter. Unknown integrity blocks action|

Relevant U files are T/ground.go, T/ground_atspi.py, T/ground_kwin.py, T/atspi_click560.go, T/atspi_settext308.go, T/input.go, T/screenshot_portal.go, T/screenshot.go, T/sensitive_union.go and T/launch.go. Probe behavior on the laptop is UNVERIFIED.

One capture cycle checks seat, lock, protected windows, owner consent and available delivery route before capture. Hold the strongest known precondition across probes. Capture the smallest necessary region, recheck before encoding or transmission, discard on downgrade or unknown protection. Redact locally before any approved remote vision. Reground after every effect and verify focus immediately before typing. Use accessibility value and selection readback where allowed. Never echo secret fields. If a window was requested, require correct application, visible focused window and matching location or document. A process ID proves only launch. Record a Telegram receipt separately for a requested screenshot.

## Song example

The provider understands the Bengali request, resolves play versus advice or negation, chooses source, track constraints, output and whether visible launch is acceptable. It can ask the owner to choose among ambiguous matches. The Go play operation performs the provider-selected bounded chain only. Resolve the approved candidate ID, check surface and consent, attach or open with warning, request playback once, then read player identity and state. Do not select a song by matching the owner's verbs. Do not use a blind toggle if already playing.

At U compare C/mediaplay580.go, C/mediacontrol581.go, C/mediachain583.go and T/browser_mediachain583.go:49. Keep safe execution, remove input-dependent rewriting. Pair browser media observation with a supported OS player or audio-session signal where available. Require the same intended non-ad track, unpaused state, monotonically advancing position across two timed samples and a non-muted intended output if claiming audio output. Distinguish buffering, paused, wrong track, muted, output unknown and already playing. A title or thumbnail alone fails. If playback is observed but hearing cannot be verified, say “গান চলছে, তবে স্পিকারে শব্দ শোনা যাচ্ছে কি না নিশ্চিত করতে পারিনি।” Owner confirmation on the laptop closes the real audibility benchmark. No ambient microphone recording.
