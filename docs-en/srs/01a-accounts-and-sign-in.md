# SRS · Part 1a · Accounts and sign-in

[SRS common part](00-common.md) · [Requirement map](traceability.md) · [BRD](../BRD.md) · [Database design](../database-design.md) · [Test cases](../tests/part-1a.md)

**Status: approved by the product owner, including SRS-1a.15.** Nothing has been built or tested. The mockups of these screens still need approval before coding (T1-Q04.4). Members, staff invitations and roles follow in part 1b.

## Goal

Platform staff sign in safely and create an organization. Its first administrator activates an account, signs in, sets up MFA and can recover access. After this part, an administrator reaches an empty business application.

## States

```text
Account      invited ──▶ active ──▶ locked ──▶ active
                                └──▶ closed

Invitation   sent ──▶ accepted
              ├──▶ declined
              ├──▶ expired ──▶ sent again (new link)
              └──▶ revoked

Session      open ──▶ ended (sign-out, idle limit, total limit, revoked)
```

## SRS-1a.1 — Platform staff sign in

- **Rules:** BR-272, BR-382, BR-445, BR-446, BR-458.
- **Before:** the person has an active platform account with a passkey or security key.
- **Steps:** open the separate Platform Admin address, enter the username, confirm with the passkey or key, see the list of organizations.
- **Errors:** a business account gets the general sign-in message. A lost key follows SRS-1a.13 with another Reviewer.
- **After:** a session of its own, 5 minutes idle and 4 hours in total. It never opens the business application.
- **Tests:** a business session calls a platform route and is refused.

## SRS-1a.2 — Platform roles

- **Rules:** BR-534, BR-620, BR-621.
- **Who:** Platform Admin proposes, a Reviewer who is another person approves.
- **Steps:** enter name, phone, email and role. The Reviewer sees the request, then approves or refuses with a reason. The person receives an invitation and registers a passkey or key.
- **Errors:** the requester cannot approve. The system names the missing second person when there is none.
- **After:** access starts at approval. Removing a role ends all platform sessions of that person.
- **First two accounts:** created during deployment by a command that records both names and who approved them. The command stops working once two accounts exist.
- **Tests:** one person with all three roles proposes and tries to approve. It is refused.

## SRS-1a.3 — Create an organization

- **Rules:** BR-815, BR-02, BR-05, BR-06, BR-310, BR-316, BR-465, BR-526, BR-534, BR-634.
- **Who:** Platform Admin.
- **Fields:**

| Field | Required | Limit |
|---|:---:|---|
| Organization name | Yes | 100 characters |
| Business type | Yes | Individual, household business, company, other |
| First brand and branch | No | Both names or neither |
| Owner contact: name, phone, email | Yes | The person BR-526 describes |
| First administrator: full name, phone, email | Yes | Both in a valid form, not verified (BR-815) |
| Username of the administrator | Yes | SRS-1a.15 |

- **Steps:** enter the data, check the summary, create. The system creates the organization, the first brand and branch as drafts when named, and the invitation.
- **Errors:** a username in use is named as such. When the email already belongs to an account, the screen says only that the invitation was created (BR-258), and the person accepts with the existing account.
- **After:** the organization has no active administrator until the invitation is accepted. The list shows this state. Platform Admin sees name, state, administrator contacts and technical counts, and no business data.
- **Tests:** create with and without a first branch. The results are one brand with one draft branch, or none.

## SRS-1a.4 — Activate a new account

- **Rules:** BR-252, BR-279, BR-317, BR-318, BR-320, BR-322, BR-324, BR-326, BR-327, BR-328, BR-330, BR-430, BR-431, BR-444, BR-634, BR-815.
- **Before:** the link is valid, unused and not revoked.
- **Steps:**
  1. Open the link. See the organization, the role, the inviter and the username.
  2. Accept, decline or report "This is not me".
  3. Check the phone and email and correct them when needed. No code is sent (BR-815).
  4. Enter the full name and display name.
  5. Set a password.
  6. Set up MFA when the role needs it (SRS-1a.7).
  7. Agree to the terms of use and finish.
- **Errors:** an expired, used or revoked link gives one message and advises asking the inviter for a new one. When the email belongs to another account, the screen asks to sign in with that account (SRS-1a.5).
- **After:** the account, the membership and the role become active together. Leaving earlier activates nothing. The inviter sees who accepted and when, and can revoke access at once.
- **Risk accepted for V1:** whoever holds a valid link can activate it. The short periods, the single use and the notice to the inviter limit this.
- **Tests:** somebody else has used the link. Lan's attempt is refused, and the inviter sees the acceptance.

## SRS-1a.5 — Accept with an existing account

- **Rules:** BR-245, BR-331, BR-335.
- **Steps:** open the link, choose "I already have an account", sign in, see the invitation, accept or decline.
- **Errors:** the signed-in account does not carry the invited email. The system refuses and offers to report a wrong recipient.
- **After:** a new membership. Password, MFA and other organizations stay unchanged.
- **Tests:** Hà works at Mây Coffee and accepts Lá Tea. One account has two memberships.

## SRS-1a.6 — Sign in to the business application

- **Rules:** BR-251, BR-254, BR-255, BR-378, BR-379, BR-383, BR-384, BR-385, BR-386, BR-398, BR-421, BR-422, BR-423, BR-426, BR-429, BR-433, BR-463, BR-815.
- **Fields:** the username, and the password with buttons to show and paste.
- **Steps:** enter both. When MFA is active, enter the 6-digit code or a recovery code. Continue to SRS-1a.8.
- **Errors:** an unknown identifier and a wrong password give the same message, "Thông tin đăng nhập không đúng.", in about the same time. After too many failures the screen shows how long to wait. A locked account gets the same message, and its owner is notified by email.
- **After:** a new session. A sign-in from a new device sends a notice. A valid link opened before sign-in is opened afterwards when the rights allow it.
- **Tests:** `Ha.Nguyen` and `ha.nguyen` open the same account. The email and the phone get the general message.

## SRS-1a.7 — Set up MFA and recovery codes

- **Rules:** BR-444, BR-445, BR-449, BR-451, BR-452, BR-454, BR-455, BR-520.
- **Steps:** verify the password, scan the code with a TOTP application or type the key, enter a current code, save the recovery codes and confirm that they are saved.
- **Errors:** a wrong code changes nothing. A code that was already used is refused.
- **After:** the owner is notified. Recovery codes are shown once. A new set makes the old one useless. MFA required by a role cannot be removed, only replaced.
- **When a role newly needs MFA:** the next request opens the setup before the protected function.
- **Tests:** an unused code from a replaced set is refused.

## SRS-1a.8 — Choose and switch the organization

- **Rules:** BR-01, BR-380, BR-395, BR-396, BR-397, BR-399, BR-457, BR-461, BR-513.
- **Steps:** with one usable organization it opens at once. With several, the last one opens, and the top bar offers the others.
- **Switching:** all tabs of the session switch. A tab with unsaved input warns first. An old tab must reload before the next action.
- **Without any organization:** the person sees only the own profile, security and invitations.
- **Errors:** a stricter time limit in the new organization may ask for sign-in again.
- **Tests:** an edit started for Mây Coffee is sent after switching to Lá Tea. The server refuses it.

## SRS-1a.9 — Separate verification

- **Rules:** BR-424, BR-449, BR-450, BR-511, BR-512, BR-514, BR-813.
- **Steps:** the user chooses an action from the fixed list. A window names the exact action and asks for the MFA code, or the passkey for platform staff. The action then runs.
- **Reuse:** exports in the same group and scope may reuse it for 5 minutes. A change to accounts or rights is verified every time.
- **Errors:** when the content, rights or session changed meanwhile, the server refuses and nothing is saved. A user without MFA sets it up first.
- **Tests:** the appointee is changed after verification. It is refused.

## SRS-1a.10 — Session limits and sign-out

- **Rules:** BR-273, BR-274, BR-435, BR-456, BR-458, BR-459, BR-460, BR-461, BR-513, BR-813.
- **Behavior:** the strictest active right sets the limit. Automatic updates do not count as activity. The warning appears before the limit, and "Stay signed in" extends only the idle limit.
- **Sign-out:** "Sign out" ends this session. "Sign out everywhere" ends all, including this one, after a confirmation.
- **After the limit:** sign in again on the same screen. Input is kept only for the same person, organization and rights.
- **Tests:** a preparation screen that only updates itself reaches the idle limit and asks for sign-in.

## SRS-1a.11 — Change or recover the password

- **Rules:** BR-329, BR-421, BR-425, BR-428, BR-430, BR-431, BR-432, BR-434, BR-435, BR-451.
- **Change:** verify under SRS-1a.9, or with the current password when the account has no MFA, enter the new password, and choose whether to end other sessions.
- **Forgotten:** enter the username. The answer is always "Nếu tài khoản tồn tại, mã đã được gửi." Enter the code sent to the email on file, then the MFA or a recovery code when MFA is active, then the new password. All earlier sessions end.
- **Started by an administrator:** the administrator only starts the sending. The code goes to the person.
- **After:** a notice to the email on file.
- **Tests:** a person who reads the email but has no MFA code cannot finish.

## SRS-1a.12 — Own profile and identifiers

- **Rules:** BR-244, BR-250, BR-263, BR-270, BR-276, BR-278, BR-281, BR-282, BR-286, BR-287, BR-292, BR-306, BR-454, BR-815.
- **Fields:** full name, display name and phone can be changed at once. Email and password need verification. The username is read only.
- **Change the email:** verify, enter the new value and save. The old email receives a notice.
- **Errors:** when the new value belongs to another account, the screen says that it cannot be used and offers help. It does not name the account.
- **After:** the history shows masked values. Records of organizations keep their own names (BR-276).
- **Tests:** the email is changed. The old address receives a notice, and the next code goes to the new one.

## SRS-1a.13 — Assisted recovery

- **Rules:** BR-323, BR-337, BR-451, BR-453, BR-454, BR-620, BR-626.
- **Before:** the person has neither the MFA application nor a recovery code.
- **Steps:** Organization Admin confirms only that the person works there. Support checks the identity and records the kind of proof. A Reviewer approves. The system notifies the old email and waits 24 hours. The person then sets new sign-in methods.
- **Errors:** an objection during the wait stops the request and locks nothing else.
- **After:** all earlier sessions end. Copies of documents are not stored in part 1a; staff record only the kind, checker, date and result.
- **Tests:** the real Hà objects from the old email. The methods stay unchanged.

## SRS-1a.14 — Security history and alerts

- **Rules:** BR-425, BR-426, BR-455, BR-463, BR-613, BR-617, BR-618, BR-619.
- **Own history:** every user sees sign-ins, failures, changes and sign-outs of the own account.
- **Organization:** Organization Admin filters by time, person and event, and exports after separate verification.
- **Alerts:** the fixed list in BR-619 goes to all administrators, and to the owner contact when there is only one.
- **Never shown:** passwords, codes, full phone numbers and full email addresses.
- **Tests:** the MFA of the only administrator is replaced. The owner contact is notified.

## Rule references without their own function

BR-336 sets the states above. BR-328 and BR-329 do not apply in V1 (BR-815).

## SRS-1a.15 — Confirmed decisions and values

| Code | Question | Decision |
|---|---|---|
| SRS-1a.15.1 | How are phone and email verified? | Not in V1. Both are required fields (BR-815) |
| SRS-1a.15.2 | Which password length do staff without MFA use? | 15 characters, with the advice to use several words. Staff who turn on MFA may use 8 (BR-430) |

| Code | Topic | Value |
|---|---|---|
| SRS-1a.15.3 | Codes by email | 6 digits, valid 5 minutes, 5 tries, new code after 60 seconds, at most 5 in an hour |
| SRS-1a.15.4 | Wrong passwords | After 5 failures wait 1 minute, doubling up to 15 minutes. Recovery stays possible |
| SRS-1a.15.5 | Recovery codes | 10 codes in a set |
| SRS-1a.15.6 | Username | 4 to 30 characters: lowercase letters without accents, digits and dots. Starts with a letter |
| SRS-1a.15.7 | Password length limit | 128 characters |
| SRS-1a.15.8 | Resending an invitation | At most 5 times in 24 hours |
