# A.8 — Audit, security and platform governance

[BRD](../../BRD.md) · [V1 / Enhance](../../release-scope.md)

A.8 collects the questions other topics left to platform governance. It does not reopen what a log must exclude (BR-463, BR-515), support access (BR-535), emergency access (BR-536) or security blocks (BR-598).

| Topic | Question | Status |
|---|---|---|
| A8-Q01 | What is logged, who reads it and how long is it kept? | Confirmed · BR-613–BR-619 |
| A8-Q02 | Which roles run the platform, and how are recovery and ownership disputes handled? | Confirmed · BR-620–BR-626 |
| A8-Q03 | How are incidents, backups and service recovery handled? | Confirmed · BR-627–BR-633 |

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

**B.** Send the fixed alerts below to every Organization Admin. When an organization has only one administrator, also send them to the owner contact, because that account may be the one taken over. An alert contains no business data. Nobody in the organization can turn these alerts off. Alerts go to the verified email (BR-815).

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

**B.** Use three platform roles, as listed below, on accounts separate from business accounts (BR-272). One person may hold several roles, but every action that needs approval needs two different people. The platform must have at least two eligible people before launch. BR-803 assigns incidents, maintenance and restore tests.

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

**B.** The owner contact confirms through the verified phone or email. The platform matches the evidence below. A Platform Admin and a Reviewer who are two different people approve. Notify the former administrator and wait 24 hours, then grant the new administrator and revoke the former one. If the old account may be taken over, block it first under BR-598. If the owner contact cannot be reached or somebody objects, treat the case as a dispute under BR-624. BR-806 covers a dispute freeze during the wait. BR-815 limits the contact to the email in V1.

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

**B.** Freeze only the high-impact actions below and keep daily business running. The platform does not decide who owns the organization. Lift the freeze when the parties agree in writing or a competent authority decides. Opening or lifting a freeze needs two platform staff and is notified to every known party. BR-635 sets the evidence and time limit.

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

**B.** Organization Admin confirms only that the person works there. Platform support verifies the identity, a Reviewer approves, and the system notifies the old phone and email. After 24 hours without an objection, reset the sign-in methods and end all earlier sessions. Organization Admin never resets a personal account directly (BR-453). A person without any organization goes through identity verification alone. BR-815 limits the notice to the email in V1.

> **V1** · Assisted recovery · **Enhance** · electronic identity verification

## A8-Q03 — Incidents, backup and recovery · **V1 + Enhance**

### A8-Q03.1 — How are incidents ranked?

**B.** Rank each incident at one of the three levels below. A first response means that a named person has taken the incident and reported its status, not that it is fixed. The critical level needs an on-call rota before launch.

| Level | Example | First response |
|---|---|---|
| Critical | Data leak, data loss or no branch can sell | 1 hour, day and night |
| Major | One main function fails, such as closing shifts | 4 hours, 07:00–22:00 |
| Minor | A report column is misaligned | Next working day |

> **V1** · Three levels · **Enhance** · service commitments by plan

### A8-Q03.2 — How much recent data may be lost in the worst case?

**B.** At most 15 minutes. Tell each affected organization which period was lost so that branches can add late entries under BR-582. Technical design must confirm this target before it appears in the service terms.

> **V1**

### A8-Q03.3 — How fast must selling work again?

**B.** Restore orders, payments and shifts within 4 hours. Reports and exports may return later. Branches use paper meanwhile. When an outage passes a business day, the platform extends the late-entry limit in BR-582 for the affected branches. Technical design must confirm this target before it appears in the service terms.

> **V1** · Restore within 4 hours · **Enhance** · standby system in another region

### A8-Q03.4 — How are backups protected?

**B.** Encrypt backups and keep them in a separate place, with access separate from the main system. Restore one as a test every 90 days and record the time it took and the data recovered. Backups expire under BR-608.

> **V1** · Separate tested backups · **Enhance** · independent security test programme

### A8-Q03.5 — How are organizations told about an outage?

**B.** Publish status on a page hosted outside the main system. Message Organization Admins when a critical or major outage starts and ends. After a critical incident, share its cause and the prevention steps within 5 working days.

> **V1**

### A8-Q03.6 — What if personal data leaks?

**B.** Within 24 hours of confirming a leak, tell each affected organization which data and period are involved, what has been done and what it should do. Notify authorities and individuals within the legal deadline. Counsel confirms the deadline and who must notify before launch. Give the organization the information it needs to inform its employees and customers.

> **V1**

### A8-Q03.7 — When does planned maintenance happen?

**B.** Announce it 3 days ahead and run it between 02:00 and 05:00 Vietnam time. Tell branches that sell during that window separately so they can prepare paper orders. Urgent security fixes may run earlier, with notice as soon as possible.

> **V1**

## A.8 review decisions · **V1**

These decisions close the cases found in the [A.8 review](../../A8-review.md). See also the [group A summary](../../A-summary.md).

### A8-R01 — How long is an invitation valid?

**B.** An invitation for ordinary roles is valid for 7 days. An invitation for Organization Admin or a role that is sensitive under BR-508 is valid for 24 hours. When one invitation carries both kinds, use 24 hours. A resend starts a new period and cancels the old link.

> **V1**

### A8-R02 — Can a dispute freeze be abused?

**B.** Freeze under BR-624 only when the claimant provides initial evidence of the kinds listed in BR-622. The freeze ends after 30 days unless a party shows that an agreement, a lawsuit or an authority's review is in progress. Each extension lasts at most 30 days and needs the same proof. Starting, extending and ending a freeze need two platform staff.

> **V1**

### A8-R03 — In what order is V1 built?

**B.** Build V1 in the three stages below. V1 is complete only after stage 3, and no V1 decision moves to Enhance because of its stage. Safeguards needed for real customer data belong to stage 1: tenant isolation, encryption, MFA, scoped permissions, logs and tested backups. Until stage 3, platform staff handle export, deletion and closing requests by a written two-person procedure. Each later module assigns its V1 work to a stage.

| Stage | Goal | Main content |
|---|---|---|
| 1 | One café sells for a full day | Setup, accounts, MFA, roles, menu, prices, orders, payments, shifts, encryption, logs, backups |
| 2 | A chain runs several branches | Warehouses, supply requests, several brands, delegation, transfers between branches, archiving |
| 3 | The platform serves many organizations | Support access, full export, suspension, closing, automatic retention, status page |

> **V1**

### A8-R04 — Which platform role handles incidents, maintenance and restore tests?

**B.** The on-call person, who may hold any platform role, takes an incident and updates it (BR-627). Platform Admin publishes the status and plans maintenance (BR-631, BR-633). When no Platform Admin is available during an incident, the on-call person may publish the status, and the log shows it. Platform Admin records each restore test, and a Reviewer who is another person confirms the result (BR-630). This extends BR-620.

> **V1**

### A8-R05 — What happens to the closing wait during a freeze?

**B.** When a dispute freeze starts during the 30-day wait in BR-601, the wait pauses. After the freeze ends, it continues with the days that were left. The organization stays read-only meanwhile, and the notice of the freeze tells every known party the days left. This amends BR-601 and belongs to build stage 3.

> **V1**

### A8-R06 — Does a freeze delay closing for an unpaid fee?

**B.** A dispute freeze delays closing for an unpaid fee or an ended trial. The organization stays read-only, the periods in BR-612 and BR-802 pause, and they continue after the freeze. The debt remains, and paying it restores normal use even during the freeze. This amends BR-612 and belongs to build stage 3.

> **V1**

### A8-R07 — What happens to an administrator recovery during a freeze?

**B.** A dispute freeze that starts during the 24-hour wait in BR-622 stops the recovery request. No administrator is added or removed. After the dispute, a new request needs a new confirmation by the owner contact and a new approval by two people. A security block of a stolen account under BR-598 stays in force. This amends BR-622 and belongs to build stage 3.

> **V1**

### A8-R08 — Can a restricted organization request closing?

**B.** An organization that is read-only because of an overdue fee or an ended trial may request closing under BR-599. It may also complete the remaining work in BR-590, but no new sale. Refuse the request during a dispute freeze (BR-624) or while the whole organization is blocked for security (BR-598), and show the reason. This keeps BR-600, under which an unpaid fee does not block closing, and belongs to build stage 3.

> **V1**

### A8-R09 — Does emergency access replace granted support access?

**B.** Emergency access (BR-536) and support access granted by the organization (BR-535) exist side by side. Each keeps its own person, scope, end time and log, and ending one does not end the other. A person with both sees which access applies to each view. The organization sees both and may revoke only the access that it granted. This work belongs to build stage 3.

> **V1**
