# 11 · Which ideas earn a place in Orion?

Primary documentation consulted 22 December 2026. Six repository licenses checked at the immutable revisions in [earlier research](../audit/RESEARCH.md). Product documentation can evolve independently of those snapshots. A source license does not determine hosted-service terms. No third-party code was copied. Performance, owner-specific configurations, exact defaults outside the cited interfaces and matched Bengali completion rates are **UNVERIFIED**.

## 1. Hermes Agent · [MIT](https://github.com/NousResearch/hermes-agent/blob/d8b84ac3e27ad97c93386cae9b016ed854d7757e/LICENSE)

- **Loop and visibility.** [Architecture](https://hermes-agent.nousresearch.com/docs/developer-guide/architecture/) and [toolsets](https://hermes-agent.nousresearch.com/docs/user-guide/features/tools/) describe the agent, provider interfaces and tool registry grouped by capability and platform. [Browser adapter](https://github.com/NousResearch/hermes-agent/blob/d8b84ac3e27ad97c93386cae9b016ed854d7757e/tools/browser_use_cli.py#L1-L37) delegates session work to a browser harness.
- **Memory and economy.** [Persistent memory](https://hermes-agent.nousresearch.com/docs/user-guide/features/memory/) separates stable user and memory material, session search and a frozen prompt snapshot. This gives a concrete cache strategy. A revoked Orion fact must invalidate the snapshot immediately.
- **Verification and permission.** The [approval path](https://github.com/NousResearch/hermes-agent/blob/d8b84ac3e27ad97c93386cae9b016ed854d7757e/tools/browser_use_cli.py#L995-L1024) motivates binding reviewed input to execution. It does not demonstrate subscription or audio proof. Behavior of Irfan's private Hermes, including zero-window fallback and redaction settings, is UNVERIFIED.
- **Adopt** session ownership. **Adapt** toolsets into a cheap menu and per-task schema choice. **Reject** importing an entire harness as a single trusted tool. Test two same-origin accounts, an empty window census and owner-confirmed sound.

## 2. OpenClaw · [MIT](https://github.com/openclaw/openclaw/blob/b9066bed9f285fab07b7a38c0787bd119b719a1d/LICENSE)

- **Loop and visibility.** The [serialized agent loop](https://docs.openclaw.ai/concepts/agent-loop) assembles context, runs inference and tools, and streams events. [Tool policy](https://docs.openclaw.ai/tools) separates availability from other controls.
- **Memory and economy.** [Memory](https://docs.openclaw.ai/concepts/memory) distinguishes user and durable notes. [Compaction](https://docs.openclaw.ai/concepts/compaction) reduces older context and can cause another attempt. Both the summary and repeat request must be charged in Orion.
- **Verification and permission.** [Browser profiles](https://github.com/openclaw/openclaw/blob/b9066bed9f285fab07b7a38c0787bd119b719a1d/docs/tools/browser.md#L11-L15) separate managed and existing sessions. Attachment is not proof of identity or consent to modify a subscription.
- **Adopt** per-session serialization. **Adapt** profile separation with explicit pairing and task-bound proof. **Reject** importing broad multi-channel complexity. Test simultaneous CLI and Telegram access with a single screen lease.

## 3. Claude Code · [Anthropic terms, all rights reserved](https://github.com/anthropics/claude-code/blob/main/LICENSE.md)

- **Loop and visibility.** [How it works](https://code.claude.com/docs/en/how-claude-code-works) connects gathering context, action and checking results. [MCP tool search](https://code.claude.com/docs/en/mcp) documents deferred tools and controls over loading.
- **Memory and economy.** Project instructions, auto memory and context compaction can sustain long tasks. Deferral reduces up-front tool context while discovery can require an additional decision.
- **Verification and permission.** Code inspection and tests are relevant observations for development. A laptop action requires an OS or account-specific observation in addition to any conversational judgment.
- **Adopt** an explicit verify stage. **Adapt** on-demand schemas to include a useful first operation. **Reject** automatic durable learning without owner review and assumptions about a particular model's tool-search protocol. Compare on mixed-script tool selection and refused memory proposals.

## 4. Codex · [Apache-2.0 for the open-source repository](https://github.com/openai/codex/blob/main/LICENSE)

- **Loop and visibility.** [Agent loop](https://openai.com/index/unrolling-the-codex-agent-loop/) describes constructing a request with tools, running model-selected calls and appending their outputs until a final response. Stable tool ordering matters for prefix reuse.
- **Memory and economy.** [AGENTS.md layering](https://developers.openai.com/codex/guides/agents-md/) gives project-scoped instructions. The agent-loop article describes prefix caching and compaction. Repository guidance is distinct from a user's consented personal facts.
- **Verification and permission.** [Sandbox and approval boundaries](https://developers.openai.com/codex/agent-approvals-security/) separate execution restrictions and human permission. Command output, tests and review can support coding claims. None is an audio oracle.
- **Adopt** stable serialization and a tool/result ledger. **Adapt** project scope with provenance and trust limits. **Reject** treating arbitrary repository text as host policy or requiring one provider protocol. Compare common-prefix lengths after one tool reveal.

## 5. Cline · [Apache-2.0](https://github.com/cline/cline/blob/9989d14323e87ca176c90916100e9437751b9129/LICENSE)

- **Loop and visibility.** [Plan and Act](https://docs.cline.bot/features/plan-and-act) distinguishes exploration from execution. [SDK tool policy](https://github.com/cline/cline/blob/9989d14323e87ca176c90916100e9437751b9129/docs/sdk/tools.mdx#L117-L137) exposes per-tool permissions. Permission alone does not establish whether every schema was sent.
- **Memory and economy.** [Memory Bank](https://docs.cline.bot/prompting/cline-memory-bank) is a project documentation method. [Auto Compact](https://docs.cline.bot/features/auto-compact) documents model-dependent summarization and truncation.
- **Verification and permission.** [Checkpoints](https://docs.cline.bot/features/checkpoints) support inspecting and restoring local file changes separately from conversation state. They cannot undo a remote purchase.
- **Adopt** inspectable change receipts. **Adapt** planning mode to multi-stage or sensitive work only. **Reject** global project-memory injection, implicit authority for unknown tools and rollback promises for remote effects. Test a changed file between preview and write.

## 6. browser-use · [MIT](https://github.com/browser-use/browser-use/blob/68dd14f0b5203a086dac0f50acee6b3322e4bd7f/LICENSE)

- **Loop and visibility.** The [agent parameter guide](https://docs.browser-use.com/customize/agent/all-parameters) describes step budgets and run history. [Tools](https://docs.browser-use.com/customize/tools/available) distinguishes versions including Python browser helpers and custom tools. Do not assume older fixed-action APIs across releases.
- **Memory and economy.** Run history and compaction bound working context. Long-term owner-fact governance is UNVERIFIED. The optional judge incurs additional requests.
- **Verification and permission.** [Browser skill](https://github.com/browser-use/browser-use/blob/68dd14f0b5203a086dac0f50acee6b3322e4bd7f/skills/browser-use/SKILL.md#L45-L71) describes inspection and tab handoff. A judge or screenshot can support diagnosis but cannot approve an action or independently prove the intended account.
- **Adopt** explicit browser-state observations. **Adapt** judging for offline eval only. **Reject** an unrestricted code surface for routine owner browsing. Compare false positives on hidden, negated and future-plan text.

## 7. Stagehand · [MIT](https://github.com/browserbase/stagehand/blob/ac32c0fec8a0cd1484cb4a1e66cc012c47da709d/LICENSE)

- **Loop and visibility.** [Agent modes](https://docs.stagehand.dev/v3/basics/agent) expose different tool controls. [Observe and extract example](https://github.com/browserbase/stagehand/blob/ac32c0fec8a0cd1484cb4a1e66cc012c47da709d/README.md#L64-L84) separates element selection from action and structured extraction.
- **Memory and economy.** [History](https://docs.stagehand.dev/v3/best-practices/history) and [action caching](https://docs.stagehand.dev/v3/best-practices/caching) concern execution and reuse. Personal memory policy is UNVERIFIED. A cached recipe can reduce repeated planning, but can go stale.
- **Verification and permission.** Schema-valid extraction still needs a current account, origin and entitlement predicate. Local owner approval remains outside the locator.
- **Adopt** observe before act. **Adapt** cached recipes with generation checks. **Reject** caching approvals, identity or mutable account truth. Change the document between observation and click and demand refusal.

## 8. Playwright MCP · [Apache-2.0](https://github.com/microsoft/playwright-mcp/blob/8725bb0ab6791d126c60561ba9c78b2782fe7779/LICENSE)

- **Loop and visibility.** [Server README](https://github.com/microsoft/playwright-mcp) describes accessibility-based operations and the context trade-off between CLI and MCP. The host agent supplies the planning loop. [Capabilities and profile options](https://github.com/microsoft/playwright-mcp/blob/8725bb0ab6791d126c60561ba9c78b2782fe7779/README.md#L417-L458) affect the exposed surface.
- **Memory and economy.** A browser profile persists browser state. Agent memory and compaction belong to the host. Repeated trees and schemas consume context, so measure a narrow observation against the full snapshot.
- **Verification and permission.** [Optional assertions](https://github.com/microsoft/playwright-mcp/blob/8725bb0ab6791d126c60561ba9c78b2782fe7779/README.md#L1691-L1725) can verify visible controls. [Security guidance](https://github.com/microsoft/playwright-mcp/blob/8725bb0ab6791d126c60561ba9c78b2782fe7779/README.md#L899) motivates separate trust controls. Browser permissions cannot replace owner approval.
- **Adopt** accessibility references and isolated test contexts. **Adapt** snapshots into bounded deltas. **Reject** shipping a complete browser schema and tree on every turn. Compare DDG, child tabs and role changes.

## The comparison that matters

Run Orion and the owner's approved Hermes setup against identical resettable tasks from chapter 09. Fix language, profile state, model where supported, network, display and source data. Alternate order. Record misses, retries, approvals, total tokens including side calls, false claims, duplicate messages, privacy outcomes and owner-rated Bengali clarity. Separate unsupported features from failures and missing usage. Use matched trials with raw denominators, and report model or tool differences when parity is impossible.

Prefer Orion for this owner only if it satisfies every required proof and privacy gate, has no lower verified completion rate or Bengali clarity, and shows a repeatable reduction in cost or interruptions without trading away safety. Do not claim a win on one cheap successful sample. Until the comparison runs, superiority is **UNVERIFIED**.
