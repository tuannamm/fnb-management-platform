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

**A.** Every business user must have a personal phone number.

### A2-Q01.10 — Can an account have multiple emails and phones?

**B.** Allow multiple emails and phone numbers per account, with primary or secondary designation, verification status and purpose.

### A2-Q01.11 — Can a login email or phone identify several business accounts?

**B.** Each verified login email or phone belongs to one business account at a time.

### A2-Q01.12 — Are usernames globally unique?

**A.** Usernames must be unique across the entire platform. Employee codes remain organization-scoped under BR-256.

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

### A2-Q01.31 — Are devices given their own login accounts?

**A.** Devices have no separate login accounts. Staff authenticate to operate terminals or open restricted modes. Displays may link to an authenticated session. Screenless peripherals receive authorized commands. (A2-Q05.32–37)

### A2-Q01.32 — How do integrations authenticate?

**B.** Support service accounts for systems, applications and integration partners with independent permissions and lifecycles.

#### Example · One account across organizations

```text
U01 · Hà
├── Mây Coffee · MC-018 · Cashier CN01
└── Lá Tea · LT-042 · Manager CN03 and CN04
```

Lá Tea creates LT-042 and sends an invitation. Hà confirms through U01. Lá Tea sees only its own invitation and employment data. Declining leaves LT-042 without access. A new user activates an administrator-provisioned account under BR-02.

## A2-Q02 — User profiles

### A2-Q02.1 — How are profiles organized?

**C.** Maintain a platform personal profile and independent membership, employee and customer profiles.

### A2-Q02.2 — Does each organization membership have a display profile?

**B.** Provide one Membership Profile per membership, including for non-employees.

### A2-Q02.3 — Which personal information groups are supported?

**C.** Support basic and personal details, contacts, addresses, localization, preferences, privacy and verification status. Distinguish mandatory, optional and sensitive fields.

### A2-Q02.4 — What is required to activate a business account?

**B.** Require a display name, the mandatory personal phone number under BR-252 and only other information needed for login, authentication and recovery.

### A2-Q02.5 — How is completeness assessed?

**C.** Evaluate completeness separately for each purpose and business process.

### A2-Q02.6 — How are names distinguished?

**C.** Support full, preferred, internal, employment, customer-facing and customer profile names by purpose and scope. A username identifies a login.

### A2-Q02.7 — How are personal names stored?

**C.** Support a full name and optional components with locale- and purpose-specific display.

### A2-Q02.8 — Must display names be unique?

**C.** Allow duplicates, warn when needed and disambiguate using employee codes or suitable details.

### A2-Q02.9 — Can photos vary by organization?

**B.** Separate personal, work and public photos.

### A2-Q02.10 — Who controls local names and photos?

**C.** Organizations may allow self-editing, require approval or restrict editing to administrators within their scope.

### A2-Q02.11 — How are missing avatars handled?

**C.** Use defaults, initials, role icons or organization branding without borrowing unauthorized photos.

### A2-Q02.12 — How are phone and email uses distinguished?

**C.** Track purpose, scope, verification status and permissions independently per contact.

### A2-Q02.13 — Can a person have several addresses?

**B.** Support multiple addresses by type and purpose.

### A2-Q02.14 — Where are identity documents stored?

**C.** Collect only when needed and use separate protected records with appropriate access and retention.

### A2-Q02.15 — Where are bank details managed?

**C.** Use separate payment profiles by purpose including payroll, profit distributions, reimbursements and other payments.

### A2-Q02.16 — Where are emergency contacts managed?

**B.** Manage emergency contacts within each organization’s employee record.

### A2-Q02.17 — Who edits the personal profile?

**B.** The account holder edits it. Special fields require verification or controlled support.

### A2-Q02.18 — May an Organization Admin edit the global profile?

**B.** Limit administrators to local profiles and allow requests for updates.

### A2-Q02.19 — Can existing information be reused when joining?

**C.** Allow selection, preview and confirmation of permitted fields before copying them locally.

### A2-Q02.20 — Do personal changes propagate automatically?

**C.** Allow field-specific requests to selected organizations under their approval policies.

### A2-Q02.21 — How are employee updates approved?

**C.** Configure approval by field, sensitivity, editor role and organization policy.

### A2-Q02.22 — What if concurrent edits conflict?

**C.** Detect version conflicts, show changes and require reconfirmation where needed.

### A2-Q02.23 — Can changes be scheduled?

**B.** Support effective dates and history for eligible business fields.

### A2-Q02.24 — How is visibility controlled?

**C.** Configure visibility by field, audience, purpose and authorized scope.

### A2-Q02.25 — Is an internal directory supported?

**C.** Scope the directory by organization, brand, branch, department and permission.

### A2-Q02.26 — What can customers see about staff?

**C.** Configure customer-facing staff details by brand, branch, channel and interface.

### A2-Q02.27 — What if permitted public details are missing?

**C.** Use a configured safe fallback or hide the field.

### A2-Q02.28 — Where do personal preferences apply?

**C.** Support platform-wide preferences and overrides per organization, app or device where appropriate.

### A2-Q02.29 — Which settings take precedence?

**C.** Distinguish mandatory organization settings, permitted personalization and defaults.

### A2-Q02.30 — Which preferences follow users across devices?

**C.** Synchronize by preference type and distinguish account, application and device settings.

### A2-Q02.31 — What change history is retained?

**C.** Track actor, time, source, approval and appropriate before and after values per field and sensitivity.

### A2-Q02.32 — How do renamed users appear in history?

**C.** Preserve original details on documents and traceable transactions. Show current names on appropriate interfaces.

### A2-Q02.33 — What happens when a relationship ends?

**C.** Stop sharing and updates based on that relationship. Retain necessary business records under applicable retention policies and remaining permissions.

### A2-Q02.34 — How are correction, download and deletion requests handled?

**C.** Verify requests, classify data, process within responsibility and retention rules, and communicate the outcome.

### A2-Q02.35 — How must user information be stored in the database?

**Confirmed.** Encrypt all user information stored in databases across all apps and user types, including administrators, employees and customers. This includes phone numbers, email addresses, citizen ID (CCCD) numbers and any stored copies of ID documents. Apply the same protection to historical and replicated data.

Implementation proposal — Encrypt fields before storage with authenticated encryption. Manage keys separately. Protect backups and avoid plaintext copies in search indexes and logs. For password and PIN verification, use salted one-way password hashing.

#### Example · Profile boundaries

```text
U01 · Personal profile · Hà
├── Mây Coffee · Membership Profile · Hà
│   └── Employee MC-018 · Nguyễn Thu Hà
└── Lá Tea · Membership Profile · Hà Nguyễn
    └── Employee LT-042 · Public label “Shift manager”

Customer profile · Thu
```

Changing the preferred name in U01 does not automatically rewrite employer records, customer profiles or historical documents.

## A2-Q03 — Account provisioning and activation

### A2-Q03.1 — How many administrators does Platform Admin provision at setup?

**C.** Platform Admin provisions the first Organization Admin. The organization manages additional administrators.

### A2-Q03.2 — Who can create staff accounts?

**C.** Organization Admins and people they explicitly authorize may create staff accounts within the delegated scope.

### A2-Q03.3 — May delegates request privileges beyond their own?

**C.** Allow requests, but require approval by an authorized party before granting those privileges.

### A2-Q03.4 — Is an employee record required first?

**C.** Require one for staff. Owners, investors and other authorized participants can use their relevant relationship record.

### A2-Q03.5 — Can accounts be prepared before the start date?

**C.** Allow early preparation and verification with scheduled access.

### A2-Q03.6 — Which provisioning methods are supported?

**C.** Support manual and bulk creation, Excel/CSV import, existing employee records, HR integrations and authorized APIs under the same authorization and verification rules.

### A2-Q03.7 — Which details are required at creation?

**C.** Collect the minimum for the purpose. Require a name, organization context, applicable relationship record and a phone or email for remote delivery.

### A2-Q03.8 — When is a personal phone number required?

**C.** Require it before completing business account activation.

### A2-Q03.9 — Who chooses the username?

**C.** Allow system suggestions, administrator assignment or user choice at activation. Enforce platform-wide uniqueness.

### A2-Q03.10 — How are import errors handled?

**C.** Preview row-level validation, allow correction and let the operator process the complete valid batch or just valid rows without revealing other organizations.

### A2-Q03.11 — How can invitations be delivered?

**C.** Support configurable SMS, email, Zalo where integrated, in-app invitations for existing users, personal QR codes and single-use links.

### A2-Q03.12 — Can activation occur on site?

**B.** Allow in-store activation with recipient verification.

### A2-Q03.13 — How long is an invitation valid?

**C.** Configure validity by invitation type, privilege level and platform policy.

### A2-Q03.14 — Can invitations be resent?

**C.** Limit resends, invalidate previous activation credentials and retain history.

### A2-Q03.15 — Can an unused invitation be revoked?

**B.** Authorized revocation takes immediate effect.

### A2-Q03.16 — What if the delivery address or number changes?

**B.** Invalidate the old invitation, recheck details and reissue. If accepted, follow the incorrect-link procedure.

### A2-Q03.17 — Can several employees share one invitation?

**B.** Bind each invitation to a specific recipient or record.

### A2-Q03.18 — Who sets initial authentication methods?

**C.** Users set their own authentication methods after verification during activation.

### A2-Q03.19 — Must the phone be verified?

**B.** Verify the personal phone before completing activation.

### A2-Q03.20 — When is email verification mandatory?

**C.** Verify email for login, recovery and operations requiring verified email.

### A2-Q03.21 — How is a new account activated?

**C.** Apply the steps appropriate to the account type, including invitation validation, scope review, verification, acceptance, minimum profile, authentication setup, applicable terms, activation and access checks.

### A2-Q03.22 — Must existing users reactivate?

**B.** No. Sign in, confirm the link and meet any additional organization requirements.

### A2-Q03.23 — Can activation be resumed?

**B.** Save eligible progress and repeat expired verification steps.

### A2-Q03.24 — Does activation immediately grant application access?

**B.** Require an effective membership, role, scope and applicable conditions.

### A2-Q03.25 — When is provisioning approval needed?

**C.** Configure approval by initiator, account type, proposed role, scope and privilege level.

### A2-Q03.26 — Are invitation and account states independent?

**B.** Track invitation status separately from account status.

### A2-Q03.27 — Which invitation states are supported?

**C.** Support Draft, Pending Approval, Ready, Sent, Pending Verification, Accepted, Declined, Expired, Revoked, Delivery Failed and Verification Required for additional checks.

### A2-Q03.28 — What happens on expiry?

**C.** Invalidate the invitation, retain necessary records and history, allow reissue and apply retention policy to unactivated records.

### A2-Q03.29 — How is an incorrect link resolved?

**C.** Immediately suspend affected access, verify the incident, revoke the incorrect link, review activity and relink under control. Preserve unrelated valid relationships.

### A2-Q03.30 — What if a new hire never starts?

**C.** Cancel the invitation or revoke local access, update recruitment status and preserve necessary history.

### A2-Q03.31 — What if the inviter leaves before activation?

**C.** Recheck the grant basis and approval authority. Allow reassignment to an eligible manager.

### A2-Q03.32 — Which provisioning events are audited?

**C.** Record creation, approvals, delivery, resends, verification, refusals, revocation, activation and exceptions. Exclude passwords, OTPs and activation secrets from business logs.

```text
Staff record
├── No access needed · Keep local record only
└── Personal invitation
    ├── New user · Verify personal phone and activate
    ├── Existing user · Sign in and confirm membership
    └── Identity conflict · Hold for verification
```

HR and branch managers need explicit delegation. Their job titles alone do not grant provisioning rights.

## A2-Q04 — Organization membership

### A2-Q04.1 — Can one membership represent multiple relationships?

**B.** Manage concurrent relationships independently within one membership.

### A2-Q04.2 — Which relationships are supported?

**C.** Separate ownership, investment, employment, administration, representation, independent contracting, advisory and other configured relationships from authorization roles.

### A2-Q04.3 — Does membership have an identifier?

**C.** Assign a unique, independent ID stable throughout the membership lifecycle.

### A2-Q04.4 — Can membership exist without a business role?

**B.** Allow pending assignment or access only to permitted personal functions.

### A2-Q04.5 — How many organizations may one account join?

**C.** Set no fixed business cap. Support controls for unusual activity.

### A2-Q04.6 — When is membership established?

**C.** Identify the account first. Establish membership upon confirmed participation or completion of a valid relationship process.

### A2-Q04.7 — How are further invitations handled?

**C.** Reuse current membership and review additional relationships, assignments or rights separately.

### A2-Q04.8 — How are duplicate invitations handled?

**C.** Detect duplicate requests and reuse or update the existing request under control.

### A2-Q04.9 — Can a user request to join?

**C.** When enabled, an existing business account may request access through an organization-issued code or link. Require approval and individual confirmation. A QR code alone grants no access.

### A2-Q04.10 — Can an existing employee record be linked?

**B.** Verify and link the record, preserving prior employment history.

### A2-Q04.11 — How are duplicate employee records handled?

**C.** Warn and allow authorized review, primary record selection or controlled merging.

### A2-Q04.12 — Can one membership cover several units?

**C.** Allow multiple units within the organization according to each assignment and scope.

### A2-Q04.13 — Is a primary work unit required?

**C.** Allow an optional primary work unit for operational purposes without granting additional rights.

### A2-Q04.14 — Can assignment schedules differ?

**C.** Support individual start and end times, schedules and open-ended assignments.

### A2-Q04.15 — How are temporary postings handled?

**C.** Support requests, duration, work scope, approval and automatic expiry.

### A2-Q04.16 — How are permanent branch moves handled?

**C.** End the old assignment on the effective date, create the new one, adjust rights and preserve history.

### A2-Q04.17 — Can a person hold several positions?

**C.** Allow concurrent positions by scope and time with checks for conflicting responsibilities.

### A2-Q04.18 — Where do membership rights originate?

**C.** Track multiple grant sources with individual basis, scope and effective period.

### A2-Q04.19 — What happens when a relationship ends?

**C.** Revoke rights derived from it and reevaluate independent sources still in force.

### A2-Q04.20 — Does ownership or investment grant automatic access?

**C.** Create or activate access only when needed, authorized and appropriately confirmed.

### A2-Q04.21 — Must partner users have direct membership?

**C.** Distinguish A1-Q12 partner access from direct membership. Create direct membership only on independent grounds or for an approved need.

### A2-Q04.22 — Which states apply?

**C.** Track Pending Approval, Scheduled, Active, Suspended with reactivation, Expired, Terminated, Rejected and Cancelled before effectiveness separately from account, invitation, employment and assignment states.

### A2-Q04.23 — Can membership have a limited term?

**C.** Support fixed, indefinite and relationship-dependent terms.

### A2-Q04.24 — What if membership expires before an independent relationship?

**C.** Detect conflicts before expiry and resolve valid scope and timing without automatically extending rights beyond their basis.

### A2-Q04.25 — Can access be suspended partially?

**B.** Allow suspension by relationship, assignment, role, unit or authorized operational scope.

### A2-Q04.26 — Does a full membership suspension affect other organizations?

**B.** Limit suspension to the affected organization and retain valid relationships elsewhere.

### A2-Q04.27 — Can suspended membership resume automatically?

**C.** Configure by reason and recovery conditions. Recheck grant sources before reactivation and exclude expired rights.

### A2-Q04.28 — Can users request departure?

**C.** Allow exit requests, confirmation, responsibility review and handover according to relationship type.

### A2-Q04.29 — What must be reviewed on exit?

**C.** Check operational dependencies by role and responsibility. Reassign outstanding work without requiring continued access by a departed user.

### A2-Q04.30 — What happens to sessions on exit?

**C.** Revoke rights and invalidate affected sessions or organization contexts while preserving independent valid sessions.

### A2-Q04.31 — Can membership be deleted?

**C.** Delete only erroneous records never effective and without access or business data. Otherwise end membership and retain history per policy.

### A2-Q04.32 — What happens when a former member returns?

**C.** Reuse the applicable membership ID, record a new participation period, reconfirm and grant rights under current conditions.

### A2-Q04.33 — What if a returning employee is still an investor?

**B.** Reuse the current membership and add confirmed employment and new assignments.

### A2-Q04.34 — Who sees the list of organizations?

**C.** Users see their own list. Organizations see only their own scope. Exceptional support or review requires authorization and logging.

### A2-Q04.35 — Can effective rights be explained?

**C.** Show relationships, assignments, effective permissions, sources, terms and reasons within the viewer’s scope.

### A2-Q04.36 — What history is retained?

**C.** Record establishment, confirmation, assignments, scope changes, grants, suspension, restoration, handover, exit and rejoining.

#### Example · Partial exit

```text
U01 · Hà
├── M01 · Lá Tea
│   ├── LT-042 · CN03 manager through 30/06
│   └── G01 · Approved CN03 investment reports
└── M02 · Mây Coffee · CN01 cashier
```

On 01/07, Hà loses shift approval at CN03. Her investor access and CN01 work continue while independently valid.

## A2-Q05 — Login and authentication

### A2-Q05.1 — How do business users sign in across apps?

**C.** Centralize authentication on the platform and support single sign-on (SSO) across authorized applications. Check access separately for each app.

### A2-Q05.2 — Where can users sign in?

**C.** Support a shared portal, application-specific entry points and white-label sign-in pages.

### A2-Q05.3 — When is the organization selected?

**C.** Resolve the organization before or after authentication according to entry point and method.

### A2-Q05.4 — Can white-label apps share sign-in?

**C.** Use centralized business identity with controlled SSO and policy-based reauthentication. Keep customer identity separate.

### A2-Q05.5 — How do Platform Admins sign in?

**B.** Use a separate portal, privileged accounts, authentication policies and sessions.

### A2-Q05.6 — Which methods are supported?

**C.** Allow methods by account type, app and policy, including password login, OTP, email links, employee code with personal PIN, passkeys, QR confirmation, linked providers and enterprise SSO.

### A2-Q05.7 — Which phones and emails can be used?

**C.** Only verified identifiers enabled for login qualify.

### A2-Q05.8 — Can users enter several identifier types in one field?

**B.** Use one field for username, email or phone with deterministic format handling.

### A2-Q05.9 — Can usernames resemble email addresses or phone numbers?

**B.** Disallow formats easily confused with login emails or phone numbers.

### A2-Q05.10 — Is passwordless login supported?

**C.** Allow OTP, passkeys, magic links and other permitted passwordless methods according to policy.

### A2-Q05.11 — Is a traditional password required?

**B.** Allow alternatives when both authentication and recovery satisfy policy. The personal phone requirement remains.

### A2-Q05.12 — Can users authenticate with biometrics?

**B.** Support device and operating system biometrics with an appropriate authenticator.

### A2-Q05.13 — Can users sign in through third parties?

**B.** Support approved providers with verified account links.

### A2-Q05.14 — What if a first-time provider user lacks a business account?

**C.** Continue activation only with a valid invitation. Do not create an account otherwise.

### A2-Q05.15 — Is a matching provider email enough to link accounts?

**B.** Require login or proof of control of the existing account before linking.

### A2-Q05.16 — Can organizations use their own identity provider?

**B.** Support enterprise SSO with configured providers, scope and policies.

### A2-Q05.17 — What if corporate SSO access ends?

**C.** End the dependent login method and rights. Preserve valid independent relationships and methods.

### A2-Q05.18 — What if only one organization is eligible?

**B.** Enter it automatically if eligible and check access before opening an app.

### A2-Q05.19 — What if multiple organizations are eligible?

**C.** Support selection, last-used organization or a configured default according to context and policy.

### A2-Q05.20 — What if no membership is valid?

**C.** Allow limited personal profile, security and eligible join-request functions.

### A2-Q05.21 — How are deep links handled?

**C.** Retain the valid destination and check authentication, organization, permissions and resource state before opening it.

### A2-Q05.22 — What if application access is denied?

**C.** Deny entry with an appropriate notice and offer other authorized apps or organizations.

### A2-Q05.23 — When must users choose a branch?

**C.** Determine selection by app, task, device, permissions and eligible branch count.

### A2-Q05.24 — Which POS login methods are allowed?

**C.** Support multiple POS authentication methods under device and organization policy.

### A2-Q05.25 — Can an employee code be used at the shared portal?

**C.** Resolve the organization first and require appropriate authentication.

### A2-Q05.26 — How can staff switch POS operators quickly?

**C.** Authenticate the incoming person and verify assignment, permissions and working status before switching.

### A2-Q05.27 — Who takes over open orders?

**C.** Configure by order type, takeover rights, shift and handover process. Retain creator and subsequent operator history.

### A2-Q05.28 — Does signing in open a cash shift?

**C.** Keep sign-in and shift opening separate. Allow configured prompts to open a shift after login.

### A2-Q05.29 — How is a POS locked and unlocked?

**C.** Support quick lock, policy-based automatic lock, authenticated unlock and switching to another authorized operator.

### A2-Q05.30 — How does a manager approve a POS action?

**C.** The manager authenticates personally and approves only the specified action. The POS operator remains unchanged.

### A2-Q05.31 — What if important transaction details change?

**B.** Invalidate prior approval and require confirmation again.

### A2-Q05.32 — How is a self-service kiosk started?

**B.** Authorized staff sign in and open a restricted customer mode. Require staff reauthentication to return to administration.

### A2-Q05.33 — Who is credited for kiosk orders?

**B.** Distinguish the staff member opening the kiosk, receiving device, ordering customer and any order handler.

### A2-Q05.34 — How is a kitchen display used?

**C.** Authorized staff open a restricted kitchen display mode. Identify individual operators for actions requiring attribution.

### A2-Q05.35 — How do queue and customer displays operate?

**B.** Open or link them from authenticated staff sessions. Limit displayed data and exclude administrative controls.

### A2-Q05.36 — How do peripherals without login screens work?

**B.** Accept commands from authorized apps or connectors within authenticated operations without separate user accounts.

### A2-Q05.37 — What happens when the opening employee ends a shift?

**C.** Allow handover to authorized staff with a bounded transition. Stop the mode when authorization lapses.

### A2-Q05.38 — Can apps operate offline?

**C.** Support controlled offline operation only for eligible apps and activities.

### A2-Q05.39 — What if connectivity drops during a session?

**C.** Limit continued operation to eligible devices and the time and scope allowed by offline policy.

### A2-Q05.40 — Can users sign in offline after restarting the app?

**C.** Require previous online authentication, an authorized device and unexpired offline authorization.

### A2-Q05.41 — Can POS operators switch while offline?

**C.** Allow only approved employees with valid offline authentication eligibility for that device.

### A2-Q05.42 — Which functions are available offline?

**C.** Define an allowlist by app, role, device and risk.

### A2-Q05.43 — What if access is revoked while a device is offline?

**C.** Bound offline grants, revalidate immediately on reconnect, terminate invalid access and review offline transactions.

### A2-Q05.44 — How are login errors displayed?

**C.** Use generic responses before identity verification to avoid revealing whether an account exists.

### A2-Q05.45 — How are repeated failures handled?

**C.** Use risk-based attempt limits, delays, additional verification or temporary suspension.

### A2-Q05.46 — How are unusual sign-ins handled?

**C.** Evaluate risk and notify, request additional verification, restrict access or temporarily suspend as appropriate.

### A2-Q05.47 — When is reauthentication required?

**C.** Configure additional verification by operation, transaction value, role and risk.

### A2-Q05.48 — Are new device logins reported?

**C.** Apply notification policies by account type and risk. Mandatory notifications cannot be disabled by users.

### A2-Q05.49 — Which authentication events are retained?

**C.** Record events needed for review and incident handling, including outcomes, offline access and POS operator switches. Exclude passwords, PINs, OTPs and authentication secrets from business logs.

```text
POS · CN03
├── Operator switch · Hà locks, Nam authenticates and takes over
├── Refund approval · Lan approves one request, Nam remains operator
└── Offline restart · Check prior online authentication, device and grant validity
```

## A2-Q06 — Passwords, PINs and MFA

### A2-Q06.1 — Who sets password policy?

**C.** The platform sets minimum requirements. Organizations may impose stricter conditions.

### A2-Q06.2 — How many passwords does a multi-organization user have?

**A.** One shared platform account password when password authentication is used. The privileged Platform Admin account remains separate.

### A2-Q06.3 — What is the minimum password length?

**C.** Require 15 characters for single-factor passwords. Allow a minimum of 8 only when MFA always applies. Support lengths of at least 64 characters, spaces and Unicode.

### A2-Q06.4 — Are character combinations mandatory?

**C.** No. Prioritize length and check for weak, common or compromised passwords.

### A2-Q06.5 — When must a password change?

**C.** Require changes on suspected exposure, security incidents or valid remediation requests. Do not enforce periodic rotation.

### A2-Q06.6 — Are paste and password managers allowed?

**C.** Allow both with safeguards for shared devices.

### A2-Q06.7 — May an Organization Admin view or set employee passwords?

**C.** Admins may only initiate authorized resets. Users set their own passwords.

### A2-Q06.8 — How does a password change affect sessions?

**C.** Offer revocation of other sessions on voluntary change. Revoke old sessions after a forgotten password reset. Revoke all sessions and require reauthentication on suspected takeover. Apply offline limits to POS and recheck on reconnect.

### A2-Q06.9 — Where are personal PINs supported?

**C.** Support eligible business apps and devices such as POS, KDS, inventory and tableside terminals.

### A2-Q06.10 — What is the PIN scope?

**B.** One personal PIN per organization, usable at branches with valid assignments.

### A2-Q06.11 — How long is a PIN?

**C.** Require at least six digits, support longer policies and reject easily guessed PINs.

### A2-Q06.12 — May two employees have matching PINs?

**C.** Allow matches only after separately identifying the employee before PIN verification.

### A2-Q06.13 — When may a PIN be used?

**C.** Allow eligible business login, unlock, operator switching and action confirmation under policy. Sensitive actions may require stronger authentication.

### A2-Q06.14 — May a manager know an employee’s PIN?

**C.** Managers may only request a reset or revoke the PIN. Employees set their new PIN.

### A2-Q06.15 — What happens after repeated incorrect PINs?

**C.** Limit attempts, increase delays, temporarily suspend PIN access and require stronger authentication as needed. Assess scope before affecting other organizations.

### A2-Q06.16 — Can PINs work offline?

**C.** Only on authorized offline devices for previously authenticated staff with valid grants. Maintain retry limits offline and across restarts.

### A2-Q06.17 — Who must use MFA?

**C.** Require MFA for Platform Admins, Organization Admins, permission administrators and sensitive financial access. Apply policies based on HR data access, managerial duties, cashier device and risk, and service and bar staff operations. Customers may opt in or be required by risk.

### A2-Q06.18 — Which MFA methods are supported?

**C.** Classify by strength and eligibility. Support TOTP, user-verified passkeys, security keys, transaction-confirming push and risk-limited SMS OTP. Count only independent factors as MFA. Recovery codes restore access.

### A2-Q06.19 — Which MFA must Platform Admins use?

**C.** Require phishing-resistant authentication such as a user-verified passkey or suitable security key.

### A2-Q06.20 — Can users register multiple MFA methods?

**C.** Support primary and backup methods with policy limits.

### A2-Q06.21 — Can organizations tighten MFA requirements?

**C.** Allow stricter organization policies while enforcing platform minimums.

### A2-Q06.22 — What happens on organization switch?

**C.** Evaluate current assurance and step up if the destination policy is unmet.

### A2-Q06.23 — When is step-up required?

**C.** Configure by operation, permission, transaction value and risk. Cover login identifier, MFA and admin access changes, full CCCD display, personal data exports, payout account changes, large refunds, revenue, stock and debt adjustments, security settings and high-impact administration.

### A2-Q06.24 — How is access restored after losing an MFA phone?

**C.** Use a backup method, recovery code or controlled identity verification.

### A2-Q06.25 — How do recovery codes work?

**C.** Issue multiple single-use codes, display them at issuance and invalidate previous codes on regeneration.

### A2-Q06.26 — Can Organization Admins disable personal MFA?

**C.** Allow only authorized recovery assistance. Admins cannot directly disable platform-wide personal factors.

### A2-Q06.27 — What is required to change MFA?

**C.** Require sufficiently strong reauthentication or completed recovery, send notifications and record history.

### A2-Q06.28 — Which security events are recorded?

**C.** Record successes, failures, recovery, revocation and policy changes. Exclude passwords, PINs, OTPs, recovery codes and authentication secrets. Encrypt personal information under BR-427.

```text
Nam · Platform account
├── Mây Coffee · Personal PIN · CN01, CN02 with valid assignments
└── Lá Tea · Separate personal PIN · CN03
```
