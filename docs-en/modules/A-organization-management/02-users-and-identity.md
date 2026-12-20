# A.2 — Users and identity

## A2-Q01 — Account and identity model

### A2-Q01.1 — Where are business accounts managed?

**C.** Manage accounts centrally on the platform and link them to organizations.

### A2-Q01.2 — How many personal business accounts may one person have?

**B.** Use one personal business account per person platform-wide and handle duplicates through a controlled process.

### A2-Q01.3 — Are accounts and employee records distinct?

**B.** Manage accounts and employee records independently and allow linking.

### A2-Q01.4 — Is organization membership a separate concept?

**B.** Manage every account–organization relationship independently.

### A2-Q01.5 — How many current memberships can a person have in one organization?

**C.** Keep one current membership per account and organization with multiple roles, scopes and participation history.

### A2-Q01.6 — Does membership require employment?

**B.** An employee link is optional depending on the relationship.

### A2-Q01.7 — What permanently identifies an account?

**C.** Generate a unique account ID that stays fixed throughout the account’s lifetime.

### A2-Q01.8 — Which login identifiers are supported?

**C.** Support phone, email, username and links to external identity providers.

### A2-Q01.9 — Is a personal phone mandatory?

**B.** Allow users without a personal phone if suitable login and recovery alternatives exist.

### A2-Q01.10 — Can an account have multiple emails and phones?

**B.** Support multiple addresses and numbers with primary or secondary designation, verification status and purpose.

### A2-Q01.11 — Can a login email or phone identify several business accounts?

**B.** Each verified login email or phone belongs to one business account at a time.

### A2-Q01.12 — Are usernames globally unique?

**C.** Support platform and organization-scoped usernames with explicit login context.

### A2-Q01.13 — Can staff sign in using employee codes?

**B.** Allow configured organization-scoped codes with appropriate authentication.

### A2-Q01.14 — What if an employee matches an existing account?

**C.** Create the local employee record and invite the person to confirm the link.

### A2-Q01.15 — Can administrators see if an account already exists?

**C.** Show local invitation delivery and processing status without revealing global account existence.

### A2-Q01.16 — What can recipients review before linking?

**B.** Show organization, brand, branch, position, intended scope and inviter.

### A2-Q01.17 — How can recipients respond?

**C.** Allow acceptance, refusal, wrong-recipient reports and requests for further verification.

### A2-Q01.18 — What happens after refusal?

**B.** Keep the local employee record without activating the link or granting access.

### A2-Q01.19 — What if email and phone match different accounts?

**C.** Stop automatic linking and verify the identity conflict.

### A2-Q01.20 — How are reassigned phone numbers handled?

**C.** Verify and release identifiers through a controlled process that protects the old account and enables eligible reuse.

### A2-Q01.21 — Can duplicate accounts be merged?

**C.** Verify ownership, resolve conflicts and preserve history through a controlled merge.

### A2-Q01.22 — Can an employee exist without a login?

**B.** Allow HR records, assignments and applicable internal processes before account provisioning.

### A2-Q01.23 — How are employees working across branches recorded?

**C.** Use one primary employee record per organization with multiple assignments, positions, contracts and employment periods.

### A2-Q01.24 — What happens when employment ends?

**C.** End employment and revoke related rights locally. Retain the account and other valid independent relationships.

### A2-Q01.25 — How is a returning employee handled?

**C.** Verify the prior record, record a new employment period, relink if needed and grant access for the current job.

### A2-Q01.26 — Do local edits update global account information?

**C.** Keep records independent. Support field-specific update requests with appropriate confirmation.

### A2-Q01.27 — Can staff and customer accounts be shared?

**C.** Separate business and customer accounts by purpose, permissions and data. Permit verified identity links when needed.

### A2-Q01.28 — How does customer identity work across white-label apps?

**C.** Allow shared sign-in identity where permitted. Separate profiles, data and benefits by brand or loyalty program.

### A2-Q01.29 — Can platform administrators use their personal business account for privileged work?

**B.** Separate privileged platform administration accounts from personal business accounts.

### A2-Q01.30 — Can staff share a login?

**B.** Prohibit shared personal accounts. Support shared devices with individual staff identification.

### A2-Q01.31 — Do devices have identities?

**B.** Give devices their own identities, operating scopes and states independent of user accounts.

### A2-Q01.32 — How do integrations authenticate?

**B.** Support service accounts for systems, applications and integration partners with independent permissions and lifecycles.

#### Example · One account across organizations

```text
U01 · Hà
├── Mây Coffee · MC-018 · Cashier CN01
└── Lá Tea · LT-042 · Manager CN03 and CN04
```

Lá Tea creates LT-042 and sends an invitation. Hà confirms through U01. Lá Tea sees only its own invitation and employment data. Declining leaves LT-042 without access. A new user activates an administrator-provisioned account under BR-02.
