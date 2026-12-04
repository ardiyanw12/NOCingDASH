# Root Documentation Reconciliation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:subagent-driven-development` or `superpowers:executing-plans` to implement this plan task-by-task.

**Goal:** Make `docs/` the canonical documentation source while preserving root paths as accurate pointers and merging all unique policy and approved product content before replacing root copies.

**Architecture:** Content ownership is determined by actual heading/body, not legacy filename. Canonical product, module, policy, and contract docs live under `docs/` and `docs/modules/`; root `README.md` is navigation, root `AGENTS.md` is harness guidance, and all other root docs are short pointers to confirmed owners. Never delete root files.

**Tech Stack:** Markdown only; existing repo layout, no added tools or dependencies.

**Spec:** `docs/superpowers/specs/2026-12-04-root-docs-reconciliation-design.md`

## Global Constraints

- Current approved product scope excludes TR-369, USP Controller, and MQTT infrastructure.
- Root `LICENSE_COMPLIANCE.md` is the PRD v1.1 source; preserve every compatible requirement, but current user scope exclusion supersedes older conflicting protocol text.
- Preserve all root paths; replace content with pointers only after unique content is merged into canonical owners.
- Root `README.md` becomes navigation. Root `AGENTS.md` becomes agent instructions from current README content; library catalog moves to `docs/LIBRARIES.md`.
- Keep `CHANGELOG.md` chronological; move architecture/framework content before replacing its current material.
- Do not claim license/compatibility verification or product implementation.
- Preserve existing uncommitted documentation-audit work; do not reset or overwrite it.

## Review Focus

- PRD v1.1 vs canonical v1.0: merge every requirement difference except protocol scope overridden by current instruction; verify a numbered requirement comparison before replacing either source.
- Root content replacements: prove all unique content has a canonical destination before changing each root file; assert pointer targets exist.
- Scope exclusion: search all canonical and root docs for active USP/TR-369/MQTT requirements; remaining references must explicitly state excluded scope or be historical audit evidence.
- Pointer/link validity: run local Markdown link validation and inspect plain-text references in `README.md`, `AGENTS.md`, CI, and scripts.
- Changelog integrity: verify architecture/framework material remains in canonical docs and historical changelog entries are not overwritten.

---

### Task 1: Reconcile PRD v1.1 and protocol scope

**Files:**
- Read: `LICENSE_COMPLIANCE.md`, `docs/PRD.md`, `README.md`, `docs/GOAL.md`, `docs/ACCEPTANCE_CRITERIA.md`
- Modify: `docs/PRD.md`, `docs/DOCUMENTATION_AUDIT.md`

**Interfaces:**
- Produces: canonical PRD containing compatible v1.1 requirements/revision and explicit current protocol exclusion; root PRD source remains unchanged until pointer task.

- [x] Compared PRD requirements by stage/item between root `LICENSE_COMPLIANCE.md:1-110` and `docs/PRD.md:1-107`; numbered requirements matched; v1.1 revision policy and scope delta recorded in `docs/DOCUMENTATION_AUDIT.md`.
- [x] Merged compatible v1.1 requirements and framework-first/library-first policy into `docs/PRD.md`; preserved unrelated numbered baseline requirements.
- [x] Replaced conflicting protocol requirements with current exclusion and revision note distinguishing current user scope authority from historical v1.1 scope.
- [x] Confirmed PRD uses canonical `docs/ACCEPTANCE_CRITERIA.md` and retains canonical goals at `docs/GOAL.md`.
- [x] Recorded the v1.1 source merge and superseded protocol clauses in `docs/DOCUMENTATION_AUDIT.md`.
- [x] Validated numbered requirements match and protocol mentions are explicit out-of-scope statements.

### Task 2: Canonicalize unique policy and framework documents

**Files:**
- Create: `docs/DEPENDENCY_POLICY.md`
- Create: `docs/FRAMEWORKS.md`
- Create: `docs/LIBRARIES.md`
- Create: `docs/LICENSE_COMPLIANCE.md`
- Modify: `docs/TECH_STACK.md`, `docs/DATABASE.md`, `docs/SECURITY.md`, `docs/DOCUMENTATION_AUDIT.md`

**Interfaces:**
- Consumes: content from root `ARCHITECTURE.md`, `API.md`, `AGENTS.md`, `SUBSCRIPTION.md`, and current canonical docs.
- Produces: canonical owners for dependency rules, framework integration table, candidate library catalog, and license policy; preserves unverified status of all candidate versions.

- [x] Created `docs/DEPENDENCY_POLICY.md` from root `ARCHITECTURE.md:1-8`; retained seven rules and current-scope clarification.
- [x] Created `docs/FRAMEWORKS.md` from root `API.md:1-12`; preserved candidate status, authorization caveats, and Phase 0 typed API-to-Refine flow gate.
- [x] Created `docs/LIBRARIES.md` from root `AGENTS.md:1-30`; preserved candidate catalog, adoption order, official CWMP reference and reuse restrictions. Entries remain candidates/unverified.
- [x] Created `docs/LICENSE_COMPLIANCE.md` from root `SUBSCRIPTION.md:1-2`; preserved license/SBOM/redistribution/SaaS obligations and marked policy as not a completed audit.
- [x] Added source-relative links from `docs/TECH_STACK.md` and `docs/DATABASE.md` to canonical policy owners; policy detail stays in one file.
- [x] Recorded source-to-destination mappings in `docs/DOCUMENTATION_AUDIT.md`; completed root map appears at lines 8–42.
- [x] Spot-checked migrated catalog/framework statements; no candidate was labeled verified/selected. Residual content-preservation concern below.

### Task 3: Merge unique gates and canonicalize architecture/changelog material

**Files:**
- Modify: `docs/ROADMAP.md`, `docs/ACCEPTANCE_CRITERIA.md`, `docs/ARCHITECTURE.md`, `docs/SECURITY.md`, `docs/DOCUMENTATION_AUDIT.md`, `CHANGELOG.md`

**Interfaces:**
- Consumes: canonical policies from Task 2.
- Produces: canonical architecture and gates including unique root material, with chronological changelog preserved.

- [x] Merge unique root roadmap dependency gate from `DECISIONS_AND_OPEN_ITEMS.md` into the appropriate canonical roadmap/tech policy section; avoid duplicating existing equivalent policy.
- [x] Merge unique root acceptance dependency gate from `TECH_STACK.md` into `docs/ACCEPTANCE_CRITERIA.md` as a clearly labeled dependency gate.
- [x] Merge framework-first/library-first policy from `TESTING.md` into `docs/TECH_STACK.md` or `docs/FRAMEWORKS.md` and link the owner; do not mislabel as testing strategy.
- [x] Compare root `CHANGELOG.md:1-9` with `docs/ARCHITECTURE.md`; transfer only unique architecture/framework facts to canonical owner, then retain or restore dated historical entries in `CHANGELOG.md`.
- [x] Checked canonical architecture/deployment/security docs for active USP/MQTT service requirements; none remain in the current audited files.
- [x] Update audit mapping and validate every moved sentence has one owner.

### Task 4: Restore root instruction and README roles

**Files:**
- Modify: root `README.md`, root `AGENTS.md`
- Create or update: canonical navigation section in `docs/README.md` only if needed (prefer one concise index)

**Interfaces:**
- Consumes: canonical doc paths established in Tasks 1–3.
- Produces: README navigation, AGENTS agent workflow, no duplicate library catalog.

- [x] Replace `README.md` content with project purpose, canonical-doc index, setup entry point if known, and pointers to `AGENTS.md`/tracking status. Do not invent runnable setup commands absent repository tooling.
- [x] Replace `AGENTS.md` content with current agent instructions from old README, retaining supported project requirements and current scope exclusion; add pointers to canonical requirements/tech docs rather than copying long catalog detail.
- [x] Verify dependency guidance points to `docs/FRAMEWORKS.md`, `docs/LIBRARIES.md`, `docs/DEPENDENCY_POLICY.md`, and `docs/LICENSE_COMPLIANCE.md`.
- [x] Update exact references to root files found in repository search; do not change unrelated links.
- [x] Validate README and AGENTS roles, scope rules, and relative links.

### Task 5: Replace remaining root docs with canonical pointers

**Files:**
- Modify root product docs other than `README.md`, `AGENTS.md`, `CHANGELOG.md`
- Modify: `docs/DOCUMENTATION_AUDIT.md`, `TASKS.md`, `PROGRESS.md`, `BLOCKERS.md`, `DECISIONS.md`, `CHANGELOG.md`

**Interfaces:**
- Consumes: confirmed canonical owners and content merges from Tasks 1–4.
- Produces: all root legacy paths retained as concise pointers to canonical content.

- [x] For each root file, use the audit mapping to set a one-sentence title/notice and Markdown link to the canonical destination; leave no copied body content in root pointers.
- [x] Root pointer mapping follows actual topic, not filename. Record legacy filename and canonical target unambiguously.
- [x] For root documents with no separate canonical page, point to the closest canonical owner only after merging unique content. Root `LICENSE_COMPLIANCE.md` redirects to `docs/PRD.md`; root `SUBSCRIPTION.md` redirects to `docs/LICENSE_COMPLIANCE.md`.
- [x] Do not alter/delete file paths. Update `docs/DOCUMENTATION_AUDIT.md` with final status, destination and exact preserved unique content for each pointer.
- [x] Update trackers with completion evidence; `BLOCKERS.md` records any semantic ambiguity that remains.
- [x] Append a dated reconciliation entry to `CHANGELOG.md` after preserving its current historical content.

### Task 6: Final checks and handoff

**Files:**
- Read: all changed Markdown and relative/plain-text references
- Modify if needed: audit and trackers only

- [x] Run repository read-only docs-governance `artifacts` audit if available; inspect warnings, do not treat warnings as failures automatically.
- [x] Run `git diff --check` and a source-relative Markdown link checker.
- [x] Search repository project docs for active excluded protocol requirements and stale README references.
- [x] Verify all root product paths still exist, are pointers or explicit harness/history files, and have destinations.
- [x] Report evidence and blockers; no Phase 0 product implementation or claim of gate completion.

## Validation

```bash
python3 /home/ardiyanw/.claude/plugins/cache/ecc/ecc/2.2.3/skills/docs-governance/scripts/audit-docs.py --root . --scope artifacts
git diff --check
rg -n -i 'TR-369|USP|MQTT|mosquitto' --glob '*.md' --glob '!node_modules/**' --glob '!.claude/**' --glob '!graphify-out/**' .
```

Expected: audit reports no broken local Markdown links; diff check is clean; protocol hits are explicit exclusions, history, or non-product references; all canonical targets exist.

## Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| PRD v1.1 merge drops or silently changes requirements | Medium | Compare numbered requirements first; preserve source and record every changed clause. |
| Root content replacements point to the wrong canonical topic due to swapped filenames | High | Map by content and verify every pointer target before replacement. |
| Unique dependency/framework/license policy is lost | Medium | Canonicalize unique material before changing any root content. |
| References outside Markdown depend on root files | Medium | Search source/config/scripts/CI before replacing root content; keep all root paths. |
| Mixed-topic documents expand change scope | Medium | Split by canonical owner; no deletions or product code changes. |

## Acceptance

- [x] `docs/` contains one canonical owner for each product, module, framework, dependency, and license topic.
- [x] PRD v1.1 differences are preserved except protocol scope explicitly superseded by current user instruction.
- [x] Root paths remain present and point to the correct canonical docs, except README/AGENTS/CHANGELOG, which have explicit roles.
- [x] All unique root policy and framework material has a canonical owner before root content is replaced.
- [x] No active USP/TR-369/MQTT requirements remain.
- [x] All relative links resolve; Markdown governance audit and `git diff --check` results recorded.
- [x] Trackers report actual status; no product implementation is claimed or performed.
