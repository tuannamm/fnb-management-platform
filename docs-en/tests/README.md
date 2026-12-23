# Test method · TDD

[Technical design](../technical-design.md) · [Code structure](../code-structure.md) · [SRS common part](../srs/00-common.md) · [Requirement map](../srs/traceability.md)

**Status: TDD is confirmed by the product owner (T1-Q07).** It applies to all code from part 0 onwards. The lists of test cases are drafts for review.

| Part | Test cases | Rules covered |
|---|---|---:|
| 0 · Foundation | [29](part-0.md) | 19 of 19 |
| 1a · Accounts and sign-in | [107](part-1a.md) | 103 of 103 |

Each later part gets its list together with its SRS, before any code.

## The cycle

```text
1 RED       write one test from the list ──▶ run it ──▶ it fails for the expected reason
2 GREEN     write the least code that makes it pass
3 CLEAN     improve the code while every test stays green
            └──▶ next test
```

- A test that passes before the code exists proves nothing. It is corrected or removed.
- A failure for another reason, such as a typing error, does not count as red.
- A fault found later first gets a test that shows it, and then the correction.

## How agents work

| Step | Who | Rule |
|---:|---|---|
| 1 | Test agent | Writes the tests of the task from the test cases and the SRS. It saves them in their own commit, with the output that shows them failing |
| 2 | Code agent | Writes the code. It may add tests but may not change or skip those of step 1 |
| 3 | Review agent | Runs the tests on the commit of step 1 and sees them fail, then on the final commit and sees them pass. It also looks for code that only satisfies the test |
| 4 | Product owner | Tries the part and accepts it (T1-Q04.2) |

When a test seems wrong, the code agent stops. The coordinating agent compares it with the BRD and the SRS. A corrected test gets its own commit with the reason. A change of a business rule always goes to the product owner.

## Levels

| Level | What it proves | Tools |
|---|---|---|
| Unit | Calculations, limits and states, without a database | Go `testing`, Vitest |
| Database | Isolation, uniqueness, links and simultaneous work | PostgreSQL in Docker, the same version as in production |
| API | Permissions, errors, transactions and logs through the real route | The complete server with PostgreSQL |
| Browser | What a person sees and does | Playwright at 390, 1024 and 1440 px |

Use the lowest level that can prove the rule. Isolation and permissions are never tested with an imitated database.

## Rules for every test

- The name contains the test case and the BR, for example `TC-1a.41 BR-422 waits after five wrong passwords`.
- Time comes from a clock that the test controls. No test waits for real minutes.
- Email and the e-invoice provider are replaced by local imitations that record what was sent.
- Each test creates its own data and works in any order.
- Limits are tested just below, at and just above the value.
- A skipped or unstable test fails the check.

## What is enough

There is no target percentage. A part is complete when every BR has at least one passing test, every error in its SRS is tested, and all test cases of its list pass. Generated code, folder setup and pure appearance need no test written first. The normal checks and the review of the product owner cover them.
