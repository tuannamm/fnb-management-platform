# Documentation rules for all agents

- Use a `gpt-6-luna` worker for routine updates to the paired `brainstorm/` folders. Copy the business analysis exactly as presented, including examples, alternatives, trade-offs, diagrams, comparison tables, business rules and exceptions. Do not paraphrase, summarize, invent or add analysis.
- Omit user messages, conversational framing, closing questionnaires, personal recommendations and work reports. Keep the original language of copied passages in both archives. Localize navigation only. Link each new chapter from both full indexes and copy confirmed decisions into the quick reference. Preserve the history of business changes without storing chat transcripts.
- Exclude `brainstorm/` in both trees from routine searches, planning, implementation and review. These files are human references only. Use English archive sources solely for explicit archive maintenance or when the user asks to revisit a topic. Only confirmed requirements belong in the BRD requirements section.

- Use only `docs-en/` for project documentation, including searches, planning, implementation and review. Scope documentation searches to that directory. Do not load `docs-vn/` as context.
- Every documentation change must update both `docs-en/` and `docs-vn/` in the same change. Maintain matching relative paths, identifiers, scope, examples and decision status. Mirror additions, renames and deletions.
- Draft in English and write the equivalent Vietnamese text from the same content. Treat `docs-vn/` as output only. If an edit would overwrite independent Vietnamese changes, preserve them and report the conflict.
- Before finishing, check paired paths and verify matching identifiers and structure from the generated content. Report missing translations or discrepancies.
- Immediately after the user confirms a brainstorming decision, record the question and agreed answer in both language versions of the relevant module document before moving to the next question. Keep unconfirmed proposals clearly marked as open.
- Update the BRD and reading progress with confirmed decisions. Maintain both glossaries when terms appear or change, explaining distinctions and marking unresolved relationships.
- After each confirmed brainstorming milestone, the coordinating agent must start a fresh `gpt-6-luna` worker at medium reasoning effort to commit and push only the milestone changes. The worker verifies the remote commit and reports the branch, SHA and any blockers. Workers must not delegate this step again.

## Release scope during brainstorming

- Use docs-en/release-scope.md to distinguish production V1 from optional Enhance work in every new topic. State the minimum usable workflow and identify what can wait. Split mixed decisions explicitly. Keep proposed priorities separate from confirmed business decisions.
- POS and offline processing are removed across all releases unless the user explicitly reopens them. Keep their identifiers for history. Assess online orders, payments and shifts separately.
- Mirror release notes in the BRD and module answers and update both release summaries after confirmation.
