# Documentation rules for all agents

- Use only `docs-en/` for project documentation, including searches, planning, implementation and review. Scope documentation searches to that directory. Do not load `docs-vn/` as context.
- Every documentation change must update both `docs-en/` and `docs-vn/` in the same change. Maintain matching relative paths, identifiers, scope, examples and decision status. Mirror additions, renames and deletions.
- Draft in English and write the equivalent Vietnamese text from the same content. Treat `docs-vn/` as output only. If an edit would overwrite independent Vietnamese changes, preserve them and report the conflict.
- Before finishing, check paired paths and verify matching identifiers and structure from the generated content. Report missing translations or discrepancies.
