# Root Documentation Reconciliation Design

## Intent
Make `docs/` the single canonical home for product documentation and stop misleading root-level Markdown filenames from serving conflicting or unrelated content. Preserve all unique approved policy and product requirements before replacing duplicate root content with navigation pointers.

## Goals
- Map each root product document to its actual content owner under `docs/` or a newly canonicalized `docs/` file.
- Preserve unique root material, especially PRD v1.1 changes, dependency policy, framework integration choices, and license-compliance policy.
- Keep root `AGENTS.md` as harness-facing instructions and root `README.md` as project entry/navigation.
- Keep a real chronological `CHANGELOG.md`; move its architecture/framework content into canonical docs first.
- Repair misleading references and establish concise root pointers to canonical `docs/` pages.
- Respect current scope exclusion: TR-369, USP Controller, and MQTT infrastructure are not product requirements.

## Non-goals
- Implement product features, rename unrelated code directories, or alter approved requirements beyond scope reconciliation.
- Delete root documents before their content is compared and preserved in its canonical owner.
- Add a new documentation framework, generator, or dependency.

## Approaches
- **Keep duplicate root content and fix only links — rejected.** Leaves conflicting sources and misleading filenames in place.
- **Make `docs/` canonical; preserve root files as short pointers — selected.** Retains root paths for existing references while making canonical ownership clear and preserving content before consolidation.
- **Move/delete root files — rejected for this change.** Creates path breakage and irreversible loss risk; unnecessary to establish canonical ownership.

## Design
Use `docs/` and `docs/modules/` as canonical product-document locations. Treat root `LICENSE_COMPLIANCE.md` as the substantive PRD v1.1 source: merge its v1.1 requirement changes and framework-first policy into `docs/PRD.md`, preserving all compatible v1.0 requirements and resolving protocol scope in favor of the user's current exclusion; retain a revision note that identifies the user instruction as the newer scope authority. Move the license policy currently in root `SUBSCRIPTION.md` to new `docs/LICENSE_COMPLIANCE.md`. Move the candidate-library catalog currently in root `AGENTS.md` into new `docs/LIBRARIES.md`; repurpose root `AGENTS.md` with the actual agent instructions currently in root `README.md`, and make root `README.md` a navigation page. Create `docs/DEPENDENCY_POLICY.md` from unique dependency-policy material currently in root `ARCHITECTURE.md`; merge its framework selection table from root `API.md` into new `docs/FRAMEWORKS.md`, without changing candidate status. Move architecture/repository guidance currently in root `CHANGELOG.md` into `docs/ARCHITECTURE.md` only after comparing and preserving unique facts; keep `CHANGELOG.md` chronological. Merge unique dependency gate from root `DECISIONS_AND_OPEN_ITEMS.md` into canonical `docs/ROADMAP.md`, unique dependency gate from root `TECH_STACK.md` into `docs/ACCEPTANCE_CRITERIA.md`, and framework-first policy from root `TESTING.md` into `docs/TECH_STACK.md`. For remaining root files, replace content with a short Markdown pointer to the confirmed canonical topic; never delete root paths. Update `docs/DOCUMENTATION_AUDIT.md` with source-to-destination mappings and merge evidence.

## Constraints and risks
- The current user-approved scope excludes TR-369, USP Controller, and MQTT infrastructure; root PRD v1.1 agrees, while canonical docs were previously reconciled. Preserve only clear out-of-scope references.
- Existing root files include unique policy and PRD revision material; no pointer replacement until each has a verified destination.
- Plain-text references, shell scripts, CI, and repo instructions may depend on root filenames; search references before changing each file.
- Working tree already contains uncommitted documentation-audit changes; preserve them and do not reset or overwrite them.

## Success
Every root product-doc pointer resolves to one canonical `docs/` owner; unique requirements/policies are preserved; no current-scope USP/TR-369/MQTT requirement remains; root README and AGENTS purpose is clear; CHANGELOG contains history, not architecture; relative links resolve; no files are deleted.
