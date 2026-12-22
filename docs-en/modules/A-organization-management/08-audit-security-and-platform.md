# A.8 — Audit, security and platform governance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 collects the questions other topics left to platform governance. It does not reopen what a log must exclude (BR-463, BR-515), support access (BR-535), emergency access (BR-536) or security blocks (BR-598).

| Topic | Question | Status |
|---|---|---|
| A8-Q01 | What is logged, who reads it and how long is it kept? | Confirmed · BR-613–BR-619 |
| A8-Q02 | Which roles run the platform, and how are recovery and ownership disputes handled? | Confirmed · BR-620–BR-626 |
| A8-Q03 | How are incidents, backups and service recovery handled? | Open |

## A8-Q01 — Audit logs · **V1 + Enhance**

### A8-Q01.1 — Who reads an organization's log?

**B.** Show log entries by role and scope, as listed below. Reading an entry about a transaction grants no right to open the full record or its reports. Platform staff read an organization's log only through BR-535 or BR-536.

| Reader | Content |
|---|---|
| Organization Admin | Sign-ins, rights, security, organization settings, exports, platform access |
| Brand Admin | Brand, menu and price changes in scope |
| Branch Manager | Item cancellations, refunds, shifts and pauses at the branch |
| Accountant | Changes to financial records in scope |
| Every user | Their own sign-in activity |

> **V1** · Existing roles by scope · **Enhance** · a dedicated auditor role

### A8-Q01.2 — Can a log entry be changed or deleted?

**B.** Nobody can change a log entry or delete it early, including Organization Admin and platform staff. Add a correction as a new entry. Entries are deleted only automatically at the end of their period, subject to holds.

> **V1**

### A8-Q01.3 — Which events are logged in V1?

**B.** Log a fixed list of important events, as shown below. Each entry follows BR-515 and names the person, time, scope and result. Each module adds its own important events to this list.

| Group | Events |
|---|---|
| Access | Sign-in, failure, password change, MFA added or removed |
| Rights | Grant, revocation, suspension, sole-administrator exception |
| Settings | Prices, items on sale, opening hours, currency |
| Money | Item cancellation, refund, shift difference, drawer movement, self-confirmation |
| Stock | Adjustment, receipt discrepancy, loss |
| Data | Sensitive field view, export, scheduled deletion, hold |
| Platform | Support access, emergency access, suspension, closing |

> **V1**

### A8-Q01.4 — How long are logs kept?

**B.** Keep access and security logs for 2 years. Keep the change history of a business record for as long as the record itself under BR-603. These periods await the same legal review. After an organization closes, BR-607 applies to its logs.

> **V1**

### A8-Q01.5 — What does an entry show about a change?

**B.** Show the old and new values, with personal data masked and L4 data replaced by a note that it changed. The examples below apply to every reader. The full value is never stored in the log.

| Change | Display |
|---|---|
| Item price | 30,000 → 3,000 VND |
| Personal phone | `******6789` → `******1234` |
| Citizen ID | Changed |

> **V1**

### A8-Q01.6 — Can a log be exported?

**B.** Only Organization Admin exports the log, for a chosen period and with separate verification. The export uses the same masking as the screen and is itself logged. Other readers view and filter on screen.

> **V1** · File export · **Enhance** · sending logs to external systems

### A8-Q01.7 — Which events send an alert?

**B.** Send the fixed alerts below to every Organization Admin. When an organization has only one administrator, also send them to the owner contact, because that account may be the one taken over. An alert contains no business data. Nobody in the organization can turn these alerts off.

| Alert | Example |
|---|---|
| Administrators | Organization Admin added or removed |
| Sign-in security | MFA removed or a new device on an administrator account |
| Exceptions | Sole-administrator exception used |
| Large actions | Full export or closing requested |
| Platform | Emergency access opened |

> **V1** · Fixed alerts · **Enhance** · alerts chosen by the organization and anomaly detection

## A8-Q02 — Platform staff, recovery and disputes · **V1 + Enhance**

### A8-Q02.1 — Which platform roles does V1 need?

**B.** Use three platform roles, as listed below, on accounts separate from business accounts (BR-272). One person may hold several roles, but every action that needs approval needs two different people. The platform must have at least two eligible people before launch.

| Role | May do | May not do |
|---|---|---|
| Platform Admin | Create, suspend and close organizations under the rules, propose staff | View business data by default or approve their own request |
| Support | Guide users, use granted support access | Change business data or open emergency access |
| Reviewer | Approve emergency access, recovery, data correction and staff appointments | Approve their own request |

> **V1** · Three roles · **Enhance** · regional support teams

### A8-Q02.2 — Who appoints platform staff?

**B.** A Platform Admin proposes a role change and a Reviewer who is another person approves it. Every platform account uses phishing-resistant MFA (BR-446). Revoke the access of a departing person on the same day. Create the first two accounts during deployment and record who approved them.

> **V1** · Two-person appointment · **Enhance** · temporary staff rights

### A8-Q02.3 — How is an organization recovered when its only administrator is lost?

**B.** The owner contact confirms through the verified phone or email. The platform matches the evidence below. A Platform Admin and a Reviewer who are two different people approve. Notify the former administrator and wait 24 hours, then grant the new administrator and revoke the former one. If the old account may be taken over, block it first under BR-598. If the owner contact cannot be reached or somebody objects, treat the case as a dispute under BR-624.

| Business type | Evidence to match |
|---|---|
| Company | Business registration and the representative's identity document |
| Household business | Household business registration and the owner's identity document |
| Individual | Identity document and details of earlier service payments |

> **V1** · Manual verified process · **Enhance** · case management tool

### A8-Q02.4 — Are copies of identity documents kept?

**B.** Use a copy only to check one case. Encrypt it as L4 data and limit it to the people handling that case. Delete it 30 days after the case closes. Keep only the document type, who checked it, the date and the result.

> **V1**

### A8-Q02.5 — What if two people claim to own the organization?

**B.** Freeze only the high-impact actions below and keep daily business running. The platform does not decide who owns the organization. Lift the freeze when the parties agree in writing or a competent authority decides. Opening or lifting a freeze needs two platform staff and is notified to every known party.

| Frozen | Still working |
|---|---|
| Changing the owner contact | Orders and payments |
| Full export | Stock work |
| Closing the organization | Staff assignments and ordinary role grants |
| Adding or removing an Organization Admin | Reports within existing rights |

> **V1**

### A8-Q02.6 — How is data damaged by a software fault corrected?

**B.** Write the correction and its reason, have a Reviewer who is another person approve it, test it on a copy and back up before running it. Record the number of records and the values before and after under BR-617. Notify each affected organization. Correct issued financial records with an adjusting entry and keep the original numbers.

> **V1**

### A8-Q02.7 — What if a user loses both phone and recovery codes?

**B.** Organization Admin confirms only that the person works there. Platform support verifies the identity, a Reviewer approves, and the system notifies the old phone and email. After 24 hours without an objection, reset the sign-in methods and end all earlier sessions. Organization Admin never resets a personal account directly (BR-453). A person without any organization goes through identity verification alone.

> **V1** · Assisted recovery · **Enhance** · electronic identity verification

## A8-Q03 — Incidents, backup and recovery · Open

The options below are proposals. Nothing here is a confirmed requirement. The times are service targets that need agreement with the technical design and the service terms.

| Code | Question | A | B | C |
|---|---|---|---|---|
| A8-Q03.1 | How are incidents ranked? | All treated the same | Three levels with a response time each | A full international framework from the start |
| A8-Q03.2 | How much recent data may be lost in the worst case? | Up to 24 hours | Up to 15 minutes | None at all |
| A8-Q03.3 | How fast must selling work again? | No commitment | Within 4 hours | Within a few minutes |
| A8-Q03.4 | How are backups protected? | On the same server | Encrypted, in a separate place with separate access, and restored as a test every 90 days | Copied by hand |
| A8-Q03.5 | How are organizations told about an outage? | They are not told | A status page outside the main system and a message to Organization Admins | By phone to each customer |
| A8-Q03.6 | What if personal data leaks? | Handled quietly | Affected organizations are told within 24 hours of confirmation, and authorities as the law requires | Told only when somebody asks |
| A8-Q03.7 | When does planned maintenance happen? | At any time | Announced 3 days ahead, between 02:00 and 05:00 | The system never stops |

Proposed levels for A8-Q03.1:

| Level | Example | First response |
|---|---|---|
| Critical | Data leak, data loss or no branch can sell | 1 hour, day and night |
| Major | One main function fails, such as closing shifts | 4 hours, 07:00–22:00 |
| Minor | A report column is misaligned | Next working day |

**Enhance** · Service commitments by plan, a standby system in another region, automatic failure switching and an independent security test programme.
