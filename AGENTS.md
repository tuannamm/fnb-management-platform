# Documentation rules for all agents

- Exclude `brainstorm/` in both language trees from routine searches, reading, planning, implementation and review. These human reference notes are never requirements. Consult only the relevant English entry when the user explicitly asks to revisit it.
- During brainstorming, capture each question, all labeled alternatives, examples, trade-offs, recommendation and open status in paired archive notes when presented. Record the final answer and any supplied rationale on confirmation. Append revisions without losing earlier choices. Use a new paired note for each new topic and link it from both READMEs. Keep only confirmed decisions in the requirements section of the BRD.

- Use only `docs-en/` for project documentation, including searches, planning, implementation and review. Scope documentation searches to that directory. Do not load `docs-vn/` as context.
- Every documentation change must update both `docs-en/` and `docs-vn/` in the same change. Maintain matching relative paths, identifiers, scope, examples and decision status. Mirror additions, renames and deletions.
- Draft in English and write the equivalent Vietnamese text from the same content. Treat `docs-vn/` as output only. If an edit would overwrite independent Vietnamese changes, preserve them and report the conflict.
- Before finishing, check paired paths and verify matching identifiers and structure from the generated content. Report missing translations or discrepancies.
- Immediately after the user confirms a brainstorming decision, record the question and agreed answer in both language versions of the relevant module document before moving to the next question. Keep unconfirmed proposals clearly marked as open.
- Update the BRD and reading progress with confirmed decisions. Maintain both glossaries when terms appear or change, explaining distinctions and marking unresolved relationships.
- After each confirmed brainstorming milestone, the coordinating agent must start a fresh `gpt-6-luna` worker at medium reasoning effort to commit and push only the milestone changes. The worker verifies the remote commit and reports the branch, SHA and any blockers. Workers must not delegate this step again.
