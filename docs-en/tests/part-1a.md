# Test cases · Part 1a · Accounts and sign-in

[Test method](README.md) · [Requirement map](../srs/traceability.md) · [SRS part 1a](../srs/01a-accounts-and-sign-in.md)

**Status: draft for review by the product owner.** No test has been written or run.

107 test cases cover all 103 rules of this part.

## Platform staff · SRS-1a.1–1a.2

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.01 | BR-272, BR-382 | API | A business session is open | A platform route is called | Refused, and no organization data returns |
| TC-1a.02 | BR-445, BR-446 | API | A platform account has no passkey | It signs in with a password and a TOTP code | Refused |
| TC-1a.03 | BR-446 | Browser | A platform account has a passkey | The person confirms with it | The list of organizations opens |
| TC-1a.04 | BR-620, BR-621 | API | One person holds all three platform roles | The person proposes a role and approves it | The approval is refused |
| TC-1a.05 | BR-621 | API | A role request is waiting | Another Reviewer approves it | Access starts at approval and both names are logged |
| TC-1a.06 | BR-621 | API | A platform role is removed | The person sends the next request | Refused, and all platform sessions have ended |
| TC-1a.07 | BR-621 | Database | Two platform accounts exist | The deployment command runs again | It stops without creating an account |
| TC-1a.08 | BR-534 | API | Mây Coffee has branches and sales | Platform Admin opens it | Name, state, contacts and counts return, but no revenue field |

## Creating an organization · SRS-1a.3

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.09 | BR-05, BR-06 | API | Only the required fields are filled | A household business is created | No brand and no branch exist |
| TC-1a.10 | BR-06 | API | The first brand and branch are named | The organization is created | One brand and one draft branch exist |
| TC-1a.11 | BR-06 | API | Only the brand name is filled | It is submitted | Refused, and nothing is created |
| TC-1a.12 | BR-02, BR-310, BR-465 | API | A new organization has one administrator | Platform Admin tries to create a cashier | Refused |
| TC-1a.13 | BR-316, BR-815 | API | The administrator has a phone but no email | It is submitted | Refused at the email field |
| TC-1a.14 | BR-526, BR-815 | API | An owner contact is entered | The organization is created | The contact has no access and shows as not yet checked |
| TC-1a.15 | BR-254, BR-815 | API | The invited email belongs to an active account | The organization is created | The answer equals that for an unknown email |
| TC-1a.16 | BR-318, BR-255 | API | "lan.mc" exists in another organization | It is assigned again | Refused with a message at the username field |
| TC-1a.17 | BR-386 | Unit | The names "0912345678", "ha@moc", "1lan", "lan" and "Lan.mc" | Each is checked | All are refused, while "lan.mc" is accepted |

## Activation · SRS-1a.4–1a.5

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.18 | BR-320, BR-322, BR-634 | API | An administrator invitation was sent 23 hours 59 minutes ago | It is opened | It works |
| TC-1a.19 | BR-322, BR-634 | API | The same invitation is 24 hours and 1 minute old | It is opened | Refused with the general link message |
| TC-1a.20 | BR-634 | Unit | One invitation carries an ordinary and a sensitive role | Its period is calculated | 24 hours |
| TC-1a.21 | BR-323 | API | An invitation is sent again | The first link is opened | Refused, while the second works |
| TC-1a.22 | BR-323 | API | An invitation was sent again 5 times in 24 hours | It is sent a sixth time | Refused with the time of the next try |
| TC-1a.23 | BR-324 | API | An invitation is revoked | Its link is opened a second later | Refused |
| TC-1a.24 | BR-326, BR-815 | API | Somebody has used Lan's link | Lan opens it | Refused with the advice to ask the inviter, who sees the name and time of the acceptance |
| TC-1a.25 | BR-326 | API | Two people open the same link at once | Both finish | One account is activated and the other is refused |
| TC-1a.26 | BR-252, BR-317 | API | The phone is empty | Activation is finished | Refused at the phone field |
| TC-1a.27 | BR-328, BR-815 | API | A phone and an email are entered | Activation is finished | The account is active without any code, and both show as not verified |
| TC-1a.28 | BR-279, BR-282, BR-281 | API | Only the required profile fields are filled | Activation is finished | "Nguyễn Thu Hà" and "Hà" are saved exactly |
| TC-1a.29 | BR-327, BR-434 | API | Activation is finished | Answers, logs and messages are searched | The password appears nowhere |
| TC-1a.30 | BR-330 | API | The person stops after the password step | Sign-in is tried | Refused, and the valid link continues later |
| TC-1a.31 | BR-330, BR-444 | Browser | The role is Organization Admin | The person skips MFA | Activation cannot be finished |
| TC-1a.32 | BR-331, BR-335, BR-01 | API | Hà has an account at Mây Coffee | Hà signs in and accepts Lá Tea | One account has two memberships and the password is unchanged |
| TC-1a.33 | BR-331 | API | Nam is signed in | Nam accepts an invitation sent to Hà | Refused, with "wrong recipient" offered |
| TC-1a.34 | BR-336, BR-337 | API | An invitation expires | The administrator opens the list | The state is expired and the account elsewhere stays active |
| TC-1a.35 | BR-336 | API | The email service refuses a message | The administrator opens the list | The invitation shows that delivery failed |
| TC-1a.36 | BR-245, BR-254, BR-815 | API | Hà has an active account | A second account with the same email is activated | Refused, with the request to sign in with the existing account |

## Sign-in · SRS-1a.6

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.37 | BR-251, BR-385, BR-815 | API | The account "ha.nguyen" has an email and a phone | Sign-in uses "Ha.Nguyen", the email and the phone | The first works, and the others get the general message |
| TC-1a.38 | BR-329, BR-815 | API | Hà's email was changed | Recovery is started with the username | The code goes only to the new email |
| TC-1a.39 | BR-287, BR-384, BR-815 | Database | A phone and an email were saved | The contacts are read | Neither is marked as verified or allowed for sign-in |
| TC-1a.40 | BR-421 | API | An unknown name and a wrong password | Both are tried 50 times | The message is equal and the average times differ by less than 50 ms |
| TC-1a.41 | BR-422 | API | A password was wrong 5 times | The right password is sent at once | Refused with a wait of 1 minute, and it works after that |
| TC-1a.42 | BR-422 | Unit | Failures continue | The wait is calculated | 1, 2, 4, 8, 15 and 15 minutes |
| TC-1a.43 | BR-422 | API | The account must wait | Recovery by email is started | It works |
| TC-1a.44 | BR-423 | API | Hà signs in on a new device | The sign-in succeeds | One notice goes to the email on file |
| TC-1a.45 | BR-433 | Browser | A password was pasted and shown | The page is left and opened again | The field is empty and hidden |
| TC-1a.46 | BR-378, BR-379, BR-383 | Browser | The business address is open | The page is inspected | There is one form without outside providers, email link or PIN |
| TC-1a.47 | BR-398 | Browser | A link to a page was opened before sign-in | Sign-in succeeds | The page opens when the right exists, otherwise a notice appears |
| TC-1a.48 | BR-426, BR-455, BR-463 | API | Sign-in fails and then succeeds | The log is read | Both are there without password or code |
| TC-1a.49 | BR-273, BR-274 | API | Two people use one tablet in turn | Each performs an action | The log names the right person each time |
| TC-1a.50 | BR-270, BR-272 | API | A customer calls the registration address | The request arrives | `not_found`, because no such function exists |

## MFA · SRS-1a.7

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.51 | BR-444, BR-520 | API | Lan receives a sensitive option | The next request arrives | The setup is required before the protected function |
| TC-1a.52 | BR-445 | API | Setup was started | A wrong code is entered | MFA stays off |
| TC-1a.53 | BR-445 | API | A TOTP code was used | The same code is used again within its period | Refused |
| TC-1a.54 | BR-452 | API | A set of 10 recovery codes exists | One is used twice | The first use works and the second is refused |
| TC-1a.55 | BR-452 | API | A new set is created | An unused code of the old set is used | Refused |
| TC-1a.56 | BR-452, BR-455 | Database | Recovery codes were created | The database is read | Only one-way values are stored |
| TC-1a.57 | BR-451 | Browser | The TOTP application is lost | A recovery code is used | The person is signed in and is told how many codes remain |
| TC-1a.58 | BR-453 | API | Lan is administrator | Lan tries to remove Hà's MFA | No such route exists, and the call is refused |
| TC-1a.59 | BR-454 | API | Hà replaces the TOTP application | The change is saved | The old one stops working and a notice is sent |
| TC-1a.60 | BR-444 | API | A role requires MFA | The person removes MFA | Refused, while replacing it works |

## Organization and session · SRS-1a.8, 1a.10

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.61 | BR-395 | Browser | Nam has one organization | Nam signs in | It opens without a choice |
| TC-1a.62 | BR-380, BR-396 | Browser | Hà last used Lá Tea | Hà signs in | Lá Tea opens and Mây Coffee is offered |
| TC-1a.63 | BR-397 | API | Hà's last membership has ended | Hà signs in | Profile and security work, and every business route is refused |
| TC-1a.64 | BR-399 | Browser | Hà opens a link to a work area without rights | The page loads | A notice appears with a way to an allowed area |
| TC-1a.65 | BR-457 | API | An edit was started in Mây Coffee | The session switches to Lá Tea and the edit is sent | Refused, and nothing changes in either organization |
| TC-1a.66 | BR-457 | Browser | A tab holds unsaved input | Another tab switches the organization | The first tab warns and must reload |
| TC-1a.67 | BR-456 | API | Hà is signed in on a laptop | Hà signs in on a phone | Both sessions work |
| TC-1a.68 | BR-458 | Unit | Activity ended 14:59, 15:00 and 15:01 minutes ago for an administrator | The session is checked | Open, ended, ended |
| TC-1a.69 | BR-458, BR-813 | Unit | A person has only branch approval options | The limits are calculated | 30 minutes and 12 hours |
| TC-1a.70 | BR-458, BR-813 | Unit | The same person also becomes Accountant | The limits are calculated | 15 minutes and 8 hours |
| TC-1a.71 | BR-458 | API | Only automatic updates arrive for 31 minutes | The next update arrives | The session has ended |
| TC-1a.72 | BR-458 | API | A session is used without a break | The total limit passes | The session ends |
| TC-1a.73 | BR-459 | Browser | 2 minutes remain | The person chooses "Stay signed in" | The idle limit starts again and the total limit stays |
| TC-1a.74 | BR-459 | Browser | A session ended with input on the screen | Another person signs in | The input is gone |
| TC-1a.75 | BR-460 | API | Two sessions are open | "Sign out" and later "Sign out everywhere" are used | First one session ends, then all |
| TC-1a.76 | BR-461 | API | A membership at Mây Coffee ends | The next requests arrive | Mây Coffee is refused and Lá Tea works |
| TC-1a.77 | BR-513 | API | Nam signed in 9 hours ago as staff | Nam opens the administrator functions | A new sign-in is required |

## Separate verification · SRS-1a.9

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.78 | BR-511 | API | An export was verified at 09:00 | Exports are asked at 09:04:59 and 09:05:01 | The first works and the second needs a new code |
| TC-1a.79 | BR-511 | API | A verification was made for CN01 | It is used for CN02 | Refused |
| TC-1a.80 | BR-512 | API | The appointment of Nam was verified | The request names Hà instead | Refused |
| TC-1a.81 | BR-514 | API | A right is revoked between the code and the action | The action runs | Refused, and nothing is saved |
| TC-1a.82 | BR-424, BR-450 | API | The fixed list of verified actions | Each is called without verification | Each answers `verify_again` |
| TC-1a.83 | BR-449 | API | A session has no MFA | The page for roles is opened | Verification is required first |
| TC-1a.84 | BR-813 | API | Lan signed in with MFA at 07:00 | Lan approves 20 cancellations by noon | No further code is asked |

## Password and recovery · SRS-1a.11, 1a.13

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.85 | BR-430 | Unit | Passwords of 14, 15, 128 and 129 characters without MFA | Each is checked | Refused, accepted, accepted, refused |
| TC-1a.86 | BR-430 | Unit | A password of 8 characters | It is checked with and without MFA | Accepted and refused |
| TC-1a.87 | BR-431 | Unit | "123456789012345" and "ba con meo uong tra" | Each is checked | Refused and accepted |
| TC-1a.88 | BR-432 | API | A password is marked as exposed | The person signs in | A new password is required before anything else |
| TC-1a.89 | BR-435 | API | Two sessions are open | The password is changed with "end other sessions" | Only the current session remains |
| TC-1a.90 | BR-435 | API | Two sessions are open | A forgotten password is reset | Both sessions end |
| TC-1a.91 | BR-421 | API | An unknown and a known name | Recovery is started for each | The answers are equal and one email is sent |
| TC-1a.92 | BR-434 | API | Lan starts a reset for Hà | The answer and the log are read | Neither shows the code, and it goes only to Hà |
| TC-1a.93 | BR-428, BR-429 | API | Hà works in two organizations | The password is changed | The new one works in both, and no organization has its own rule |
| TC-1a.94 | BR-451, BR-435 | API | MFA is active | A reset uses only the email code | Refused until the MFA or a recovery code is given |
| TC-1a.95 | BR-626, BR-453 | API | A recovery request was approved | 23 hours and 59 minutes have passed | The methods cannot be changed yet |
| TC-1a.96 | BR-626 | API | A recovery request is waiting | The person objects through the old email | The request stops and the methods stay |
| TC-1a.97 | BR-626, BR-620 | API | Support checked the identity | The same person approves | Refused |

## Profile, history and alerts · SRS-1a.12, 1a.14

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-1a.98 | BR-244, BR-250 | API | Hà changes the name and the email | The account is read | The identifier is unchanged |
| TC-1a.99 | BR-276, BR-278 | API | HR changes the employee record | The personal profile is read | Unchanged, and it has no address or citizen ID field |
| TC-1a.100 | BR-292, BR-306 | API | Hà changes the email after verification | The change is saved | The old email receives a notice, and the history shows masked values |
| TC-1a.101 | BR-263, BR-254 | API | The new email belongs to Nam | Hà enters it | Refused without naming the account |
| TC-1a.102 | BR-286 | Browser | An account has no photo | The top bar is shown | It shows the first letter of the display name |
| TC-1a.103 | BR-815 | API | Two people in Mây Coffee have the same phone | The second is created | It works with a warning, and no other organization is named |
| TC-1a.104 | BR-613 | API | Lan is Branch Manager | Lan opens the security history of the organization | Refused, while the own history opens |
| TC-1a.105 | BR-617, BR-618 | API | Organization Admin exports the log | The file is read | Phone and email are masked, and the export itself is logged |
| TC-1a.106 | BR-619, BR-425 | API | The only administrator replaces MFA | The change is saved | The administrator and the owner contact are notified without business data |
| TC-1a.107 | BR-425 | Browser | A user opens the settings | The list of notices is searched | Security notices cannot be turned off |
