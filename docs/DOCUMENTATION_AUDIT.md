# Documentation audit — inventory and scope reconciliation

Audit scope: 33 root-level Markdown source files and 29 pre-existing product Markdown files under `docs/` (12 direct files and 17 under `docs/modules/`). This audit report is additional; exclude it from input counts. Excludes `.claude/`, dependencies, generated output, and vendor content. Current product scope excludes TR-369, USP Controller, and MQTT infrastructure per user instruction.

## Root-to-canonical reconciliation

Root paths remain present. Each legacy pointer targets the canonical document for the root filename's declared topic, not the unrelated content that previously occupied that file. Unique content from displaced root files was merged into its actual canonical owner before pointer replacement. Root `README.md` is navigation; root `AGENTS.md` contains agent workflow instructions; `CHANGELOG.md` is chronological history. Product root files below remain compatibility pointers to same-topic docs.

| Root pointer path | Same-topic canonical destination | Related displaced content preserved separately |
|---|---|---|
| `README.md` | Root navigation index | Agent workflow moved to `AGENTS.md`; no setup command invented. |
| `AGENTS.md` | Root agent workflow | Library candidate catalog moved to `docs/LIBRARIES.md`. |
| `ACCEPTANCE_CRITERIA.md` | `docs/ACCEPTANCE_CRITERIA.md` | Dependency verification gate merged from former root `TECH_STACK.md`. |
| `API.md` | `docs/API.md` | Framework preference matrix moved to `docs/FRAMEWORKS.md`. |
| `ARCHITECTURE.md` | `docs/ARCHITECTURE.md` | Dependency policy moved to `docs/DEPENDENCY_POLICY.md`. |
| `BACKUP.md` | `docs/modules/BACKUP.md` | Formerly displaced integration content remains canonical in `docs/modules/INTEGRATION.md`. |
| `CUSTOMER.md` | `docs/modules/CUSTOMER.md` | Formerly displaced monitoring content remains canonical in `docs/modules/MONITORING.md`. |
| `CWMP_ENGINE.md` | `docs/modules/CWMP_ENGINE.md` | Formerly displaced VPN content remains canonical in `docs/modules/VPN_ENGINE.md`. |
| `DATABASE.md` | `docs/DATABASE.md` | Formerly displaced testing strategy remains canonical in `docs/TESTING.md`. |
| `DECISIONS_AND_OPEN_ITEMS.md` | `docs/DECISIONS_AND_OPEN_ITEMS.md` | Per-phase dependency gate merged into `docs/ROADMAP.md`. |
| `DEPENDENCY_POLICY.md` | `docs/DEPENDENCY_POLICY.md` | Formerly displaced database design remains canonical in `docs/DATABASE.md`. |
| `DEVICE_ADAPTER.md` | `docs/modules/DEVICE_ADAPTER.md` | Formerly displaced backup content remains canonical in `docs/modules/BACKUP.md`. |
| `FRAMEWORKS.md` | `docs/FRAMEWORKS.md` | Formerly displaced provisioning content remains canonical in `docs/modules/PROVISIONING.md`. |
| `INTEGRATION.md` | `docs/modules/INTEGRATION.md` | Formerly displaced notification content remains canonical in `docs/modules/NOTIFICATION.md`. |
| `LIBRARIES.md` | `docs/LIBRARIES.md` | Formerly displaced security content remains canonical in `docs/SECURITY.md`. |
| `LICENSE_COMPLIANCE.md` | `docs/LICENSE_COMPLIANCE.md` | PRD v1.1 content/revision moved to `docs/PRD.md`. |
| `MIKROTIK.md` | `docs/modules/MIKROTIK.md` | Formerly displaced subscription content remains canonical in `docs/modules/SUBSCRIPTION.md`. |
| `MONITORING.md` | `docs/modules/MONITORING.md` | CWMP requirements remain canonical in `docs/modules/CWMP_ENGINE.md`. |
| `NOTIFICATION.md` | `docs/modules/NOTIFICATION.md` | Telegram requirements remain canonical in `docs/modules/TELEGRAM.md`. |
| `PRD.md` | `docs/PRD.md` | Deployment guidance remains canonical in `docs/DEPLOYMENT.md`. |
| `PROVISIONING.md` | `docs/modules/PROVISIONING.md` | Customer requirements remain canonical in `docs/modules/CUSTOMER.md`. |
| `REMOTE_ACCESS.md` | `docs/modules/REMOTE_ACCESS.md` | Device-adapter requirements remain canonical in `docs/modules/DEVICE_ADAPTER.md`. |
| `ROADMAP.md` | `docs/ROADMAP.md` | API contract remains canonical in `docs/API.md`. |
| `SECURITY.md` | `docs/SECURITY.md` | Decisions/open items remain canonical in `docs/DECISIONS_AND_OPEN_ITEMS.md`. |
| `SUBSCRIPTION.md` | `docs/modules/SUBSCRIPTION.md` | License policy moved to `docs/LICENSE_COMPLIANCE.md`. |
| `SYNC_ENGINE.md` | `docs/modules/SYNC_ENGINE.md` | Identity requirements remain canonical in `docs/modules/IDENTITY.md`. |
| `TECH_STACK.md` | `docs/TECH_STACK.md` | Acceptance criteria remain canonical in `docs/ACCEPTANCE_CRITERIA.md`. |
| `TELEGRAM.md` | `docs/modules/TELEGRAM.md` | MikroTik requirements remain canonical in `docs/modules/MIKROTIK.md`. |
| `TENANT.md` | `docs/modules/TENANT.md` | Sync-engine requirements remain canonical in `docs/modules/SYNC_ENGINE.md`. |
| `TESTING.md` | `docs/TESTING.md` | Technology standards remain canonical in `docs/TECH_STACK.md`. |
| `UI_UX.md` | `docs/UI_UX.md` | Remote-access requirements remain canonical in `docs/modules/REMOTE_ACCESS.md`. |
| `VPN_ENGINE.md` | `docs/modules/VPN_ENGINE.md` | Tenant requirements remain canonical in `docs/modules/TENANT.md`. |

## Inventory and authority boundaries

| Document(s) | Observed role / authority boundary | Evidence |
|---|---|---|
| `README.md` | Project navigation to canonical product docs and tracking files. | `README.md:1-24`. |
| `AGENTS.md` | Harness-facing implementation workflow, product constraints and quality gate. | `AGENTS.md:1-25`. |
| `docs/GOAL.md` | Product vision, primary/engineering/capacity/UX goals and success. | `docs/GOAL.md:1-53`. |
| `docs/PRD.md` | Canonical v1.1 product scope and requirements; retains numbered baseline with current protocol exclusions. | `docs/PRD.md:1-4,104-113`. |
| `docs/ARCHITECTURE.md` | System topology, module/data boundaries, repository proposal. | `docs/ARCHITECTURE.md:1-6`. |
| `docs/TECH_STACK.md` | Confirmed stack plus candidate dependencies requiring verification. | `docs/TECH_STACK.md:1-3`. |
| `docs/ROADMAP.md` | Phase order and gates. | `docs/ROADMAP.md:1-16`. |
| `docs/ACCEPTANCE_CRITERIA.md` | Production acceptance scenarios; explicitly not tested. | `docs/ACCEPTANCE_CRITERIA.md:1-2,28`. |
| `docs/SECURITY.md`, `DATABASE.md`, `API.md`, `DEPLOYMENT.md`, `TESTING.md`, `UI_UX.md`, `DECISIONS_AND_OPEN_ITEMS.md` | Cross-cutting architecture, security, deployment, QA and decision support; do not override product scope. | Each document's title/body; e.g. `docs/DECISIONS_AND_OPEN_ITEMS.md:1-3`. |
| `docs/modules/*.md` (17 files) | Domain-specific requirements/gates subordinate to product scope and cross-cutting docs. | H1 titles and module content; e.g. `docs/modules/CUSTOMER.md:1-5`. |
| Root product files apart from `README.md`, `AGENTS.md`, and `CHANGELOG.md` (30 pointers) | Compatibility pointers to canonical topics; each root path stays present, and content ownership lives under `docs/`. | Pointer targets listed in Root-to-canonical reconciliation. |

## Findings

| ID / severity / status | Finding and evidence | Resolution / next step |
|---|---|---|
| DOC-01 / High / resolved | Original `README.md:15` referenced framework/library/dependency/license docs before canonical `docs/` owners existed. | Created canonical owners and replaced README with a verified navigation index. |
| DOC-02 / High / resolved | Root README originally contained agent instructions; root AGENTS contained a library catalog, so both roles were inverted. | Root README is now navigation; AGENTS contains the agent workflow; catalog lives at `docs/LIBRARIES.md`. |
| DOC-03 / High / resolved | Current user instruction excludes TR-369, USP Controller and MQTT. Before reconciliation, canonical docs specified these in PRD, acceptance, architecture, stack, roadmap, security, testing, decisions, deployment and module docs. | Canonical `docs/` requirements revised to remove out-of-scope deliverables. AC15 retained as ACS auto-association/provisioning gate; AC14 covers CWMP. Protocol search now returns only explicit exclusion statements, historical/audit references, and unrelated acronym substring matches. Root copies also point to canonical docs; no active protocol implementation requirement remains. |
| DOC-04 / High / resolved | Before pointer conversion, root `LICENSE_COMPLIANCE.md` (then lines 1–110) contained PRD v1.1 despite its filename; `docs/PRD.md` was v1.0. Numbered requirements matched; v1.1 added framework-first/library-first policy and TR-069-only scope. | Canonical `docs/PRD.md` is v1.1, retains numbered requirements/policy, and states current protocol exclusion as superseding older scope. Root `LICENSE_COMPLIANCE.md` now points to `docs/LICENSE_COMPLIANCE.md`; its prior PRD content is canonical at `docs/PRD.md`. |
| DOC-10 / Medium / resolved | Root `ARCHITECTURE.md:1-8` was dependency policy; `API.md:1-12` framework integration; `AGENTS.md:1-30` library catalog; `SUBSCRIPTION.md:1-2` license policy. | Created `docs/DEPENDENCY_POLICY.md`, `docs/FRAMEWORKS.md`, `docs/LIBRARIES.md`, and `docs/LICENSE_COMPLIANCE.md`; no candidate verification is claimed. Canonical tech/database docs link to relevant policies; root files now point to canonical owners. |
| DOC-11 / Medium / resolved | Root `DECISIONS_AND_OPEN_ITEMS.md:17` contains a unique per-phase dependency gate; root `TECH_STACK.md:32-33` adds dependency gate specifics; root `TESTING.md:4` adds framework-first/library-first policy; root `CHANGELOG.md:1-9` is architecture/framework content. | Merged dependency gate into `docs/ROADMAP.md:17-18`, dependency evidence into `docs/ACCEPTANCE_CRITERIA.md:31-32`, framework policy into `docs/TECH_STACK.md:4`, and unique architecture/framework proposals into `docs/ARCHITECTURE.md:7-10`. `CHANGELOG.md` now contains dated history only. |
| DOC-12 / High / resolved | Thirty root product filenames were mismatched to actual content, and README references were misleading. | Preserved all root paths as pointers to same-topic canonical owners; each pointer heading matches target title; restored README navigation and AGENTS instructions. Local links and pointer targets pass; no paths deleted. |
| DOC-05 / Medium / resolved | Same-name root/docs paths had conflicting content for acceptance, API, architecture, database, decisions, PRD, roadmap, security, tech stack, testing, and UI/UX. | Root paths now link to canonical topics based on content, not filename; canonical docs retain the sole content. |
| DOC-06 / Medium / resolved | Root-level names overlapped 17 `docs/modules/` topics, often containing another module's content. | Root module-named files now link to the verified canonical module path; root paths remain present. |
| DOC-07 / Low / resolved | Proposed taxonomy uses `GOALS.md`, while established product-goals content and root README target use `docs/GOAL.md`. | Kept `docs/GOAL.md`; README links to the existing canonical filename. |
| DOC-08 / Low / resolved | `docs/modules/IDENTITY.md` was not explicitly linked from top-level navigation and was reported as a possible orphan. | Added `docs/modules/README.md` as module index; README and architecture now link to it. Module semantic completeness remains outside this audit. |
| DOC-09 / Medium / resolved | Root `CHANGELOG.md` originally contained architecture/framework material, not history. | Architecture/framework guidance moved to canonical architecture/framework docs; `CHANGELOG.md` retains only dated history, with prior reconciliation entry preserved. |

## Validation and status

- Initial inventory before creating this audit: 33 root Markdown source files + 29 product docs under `docs/` = 62 source documents.
- All 30 approved root product paths now point to same-topic canonical owners; pointer headings match canonical target titles. README and AGENTS roles restored; changelog contains dated history only.
- Docs-governance artifact audit: all local Markdown links resolve; no cross-document TEST-ID references; no possible orphan docs under `docs/`. Optional missing artifact warnings remain for `CONTRACT.md`, `TESTS.md`, and `REGRESSION.md`.
- Pointer-target check: 30/30 root pointers resolve. Source-relative Markdown link check: 86 files passed. `git diff --check`: passed.
- Root duplicate content is reconciled into `docs/`; audit remains non-exhaustive for full module business semantics (DOC-08). No product implementation or acceptance tests were run. Phase 0 remains unstarted; its plan is at `docs/superpowers/plans/2026-12-04-phase-0.md` and its gate has not passed.
- Reconciliation plan: `docs/superpowers/plans/2026-12-04-root-docs-reconciliation.md`. Implementation retained every root path; no files were deleted. The user-approved design and plan authorize pointer replacement only after canonical preservation.
