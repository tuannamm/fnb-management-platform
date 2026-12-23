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

# Code rules for all agents

Read [technical design](docs-en/technical-design.md), [code structure](docs-en/code-structure.md), [test method](docs-en/tests/README.md) and the SRS of the part before coding. The BRD decides when documents disagree. Stop and ask when a rule is missing or contradicts another.

- Build only the V1 clause of a BR and only the current part. Use invented data only.
- TDD: write the test from its test case, see it fail for the expected reason, then write the least code. Tests and code are separate commits and separate agents. The code agent never changes or skips an existing test.
- A test name starts with its test case and BR, such as `TestTC0_01_BR04_...`.
- A module lives in `server/internal/modules/<name>` with `internal/http`, `internal/service` and `internal/store`. Other modules import only its public package. Follow the module levels in the code structure.
- Copy the layout of `server/tests/sample`, the pattern for every module. Name files after the action, with the same name in `http` and `service`, such as `sign_in.go`. Split a file written by hand before it passes about 200 lines. Generated files, SQL and tests are exempt.
- Every operation in `api/openapi.yaml` has `x-permission`. Run `make generate` after a change and never edit generated files.
- Name the record in a path `{id}`, because the log of a refusal reads that name. Pass the gin context to the database and to `audit.Write`.
- Reach business data only through `db.InOrganization`. Check a record with `Actor.Check` and filter lists with `Actor.Scopes`.
- A new table with `organization_id` calls `core.isolate`, grants `fnb_app` only what it needs and links to other tables with `(organization_id, id)`. Never edit a migration that is on `main`.
- Encrypt personal fields with `crypto`, write `audit` entries in the same transaction with masked values, and wrap actions that change data in `actionid.Run`.
- Money is whole dong in `bigint` or `int64`. Time is UTC.
- Texts for users are Vietnamese and stand in the `text.ts` file of their area. Errors use the codes in `apierror`.
- Finish with `make -j4 check`. Work on a branch and merge to `main` only after the product owner agrees.
