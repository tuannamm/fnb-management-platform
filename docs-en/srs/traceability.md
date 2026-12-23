# Requirement map · V1

[SRS common part](00-common.md) · [BRD](../BRD.md) · [Technical design](../technical-design.md)

Every BR with V1 work appears here exactly once, under the part where it is built and tested first. Later parts must still respect it. The [BRD](../BRD.md) holds the rule itself. A BR marked **split** also contains Enhance work, and only its V1 clause is built. The last column names the test cases of parts whose list exists ([test method](../tests/README.md)).

| Part | Content | V1 only | Split | Total |
|---|---|---:|---:|---:|
| 0 | Foundation | 13 | 6 | 19 |
| 1a | Accounts and sign-in | 63 | 40 | 103 |
| 1b | Members, invitations and roles | 74 | 25 | 99 |
| 2 | Brand, branch and tables | 22 | 24 | 46 |
| 3 | Menu and prices | 16 | 13 | 29 |
| 4 | Orders and preparation | 13 | 11 | 24 |
| 5 | Shifts, payments and receipts | 13 | 10 | 23 |
| 6 | Approvals, corrections and notifications | 10 | 10 | 20 |
| 7 | Reports and daily summary | 1 | 8 | 9 |
| 8 | Legal entity, tax and e-invoices | 7 | 9 | 16 |
| 9 | Readiness for a real café | 7 | 3 | 10 |
| S2 | Build stage 2 | 61 | 52 | 113 |
| S3 | Build stage 3 | 30 | 11 | 41 |
| Total | | 330 | 222 | 552 |

## Part 0 · Foundation

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-04 | A1-Q02.1 | How many organizations belong to a tenant? | V1 | TC-0.01, TC-0.02, TC-0.03, TC-0.04, TC-0.05, TC-0.06 |
| BR-07 | A1-Q02.4 | Do organizations with the same owner share data automatically? | V1 | TC-0.07 |
| BR-427 | A2-Q02.35 | How must user information be stored in the database? | V1 | TC-0.17, TC-0.18, TC-0.19, TC-0.20 |
| BR-462 | A2-Q07.7 | What if the connection drops? | V1 | TC-0.24, TC-0.25, TC-0.26, TC-0.27 |
| BR-471 | A3-Q01.8 | How do concurrent roles interact? | split | TC-0.13 |
| BR-472 | A3-Q01.9 | What makes an app accessible? | V1 | TC-0.11, TC-0.12, TC-0.15 |
| BR-481 | A3-Q03.1 | What defines a permission? | V1 | TC-0.11 |
| BR-482 | A3-Q03.2 | Are create, update and delete independent? | V1 | TC-0.14 |
| BR-483 | A3-Q03.3 | Which actions require separate permissions? | split | TC-0.14 |
| BR-488 | A3-Q03.8 | When is data scope applied? | V1 | TC-0.09 |
| BR-510 | A3-Q06.3 | Where is data masked? | split | TC-0.16 |
| BR-515 | A3-Q06.8 | What is logged for sensitive access? | split | TC-0.23 |
| BR-521 | A4-Q01.1 | Who owns business data? | V1 | TC-0.01, TC-0.10 |
| BR-522 | A4-Q01.2 | How is the managing unit chosen? | V1 | TC-0.08 |
| BR-527 | A4-Q02.1 | How does someone gain access to another unit's data? | split | TC-0.08 |
| BR-614 | A8-Q01.2 | Can a log entry be changed or deleted? | V1 | TC-0.21 |
| BR-615 | A8-Q01.3 | Which events are logged in V1? | V1 | TC-0.22 |
| BR-636 | A8-R03 | In what order is V1 built? | V1 | TC-0.29 |
| BR-793 | J2-Q01.5 | Must devices be registered? | split | TC-0.28 |

## Part 1a · Accounts and sign-in

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-01 | A1-Q01.1 | Can one account own and join multiple independent organizations? | V1 | TC-1a.32 |
| BR-02 | A1-Q01.2 | Who creates business accounts? | V1 | TC-1a.12 |
| BR-05 | A1-Q02.2 | Does an organization have to be an incorporated company? | V1 | TC-1a.09 |
| BR-06 | A1-Q02.3 | Must the first brand and branch be created during setup? | V1 | TC-1a.09, TC-1a.10, TC-1a.11 |
| BR-244 | A2-Q01.1 | Where are business accounts managed? | V1 | TC-1a.98 |
| BR-245 | A2-Q01.2 | How many personal business accounts may one person have? | V1 | TC-1a.36 |
| BR-250 | A2-Q01.7 | What permanently identifies an account? | V1 | TC-1a.98 |
| BR-251 | A2-Q01.8 | Which login identifiers are supported? | split | TC-1a.37 |
| BR-252 | A2-Q01.9 | Is a personal phone mandatory? | V1 | TC-1a.26 |
| BR-254 | A2-Q01.11 | Can a login email or phone identify several business accounts? | V1 | TC-1a.15, TC-1a.36, TC-1a.101 |
| BR-255 | A2-Q01.12 | Are usernames globally unique? | V1 | TC-1a.16 |
| BR-263 | A2-Q01.20 | How are reassigned phone numbers handled? | V1 | TC-1a.101 |
| BR-270 | A2-Q01.27 | Can staff and customer accounts be shared? | split | TC-1a.50 |
| BR-272 | A2-Q01.29 | Can platform administrators use their personal business account for privileged work? | V1 | TC-1a.01, TC-1a.50 |
| BR-273 | A2-Q01.30 | Can staff share a login? | split | TC-1a.49 |
| BR-274 | A2-Q01.31 | Are devices given their own login accounts? | split | TC-1a.49 |
| BR-276 | A2-Q02.1 | How are profiles organized? | split | TC-1a.99 |
| BR-278 | A2-Q02.3 | Which personal information groups are supported? | split | TC-1a.99 |
| BR-279 | A2-Q02.4 | What is required to activate a business account? | V1 | TC-1a.28 |
| BR-281 | A2-Q02.6 | How are names distinguished? | split | TC-1a.28 |
| BR-282 | A2-Q02.7 | How are personal names stored? | split | TC-1a.28 |
| BR-286 | A2-Q02.11 | How are missing avatars handled? | split | TC-1a.102 |
| BR-287 | A2-Q02.12 | How are phone and email uses distinguished? | V1 | TC-1a.39 |
| BR-292 | A2-Q02.17 | Who edits the personal profile? | V1 | TC-1a.100 |
| BR-306 | A2-Q02.31 | What change history is retained? | V1 | TC-1a.100 |
| BR-310 | A2-Q03.1 | How many administrators does Platform Admin provision at setup? | V1 | TC-1a.12 |
| BR-316 | A2-Q03.7 | Which details are required at creation? | V1 | TC-1a.13 |
| BR-317 | A2-Q03.8 | When is a personal phone number required? | V1 | TC-1a.26 |
| BR-318 | A2-Q03.9 | Who chooses the username? | split | TC-1a.16 |
| BR-320 | A2-Q03.11 | How can invitations be delivered? | split | TC-1a.18 |
| BR-322 | A2-Q03.13 | How long is an invitation valid? | split | TC-1a.18, TC-1a.19 |
| BR-323 | A2-Q03.14 | Can invitations be resent? | V1 | TC-1a.21, TC-1a.22 |
| BR-324 | A2-Q03.15 | Can an unused invitation be revoked? | V1 | TC-1a.23 |
| BR-326 | A2-Q03.17 | Can several employees share one invitation? | V1 | TC-1a.24, TC-1a.25 |
| BR-327 | A2-Q03.18 | Who sets initial authentication methods? | V1 | TC-1a.29 |
| BR-328 | A2-Q03.19 | Must the phone be verified? | V1 | TC-1a.27 |
| BR-329 | A2-Q03.20 | When is email verification mandatory? | V1 | TC-1a.38 |
| BR-330 | A2-Q03.21 | How is a new account activated? | V1 | TC-1a.30, TC-1a.31 |
| BR-331 | A2-Q03.22 | Must existing users reactivate? | V1 | TC-1a.32, TC-1a.33 |
| BR-335 | A2-Q03.26 | Are invitation and account states independent? | V1 | TC-1a.32 |
| BR-336 | A2-Q03.27 | Which invitation states are supported? | split | TC-1a.34, TC-1a.35 |
| BR-337 | A2-Q03.28 | What happens on expiry? | V1 | TC-1a.34 |
| BR-378 | A2-Q05.1 | How do business users sign in across apps? | split | TC-1a.46 |
| BR-379 | A2-Q05.2 | Where can users sign in? | split | TC-1a.46 |
| BR-380 | A2-Q05.3 | When is the organization selected? | V1 | TC-1a.62 |
| BR-382 | A2-Q05.5 | How do Platform Admins sign in? | V1 | TC-1a.01 |
| BR-383 | A2-Q05.6 | Which methods are supported? | split | TC-1a.46 |
| BR-384 | A2-Q05.7 | Which phones and emails can be used? | V1 | TC-1a.39 |
| BR-385 | A2-Q05.8 | Can users enter several identifier types in one field? | V1 | TC-1a.37 |
| BR-386 | A2-Q05.9 | Can usernames resemble email addresses or phone numbers? | V1 | TC-1a.17 |
| BR-395 | A2-Q05.18 | What if only one organization is eligible? | V1 | TC-1a.61 |
| BR-396 | A2-Q05.19 | What if multiple organizations are eligible? | V1 | TC-1a.62 |
| BR-397 | A2-Q05.20 | What if no membership is valid? | V1 | TC-1a.63 |
| BR-398 | A2-Q05.21 | How are deep links handled? | V1 | TC-1a.47 |
| BR-399 | A2-Q05.22 | What if application access is denied? | V1 | TC-1a.64 |
| BR-421 | A2-Q05.44 | How are login errors displayed? | V1 | TC-1a.40, TC-1a.91 |
| BR-422 | A2-Q05.45 | How are repeated failures handled? | V1 | TC-1a.41, TC-1a.42, TC-1a.43 |
| BR-423 | A2-Q05.46 | How are unusual sign-ins handled? | split | TC-1a.44 |
| BR-424 | A2-Q05.47 | When is reauthentication required? | split | TC-1a.82 |
| BR-425 | A2-Q05.48 | Are new device logins reported? | split | TC-1a.106, TC-1a.107 |
| BR-426 | A2-Q05.49 | Which authentication events are retained? | V1 | TC-1a.48 |
| BR-428 | A2-Q06.1 | Who sets password policy? | split | TC-1a.93 |
| BR-429 | A2-Q06.2 | How many passwords does a multi-organization user have? | V1 | TC-1a.93 |
| BR-430 | A2-Q06.3 | What is the minimum password length? | V1 | TC-1a.85, TC-1a.86 |
| BR-431 | A2-Q06.4 | Are character combinations mandatory? | V1 | TC-1a.87 |
| BR-432 | A2-Q06.5 | When must a password change? | V1 | TC-1a.88 |
| BR-433 | A2-Q06.6 | Are paste and password managers allowed? | V1 | TC-1a.45 |
| BR-434 | A2-Q06.7 | May an Organization Admin view or set employee passwords? | V1 | TC-1a.29, TC-1a.92 |
| BR-435 | A2-Q06.8 | How does a password change affect sessions? | V1 | TC-1a.89, TC-1a.90, TC-1a.94 |
| BR-444 | A2-Q06.17 | Who must use MFA? | split | TC-1a.31, TC-1a.51, TC-1a.60 |
| BR-445 | A2-Q06.18 | Which MFA methods are supported? | split | TC-1a.02, TC-1a.52, TC-1a.53 |
| BR-446 | A2-Q06.19 | Which MFA must Platform Admins use? | V1 | TC-1a.02, TC-1a.03 |
| BR-449 | A2-Q06.22 | What happens on organization switch? | V1 | TC-1a.83 |
| BR-450 | A2-Q06.23 | When is step-up required? | split | TC-1a.82 |
| BR-451 | A2-Q06.24 | How is access restored after losing an MFA phone? | split | TC-1a.57, TC-1a.94 |
| BR-452 | A2-Q06.25 | How do recovery codes work? | V1 | TC-1a.54, TC-1a.55, TC-1a.56 |
| BR-453 | A2-Q06.26 | Can Organization Admins disable personal MFA? | V1 | TC-1a.58, TC-1a.95 |
| BR-454 | A2-Q06.27 | What is required to change MFA? | V1 | TC-1a.59 |
| BR-455 | A2-Q06.28 | Which security events are recorded? | V1 | TC-1a.48, TC-1a.56 |
| BR-456 | A2-Q07.1 | Can one account have simultaneous sessions? | split | TC-1a.67 |
| BR-457 | A2-Q07.2 | What happens when the organization changes in one tab? | split | TC-1a.65, TC-1a.66 |
| BR-458 | A2-Q07.3 | What session limits apply? | split | TC-1a.68, TC-1a.69, TC-1a.70, TC-1a.71, TC-1a.72 |
| BR-459 | A2-Q07.4 | What happens at expiry? | split | TC-1a.73, TC-1a.74 |
| BR-460 | A2-Q07.5 | Which sign-out choices are available? | split | TC-1a.75 |
| BR-461 | A2-Q07.6 | When do access changes take effect? | split | TC-1a.76 |
| BR-463 | A2-Q07.8 | Which session events must be recorded? | split | TC-1a.48 |
| BR-465 | A3-Q01.2 | How many administrators can an organization have? | V1 | TC-1a.12 |
| BR-511 | A3-Q06.4 | How is an L3 reconciliation export verified? | V1 | TC-1a.78, TC-1a.79 |
| BR-512 | A3-Q06.5 | Can verification be reused for administrative rights or MFA changes? | split | TC-1a.80 |
| BR-513 | A3-Q06.6 | What happens when switching to a privilege with a shorter session limit? | V1 | TC-1a.77 |
| BR-514 | A3-Q06.7 | What if a right is revoked during verification? | V1 | TC-1a.81 |
| BR-520 | A3-R05 | Does one sensitive label drive every control? | V1 | TC-1a.51 |
| BR-526 | A4-Q01.6 | Is the business owner recorded in V1? | split | TC-1a.14 |
| BR-534 | A4-Q03.1 | What does Platform Admin see by default? | V1 | TC-1a.08 |
| BR-613 | A8-Q01.1 | Who reads an organization's log? | split | TC-1a.104 |
| BR-617 | A8-Q01.5 | What does an entry show about a change? | V1 | TC-1a.105 |
| BR-618 | A8-Q01.6 | Can a log be exported? | split | TC-1a.105 |
| BR-619 | A8-Q01.7 | Which events send an alert? | split | TC-1a.106 |
| BR-620 | A8-Q02.1 | Which platform roles does V1 need? | split | TC-1a.04, TC-1a.97 |
| BR-621 | A8-Q02.2 | Who appoints platform staff? | split | TC-1a.04, TC-1a.05, TC-1a.06, TC-1a.07 |
| BR-626 | A8-Q02.7 | What if a user loses both phone and recovery codes? | split | TC-1a.95, TC-1a.96, TC-1a.97 |
| BR-634 | A8-R01 | How long is an invitation valid? | V1 | TC-1a.18, TC-1a.19, TC-1a.20 |
| BR-815 | A2-R01 | Is the personal phone verified in V1? | split | TC-1a.13, TC-1a.14, TC-1a.15, TC-1a.24, TC-1a.27, TC-1a.36, TC-1a.37, TC-1a.38, TC-1a.39, TC-1a.103 |

## Part 1b · Members, invitations and roles

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-03 | A1-Q01.3 | Can an owner of one organization work as an employee of another? | V1 |  |
| BR-246 | A2-Q01.3 | Are accounts and employee records distinct? | V1 |  |
| BR-247 | A2-Q01.4 | Is organization membership a separate concept? | V1 |  |
| BR-248 | A2-Q01.5 | How many current memberships can a person have in one organization? | V1 |  |
| BR-249 | A2-Q01.6 | Does membership require employment? | V1 |  |
| BR-257 | A2-Q01.14 | What if an employee matches an existing account? | V1 |  |
| BR-258 | A2-Q01.15 | Can administrators see if an account already exists? | V1 |  |
| BR-259 | A2-Q01.16 | What can recipients review before linking? | V1 |  |
| BR-260 | A2-Q01.17 | How can recipients respond? | V1 |  |
| BR-261 | A2-Q01.18 | What happens after refusal? | V1 |  |
| BR-262 | A2-Q01.19 | What if email and phone match different accounts? | V1 |  |
| BR-265 | A2-Q01.22 | Can an employee exist without a login? | V1 |  |
| BR-266 | A2-Q01.23 | How are employees working across branches recorded? | split |  |
| BR-267 | A2-Q01.24 | What happens when employment ends? | V1 |  |
| BR-268 | A2-Q01.25 | How is a returning employee handled? | V1 |  |
| BR-269 | A2-Q01.26 | Do local edits update global account information? | split |  |
| BR-277 | A2-Q02.2 | Does each organization membership have a display profile? | V1 |  |
| BR-283 | A2-Q02.8 | Must display names be unique? | V1 |  |
| BR-285 | A2-Q02.10 | Who controls local names and photos? | split |  |
| BR-293 | A2-Q02.18 | May an Organization Admin edit the global profile? | V1 |  |
| BR-297 | A2-Q02.22 | What if concurrent edits conflict? | V1 |  |
| BR-299 | A2-Q02.24 | How is visibility controlled? | split |  |
| BR-307 | A2-Q02.32 | How do renamed users appear in history? | V1 |  |
| BR-311 | A2-Q03.2 | Who can create staff accounts? | V1 |  |
| BR-312 | A2-Q03.3 | May delegates request privileges beyond their own? | V1 |  |
| BR-313 | A2-Q03.4 | Is an employee record required first? | split |  |
| BR-315 | A2-Q03.6 | Which provisioning methods are supported? | split |  |
| BR-325 | A2-Q03.16 | What if the delivery address or number changes? | V1 |  |
| BR-333 | A2-Q03.24 | Does activation immediately grant application access? | V1 |  |
| BR-334 | A2-Q03.25 | When is provisioning approval needed? | split |  |
| BR-338 | A2-Q03.29 | How is an incorrect link resolved? | V1 |  |
| BR-339 | A2-Q03.30 | What if a new hire never starts? | V1 |  |
| BR-340 | A2-Q03.31 | What if the inviter leaves before activation? | V1 |  |
| BR-341 | A2-Q03.32 | Which provisioning events are audited? | V1 |  |
| BR-342 | A2-Q04.1 | Can one membership represent multiple relationships? | V1 |  |
| BR-343 | A2-Q04.2 | Which relationships are supported? | split |  |
| BR-344 | A2-Q04.3 | Does membership have an identifier? | V1 |  |
| BR-345 | A2-Q04.4 | Can membership exist without a business role? | V1 |  |
| BR-346 | A2-Q04.5 | How many organizations may one account join? | V1 |  |
| BR-347 | A2-Q04.6 | When is membership established? | V1 |  |
| BR-348 | A2-Q04.7 | How are further invitations handled? | V1 |  |
| BR-349 | A2-Q04.8 | How are duplicate invitations handled? | V1 |  |
| BR-351 | A2-Q04.10 | Can an existing employee record be linked? | V1 |  |
| BR-352 | A2-Q04.11 | How are duplicate employee records handled? | split |  |
| BR-353 | A2-Q04.12 | Can one membership cover several units? | V1 |  |
| BR-355 | A2-Q04.14 | Can assignment schedules differ? | split |  |
| BR-357 | A2-Q04.16 | How are permanent branch moves handled? | V1 |  |
| BR-358 | A2-Q04.17 | Can a person hold several positions? | V1 |  |
| BR-359 | A2-Q04.18 | Where do membership rights originate? | V1 |  |
| BR-360 | A2-Q04.19 | What happens when a relationship ends? | V1 |  |
| BR-361 | A2-Q04.20 | Does ownership or investment grant automatic access? | V1 |  |
| BR-363 | A2-Q04.22 | Which states apply? | split |  |
| BR-364 | A2-Q04.23 | Can membership have a limited term? | V1 |  |
| BR-365 | A2-Q04.24 | What if membership expires before an independent relationship? | V1 |  |
| BR-366 | A2-Q04.25 | Can access be suspended partially? | V1 |  |
| BR-367 | A2-Q04.26 | Does a full membership suspension affect other organizations? | V1 |  |
| BR-368 | A2-Q04.27 | Can suspended membership resume automatically? | split |  |
| BR-370 | A2-Q04.29 | What must be reviewed on exit? | V1 |  |
| BR-371 | A2-Q04.30 | What happens to sessions on exit? | V1 |  |
| BR-372 | A2-Q04.31 | Can membership be deleted? | V1 |  |
| BR-373 | A2-Q04.32 | What happens when a former member returns? | V1 |  |
| BR-375 | A2-Q04.34 | Who sees the list of organizations? | V1 |  |
| BR-377 | A2-Q04.36 | What history is retained? | V1 |  |
| BR-464 | A3-Q01.1 | Does ownership imply administration? | V1 |  |
| BR-466 | A3-Q01.3 | Who may appoint another administrator? | split |  |
| BR-467 | A3-Q01.4 | When may the last administrator voluntarily step down? | V1 |  |
| BR-468 | A3-Q01.5 | What if the only administrator is compromised or locked out? | V1 |  |
| BR-469 | A3-Q01.6 | How are permissions granted? | split |  |
| BR-470 | A3-Q01.7 | Does changing a job title grant privileges? | split |  |
| BR-473 | A3-Q02.1 | Does Organization Admin have all business permissions? | V1 |  |
| BR-474 | A3-Q02.2 | How are brands and branches managed? | split |  |
| BR-475 | A3-Q02.3 | Can HR invite employees by default? | split |  |
| BR-479 | A3-Q02.7 | Is an Employee role required for personal functions? | V1 |  |
| BR-480 | A3-Q02.8 | When can a predefined role be assigned? | V1 |  |
| BR-484 | A3-Q03.4 | Does brand scope include new branches? | split |  |
| BR-486 | A3-Q03.6 | Does viewing a profile expose every field? | split |  |
| BR-487 | A3-Q03.7 | How is delegation represented? | split |  |
| BR-490 | A3-Q04.1 | Who grants business roles to others? | split |  |
| BR-491 | A3-Q04.2 | May Organization Admin self-assign? | V1 |  |
| BR-492 | A3-Q04.3 | What if the same active assignment already exists? | V1 |  |
| BR-493 | A3-Q04.4 | How does a transfer affect scope? | V1 |  |
| BR-494 | A3-Q04.5 | What if rights remain after revocation? | split |  |
| BR-495 | A3-Q04.6 | What takes precedence in an emergency? | V1 |  |
| BR-496 | A3-Q04.7 | How is a suspension lifted? | V1 |  |
| BR-498 | A3-Q05.1 | Which employee details may Organization Admin see for account management? | V1 |  |
| BR-500 | A3-Q05.3 | What staff details does Branch Manager see? | V1 |  |
| BR-501 | A3-Q05.4 | Which contacts may HR see? | split |  |
| BR-508 | A3-Q06.1 | Which roles are sensitive when self-assigned? | split |  |
| BR-509 | A3-Q06.2 | How does HR reach an employee whose only contacts are masked? | split |  |
| BR-516 | A3-R01 | Who holds approval rights in V1? | V1 |  |
| BR-517 | A3-R02 | How does a one-person organization complete independently reviewed work? | V1 |  |
| BR-518 | A3-R03 | What happens to roles when HR transfers an employee? | V1 |  |
| BR-519 | A3-R04 | How is the second administrator kept independent? | V1 |  |
| BR-531 | A4-Q02.5 | What does one unit see about an employee who also works elsewhere? | V1 |  |
| BR-542 | A4-R02 | Who edits the record of an employee working in several units? | V1 |  |
| BR-588 | A6-R03 | How does a new branch get its approvers? | V1 |  |
| BR-729 | E4-R02 | How are many approval options granted without mistakes? | V1 |  |
| BR-812 | A3-R06 | Who may change the recipient of an invitation with a role? | V1 |  |
| BR-814 | A3-R08 | Where are staff records, menu, accounts and settings? | V1 |  |

## Part 2 · Brand, branch and tables

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-16 | A1-Q04.2 | Who may own and use a brand? | split |  |
| BR-17 | A1-Q04.3 | How are brands organized? | V1 |  |
| BR-18 | A1-Q04.4 | Does a single outlet need a brand? | V1 |  |
| BR-22 | A1-Q04.8 | How can a brand be created? | split |  |
| BR-23 | A1-Q04.9 | Which interfaces support white-label branding? | split |  |
| BR-25 | A1-Q04.11 | Can a brand exist before its first branch? | V1 |  |
| BR-27 | A1-Q05.1 | How many branches per brand? | V1 |  |
| BR-28 | A1-Q05.2 | How many brands per branch? | V1 |  |
| BR-29 | A1-Q05.3 | How do online brands sell? | split |  |
| BR-31 | A1-Q05.5 | How many service modes? | split |  |
| BR-34 | A1-Q05.8 | Who creates branches after setup? | V1 |  |
| BR-36 | A1-Q05.10 | How flexible are hours? | split |  |
| BR-37 | A1-Q05.11 | How is business date set? | V1 |  |
| BR-42 | A1-Q05.16 | Which statuses are tracked? | split |  |
| BR-43 | A1-Q05.17 | How to create branches? | split |  |
| BR-45 | A1-Q06.1 | Is Location a separate record? | V1 |  |
| BR-46 | A1-Q06.2 | Who manages the location directory? | V1 |  |
| BR-48 | A1-Q06.4 | How many locations can a physical branch use? | split |  |
| BR-51 | A1-Q06.7 | Are handoff points tracked inside a location? | V1 |  |
| BR-52 | A1-Q06.8 | Can locations share an address? | split |  |
| BR-53 | A1-Q06.9 | Who can see the address? | split |  |
| BR-54 | A1-Q06.10 | Who can create and manage locations? | V1 |  |
| BR-56 | A1-Q06.12 | Does sharing a location share resources? | V1 |  |
| BR-57 | A1-Q06.13 | What happens during a location closure? | split |  |
| BR-400 | A2-Q05.23 | When must users choose a branch? | V1 |  |
| BR-499 | A3-Q05.2 | Who manages individual branch hours? | split |  |
| BR-528 | A4-Q02.2 | What does one branch see about another? | V1 |  |
| BR-543 | A5-Q01.1 | Which levels does V1 support? | split |  |
| BR-544 | A5-Q01.2 | Which settings may have an own value at a lower level? | split |  |
| BR-547 | A5-Q01.5 | What values does a new branch receive? | split |  |
| BR-550 | A5-Q02.1 | Who may change a setting? | V1 |  |
| BR-551 | A5-Q02.2 | When does a change apply? | split |  |
| BR-554 | A5-Q02.5 | What if two people edit the same setting? | V1 |  |
| BR-555 | A5-Q02.6 | How is an earlier value restored? | split |  |
| BR-556 | A5-Q02.7 | Which settings are locked once transactions exist? | V1 |  |
| BR-557 | A5-Q03.1 | How is a new organization set up? | split |  |
| BR-558 | A5-Q03.2 | What must exist before a branch is activated? | V1 |  |
| BR-559 | A5-Q03.3 | What happens when required data is missing? | V1 |  |
| BR-560 | A5-Q03.4 | Who activates a branch? | V1 |  |
| BR-561 | A5-Q03.5 | How does the team practise before opening? | split |  |
| BR-562 | A5-Q03.6 | What if required data is later removed? | V1 |  |
| BR-563 | A5-Q03.7 | Which defaults does V1 suggest? | split |  |
| BR-579 | A6-Q03.1 | Which operating states does V1 need? | split |  |
| BR-580 | A6-Q03.2 | Does the state follow opening hours? | split |  |
| BR-678 | C2-Q01.1 | What does a table record contain? | split |  |
| BR-683 | C2-Q01.6 | How is a table renamed or removed? | V1 |  |

## Part 3 · Menu and prices

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-477 | A3-Q02.5 | Who manages products and menus? | split |  |
| BR-502 | A3-Q05.5 | Who handles an unavailable item at one branch? | V1 |  |
| BR-503 | A3-Q05.6 | What may Product Manager do with discontinued items? | split |  |
| BR-545 | A5-Q01.3 | What happens to own values when the shared value changes? | V1 |  |
| BR-546 | A5-Q01.4 | How does a branch return to the shared value? | V1 |  |
| BR-548 | A5-Q01.6 | How are prices set by branch? | split |  |
| BR-549 | A5-Q01.7 | How are items on sale chosen by branch? | V1 |  |
| BR-553 | A5-Q02.4 | Which changes need approval? | split |  |
| BR-637 | B1-Q01.1 | Which kinds of item does V1 support? | split |  |
| BR-638 | B1-Q01.2 | What must an item contain? | split |  |
| BR-639 | B1-Q01.3 | How are items coded? | split |  |
| BR-640 | B1-Q01.4 | How are categories organized? | V1 |  |
| BR-641 | B1-Q01.5 | Which states can an item have? | V1 |  |
| BR-642 | B1-Q01.6 | How are allergens handled? | V1 |  |
| BR-644 | B2-Q01.1 | How are sizes and options separated? | V1 |  |
| BR-645 | B2-Q01.2 | Are option groups reused? | split |  |
| BR-646 | B2-Q01.3 | How are choices limited? | split |  |
| BR-647 | B2-Q01.4 | How are sizes and options priced? | split |  |
| BR-648 | B2-Q01.5 | What if one option runs out at a branch? | V1 |  |
| BR-650 | B2-Q01.7 | What if a group changes after sales? | V1 |  |
| BR-658 | B4-Q01.2 | Who decides the display order? | V1 |  |
| BR-659 | B4-Q01.3 | Can an item be limited to certain hours? | split |  |
| BR-661 | B4-Q01.5 | Which branches sell a new item? | V1 |  |
| BR-663 | B5-Q01.1 | Does the displayed price include tax? | V1 |  |
| BR-664 | B5-Q01.2 | Which amounts are valid? | V1 |  |
| BR-665 | B5-Q01.3 | How are unusual changes caught? | V1 |  |
| BR-667 | B5-Q01.5 | Can dine-in and takeaway have different prices? | split |  |
| BR-668 | B5-Q01.6 | Does V1 support market prices? | split |  |
| BR-669 | B5-R01 | How is a wrong first price caught? | V1 |  |

## Part 4 · Orders and preparation

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-39 | A1-Q05.13 | Can selling and fulfillment differ? | split |  |
| BR-532 | A4-Q02.6 | Who may use customer contacts recorded on an order? | split |  |
| BR-552 | A5-Q02.3 | What happens to an open order when a price changes? | V1 |  |
| BR-564 | A5-R01 | Does V1 record sales? | split |  |
| BR-565 | A6-Q01.1 | May Cashier create orders? | V1 |  |
| BR-566 | A6-Q01.2 | Which orders do Service Staff see? | V1 |  |
| BR-568 | A6-Q01.4 | How does the preparation area know what to make? | split |  |
| BR-569 | A6-Q01.5 | How are tables handled in V1? | split |  |
| BR-581 | A6-Q03.3 | What still works while a branch is paused or closed? | V1 |  |
| BR-649 | B2-Q01.6 | How are special requests recorded? | V1 |  |
| BR-657 | B4-Q01.1 | How do staff find an item? | V1 |  |
| BR-660 | B4-Q01.4 | How are items that cannot be ordered shown? | V1 |  |
| BR-671 | C1-Q01.1 | How is the state of an order shown? | split |  |
| BR-672 | C1-Q01.2 | How are orders numbered? | V1 |  |
| BR-673 | C1-Q01.3 | Can guests move to another table? | split |  |
| BR-676 | C1-Q01.6 | What if an order is sent twice? | V1 |  |
| BR-679 | C2-Q01.2 | How do staff see who has waited too long? | split |  |
| BR-680 | C2-Q01.3 | Do staff confirm that an item reached the guest? | split |  |
| BR-681 | C2-Q01.4 | Are tables assigned to staff? | split |  |
| BR-682 | C2-Q01.5 | What if two groups share a table or one group uses two? | V1 |  |
| BR-693 | D1-Q01.1 | How are the bar and kitchen separated? | split |  |
| BR-694 | D1-Q01.2 | How are items grouped on the list? | V1 |  |
| BR-695 | D1-Q01.3 | How do new items appear? | V1 |  |
| BR-696 | D1-Q01.4 | What if an item cannot be made? | V1 |  |

## Part 5 · Shifts, payments and receipts

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-567 | A6-Q01.3 | When does the guest pay? | V1 |  |
| BR-571 | A6-Q01.7 | Is taking payment a sensitive permission under BR-508? | V1 |  |
| BR-572 | A6-Q02.1 | Who does a shift belong to? | split |  |
| BR-573 | A6-Q02.2 | When must a shift be open? | V1 |  |
| BR-574 | A6-Q02.3 | How is cash counted at closing? | split |  |
| BR-576 | A6-Q02.5 | What about unpaid orders at closing? | V1 |  |
| BR-577 | A6-Q02.6 | May cash leave or enter the drawer during a shift? | V1 |  |
| BR-578 | A6-Q02.7 | What if a cashier forgets to close? | V1 |  |
| BR-684 | C2-Q01.7 | How do guests see the bill before paying? | V1 |  |
| BR-690 | C3-R01 | What if staff forget to mark items done? | V1 |  |
| BR-691 | C3-R02 | What if an order changes while it is being paid? | V1 |  |
| BR-692 | C3-R03 | How do guests order more at a prepaid table? | V1 |  |
| BR-697 | D1-Q01.5 | What does V1 print? | split |  |
| BR-698 | D1-Q01.6 | How are reprints handled? | V1 |  |
| BR-699 | E1-Q01.1 | Which payment methods does V1 record? | split |  |
| BR-700 | E1-Q01.2 | Can one order use several methods? | split |  |
| BR-701 | E1-Q01.3 | Does the system help with change? | V1 |  |
| BR-702 | E1-Q01.4 | Does V1 show a QR code for transfers? | split |  |
| BR-703 | E1-Q01.5 | How is a transfer checked? | split |  |
| BR-713 | E2-Q01.7 | Does V1 support service charges and holiday surcharges? | split |  |
| BR-723 | E4-Q01.3 | May guests buy on credit? | split |  |
| BR-728 | E4-R01 | What if a guest transfers the wrong amount? | V1 |  |
| BR-774 | H1-Q01.6 | How far can a brand change its appearance? | split |  |

## Part 6 · Approvals, corrections and notifications

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-497 | A3-Q04.8 | Can a creator approve their own transaction? | split |  |
| BR-570 | A6-Q01.6 | Who may cancel an item? | V1 |  |
| BR-575 | A6-Q02.4 | What happens to a difference? | split |  |
| BR-582 | A6-Q03.4 | What happens when the connection is lost? | V1 |  |
| BR-583 | A6-Q03.5 | Who learns about an unplanned pause? | split |  |
| BR-584 | A6-Q03.6 | Who approves when Branch Manager is absent? | split |  |
| BR-586 | A6-R01 | Which shift receives a late cash payment? | V1 |  |
| BR-587 | A6-R02 | Who refunds an order already paid? | V1 |  |
| BR-589 | A7-Q01.1 | What state suits a long closure? | V1 |  |
| BR-674 | C1-Q01.4 | How is an item changed after sending? | V1 |  |
| BR-675 | C1-Q01.5 | How are discounts and free items handled? | split |  |
| BR-677 | C1-Q01.7 | What if guests leave without paying? | V1 |  |
| BR-704 | E1-Q01.6 | How is a wrong method corrected? | V1 |  |
| BR-705 | E1-Q01.7 | What if a confirmed transfer never arrived? | V1 |  |
| BR-706 | E1-Q01.8 | How do partial refunds work? | V1 |  |
| BR-768 | G1-Q01.6 | How are reviews and complaints handled? | split |  |
| BR-778 | I1-Q01.4 | Does V1 show results for each employee? | split |  |
| BR-789 | J2-Q01.1 | Where do business notifications appear? | split |  |
| BR-790 | J2-Q01.2 | Which events send a notification? | split |  |
| BR-813 | A3-R07 | How often does an approver verify again during service? | split | TC-1a.69, TC-1a.70, TC-1a.84 |

## Part 7 · Reports and daily summary

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-478 | A3-Q02.6 | Who handles accounting and reporting? | split |  |
| BR-507 | A3-Q05.10 | What may Report Viewer do? | split |  |
| BR-530 | A4-Q02.4 | May a branch compare its results with others? | split |  |
| BR-585 | A6-Q03.7 | How does the business day end? | split |  |
| BR-780 | I1-Q01.6 | Does V1 have opening and closing checklists? | split |  |
| BR-782 | J1-Q01.1 | What does the owner see each day? | split |  |
| BR-784 | J1-Q01.3 | On which day does a refund count? | V1 |  |
| BR-786 | J1-Q01.5 | Is there a report by item? | split |  |
| BR-787 | J1-Q01.6 | How are discounts, cancellations and refunds monitored? | split |  |

## Part 8 · Legal entity, tax and e-invoices

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-08 | A1-Q03.1 | How many legal entities can an organization manage? | split |  |
| BR-09 | A1-Q03.2 | Is a legal entity required at setup? | V1 |  |
| BR-10 | A1-Q03.3 | Who can create and manage legal entities? | V1 |  |
| BR-11 | A1-Q03.4 | How does a branch select its primary legal entity? | split |  |
| BR-12 | A1-Q03.5 | Can an operating branch change its primary legal entity? | split |  |
| BR-13 | A1-Q03.6 | Can access and reporting be scoped by legal entity? | split |  |
| BR-707 | E2-Q01.1 | How does V1 issue e-invoices? | split |  |
| BR-708 | E2-Q01.2 | When is an invoice created? | V1 |  |
| BR-709 | E2-Q01.3 | How are buyer details handled? | split |  |
| BR-710 | E2-Q01.4 | How are tax rates managed? | split |  |
| BR-711 | E2-Q01.5 | What if the provider is unavailable? | V1 |  |
| BR-712 | E2-Q01.6 | What happens to an invoice after a refund or mistake? | V1 |  |
| BR-791 | J2-Q01.3 | Which outside services does V1 connect to? | split |  |
| BR-809 | A1-R10 | How many legal entities does V1 allow? | split |  |
| BR-810 | A1-R11 | Who approves a change of legal entity? | V1 |  |
| BR-811 | A1-R12 | Which work needs a legal entity? | V1 |  |

## Part 9 · Readiness for a real café

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-540 | A4-Q03.7 | May the platform use organization data for its own purposes? | V1 |  |
| BR-608 | A7-Q03.6 | What about backups? | V1 |  |
| BR-625 | A8-Q02.6 | How is data damaged by a software fault corrected? | V1 |  |
| BR-627 | A8-Q03.1 | How are incidents ranked? | split |  |
| BR-628 | A8-Q03.2 | How much recent data may be lost in the worst case? | V1 |  |
| BR-629 | A8-Q03.3 | How fast must selling work again? | split |  |
| BR-630 | A8-Q03.4 | How are backups protected? | split |  |
| BR-632 | A8-Q03.6 | What if personal data leaks? | V1 |  |
| BR-633 | A8-Q03.7 | When does planned maintenance happen? | V1 |  |
| BR-803 | A8-R04 | Which platform role handles incidents, maintenance and restore tests? | V1 |  |

## Build stage 2

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-15 | A1-Q04.1 | How many brands can one organization own? | V1 |  |
| BR-19 | A1-Q04.5 | Who can create brands after onboarding? | V1 |  |
| BR-20 | A1-Q04.6 | Can one Brand Admin manage multiple brands? | V1 |  |
| BR-21 | A1-Q04.7 | How do brands share data? | split |  |
| BR-26 | A1-Q04.12 | When can a brand be permanently deleted? | V1 |  |
| BR-35 | A1-Q05.9 | What is the Branch Manager scope? | V1 |  |
| BR-44 | A1-Q05.18 | When can a branch be deleted? | V1 |  |
| BR-58 | A1-Q06.14 | When may a location be permanently deleted? | V1 |  |
| BR-59 | A1-Q07.1 | Who manages warehouses? | V1 |  |
| BR-61 | A1-Q07.3 | How many warehouses may a branch use? | split |  |
| BR-63 | A1-Q07.5 | How does a physical warehouse relate to a location? | V1 |  |
| BR-65 | A1-Q07.7 | Must every branch have its own warehouse? | split |  |
| BR-67 | A1-Q07.9 | Can one warehouse hold stock for several legal entities? | V1 |  |
| BR-68 | A1-Q07.10 | Who can create and manage warehouses? | V1 |  |
| BR-69 | A1-Q07.11 | Can a Warehouse Manager manage several warehouses? | V1 |  |
| BR-70 | A1-Q07.12 | How granular are warehouse permissions? | V1 |  |
| BR-71 | A1-Q07.13 | Can one dish consume ingredients from multiple warehouses? | V1 |  |
| BR-72 | A1-Q07.14 | Which warehouse is used when sales and fulfillment differ? | split |  |
| BR-73 | A1-Q07.15 | How are shortages handled? | split |  |
| BR-75 | A1-Q07.17 | Which transfer directions are supported? | split |  |
| BR-76 | A1-Q07.18 | How are transfers controlled? | split |  |
| BR-77 | A1-Q07.19 | Which stock states are supported? | split |  |
| BR-78 | A1-Q07.20 | When can a warehouse be deleted? | V1 |  |
| BR-79 | A1-Q07.21 | How is a warehouse assigned when a branch enables inventory tracking? | split |  |
| BR-81 | A1-Q07.23 | Can a branch purchase directly from external suppliers? | split |  |
| BR-82 | A1-Q07.24 | How are internal replenishment requests created? | split |  |
| BR-84 | A1-Q07.26 | What happens if the supplying warehouse cannot fill the request? | split |  |
| BR-87 | A1-Q07.29 | Is a separate central warehouse tier required? | V1 |  |
| BR-476 | A3-Q02.4 | Who manages warehouses and records movements? | split |  |
| BR-485 | A3-Q03.5 | What can a supplied branch see? | V1 |  |
| BR-489 | A3-Q03.9 | Who authorizes transfers between scopes? | V1 |  |
| BR-504 | A3-Q05.7 | May Warehouse Manager record movements directly? | V1 |  |
| BR-505 | A3-Q05.8 | What can Inventory Staff look up? | V1 |  |
| BR-506 | A3-Q05.9 | What may Accountant export? | V1 |  |
| BR-523 | A4-Q01.3 | Where are ingredients, units and suppliers kept? | split |  |
| BR-524 | A4-Q01.4 | Who maintains the shared catalog? | split |  |
| BR-525 | A4-Q01.5 | Who manages a document between two units? | V1 |  |
| BR-529 | A4-Q02.3 | What does a branch see of the supplying warehouse's stock? | split |  |
| BR-533 | A4-Q02.7 | How does changing a shared catalog entry affect units that use it? | V1 |  |
| BR-590 | A7-Q01.2 | What must be settled before a branch is archived? | V1 |  |
| BR-591 | A7-Q01.3 | Who may archive a branch? | split |  |
| BR-592 | A7-Q01.4 | What happens to staff rights at that branch? | V1 |  |
| BR-593 | A7-Q01.5 | Who sees data from an archived branch? | V1 |  |
| BR-594 | A7-Q01.6 | How does an archived branch reopen? | V1 |  |
| BR-595 | A7-Q01.7 | How is a brand archived? | split |  |
| BR-643 | B1-Q01.7 | How does a ready-made item relate to stock? | V1 |  |
| BR-651 | B3-Q01.1 | Which combos does V1 support? | split |  |
| BR-652 | B3-Q01.2 | How is a slot defined? | split |  |
| BR-653 | B3-Q01.3 | How is a combo priced? | V1 |  |
| BR-654 | B3-Q01.4 | How is revenue divided between items? | V1 |  |
| BR-655 | B3-Q01.5 | What if a component runs out? | V1 |  |
| BR-656 | B3-Q01.6 | How are combos prepared and cancelled? | V1 |  |
| BR-662 | B4-Q01.6 | Do guests see a menu in V1? | split |  |
| BR-666 | B5-Q01.4 | How are many prices changed together? | split |  |
| BR-670 | B5-R02 | How are outdated combo prices found? | V1 |  |
| BR-714 | E3-Q01.1 | Which funds does V1 track? | split |  |
| BR-715 | E3-Q01.2 | Who creates and approves an expense? | split |  |
| BR-716 | E3-Q01.3 | How are expenses grouped? | split |  |
| BR-717 | E3-Q01.4 | Where does cash go after a shift closes? | V1 |  |
| BR-718 | E3-Q01.5 | Are supporting documents required? | split |  |
| BR-719 | E3-Q01.6 | How is a wrong document corrected? | V1 |  |
| BR-720 | E3-Q01.7 | Does V1 support recurring expenses such as rent? | split |  |
| BR-721 | E4-Q01.1 | Does V1 track supplier debts? | split |  |
| BR-722 | E4-Q01.2 | How is a supplier paid? | V1 |  |
| BR-724 | E4-Q01.4 | How are transfers compared with the bank? | split |  |
| BR-725 | E4-Q01.5 | How are card and wallet fees handled? | split |  |
| BR-726 | E4-Q01.6 | Can a month be closed? | V1 |  |
| BR-727 | E4-Q01.7 | Which files does V1 provide for accounting? | split |  |
| BR-730 | F1-Q01.1 | Which kinds of goods does V1 track? | split |  |
| BR-731 | F1-Q01.2 | How are purchase units converted? | V1 |  |
| BR-732 | F1-Q01.3 | How is cost calculated? | split |  |
| BR-733 | F1-Q01.4 | Does V1 track expiry dates? | split |  |
| BR-734 | F1-Q01.5 | How does a warehouse know it is running low? | split |  |
| BR-735 | F1-Q01.6 | What if a delivered ingredient is not in the catalog? | V1 |  |
| BR-736 | F2-Q01.1 | What has a recipe? | split |  |
| BR-737 | F2-Q01.2 | Must every item have a recipe? | V1 |  |
| BR-738 | F2-Q01.3 | When is stock deducted? | V1 |  |
| BR-739 | F2-Q01.4 | What happens to stock when a sent item is cancelled? | V1 |  |
| BR-740 | F2-Q01.5 | What if records show too little stock during a sale? | V1 |  |
| BR-741 | F2-Q01.6 | What if a recipe changes? | split |  |
| BR-742 | F2-Q01.7 | Does V1 show the cost of an item? | split |  |
| BR-743 | F2-Q01.8 | How are takeaway cups handled? | V1 |  |
| BR-744 | F3-Q01.1 | How is a purchase recorded? | split |  |
| BR-745 | F3-Q01.2 | Who enters purchase prices? | V1 |  |
| BR-746 | F3-Q01.3 | What if the bill differs from the goods? | V1 |  |
| BR-747 | F3-Q01.4 | How are cash purchases at the market recorded? | V1 |  |
| BR-748 | F3-Q01.5 | Does a supply request need approval at the branch? | split |  |
| BR-749 | F3-Q01.6 | What if the central warehouse has too little? | split |  |
| BR-750 | F3-Q01.7 | What if a branch receives less than was sent? | V1 |  |
| BR-751 | F3-Q01.8 | How are supplier returns and wrong receipts handled? | V1 |  |
| BR-752 | F4-Q01.1 | What is counted, and when? | split |  |
| BR-753 | F4-Q01.2 | Does the counter see the system quantity? | V1 |  |
| BR-754 | F4-Q01.3 | Can sales continue during a count? | V1 |  |
| BR-755 | F4-Q01.4 | When does a difference change stock? | split |  |
| BR-756 | F4-Q01.5 | How are spoiled or spilled goods recorded? | V1 |  |
| BR-757 | F4-Q01.6 | Does a loss record need approval? | V1 |  |
| BR-758 | F4-Q01.7 | How is the use of goods without a recipe found, such as napkins? | V1 |  |
| BR-759 | F4-Q01.8 | What does the usage report show? | split |  |
| BR-760 | F4-R01 | How does a warehouse get its first balance? | V1 |  |
| BR-761 | F4-R02 | Can goods move between warehouses of different legal entities? | split |  |
| BR-762 | F4-R03 | What if a document is entered after a count? | V1 |  |
| BR-765 | G1-Q01.3 | How are promotions such as happy hour handled? | split |  |
| BR-770 | H1-Q01.2 | How are GrabFood and ShopeeFood orders recorded? | split |  |
| BR-772 | H1-Q01.4 | Does V1 have a brand website? | split |  |
| BR-777 | I1-Q01.3 | Does V1 calculate wages? | split |  |
| BR-779 | I1-Q01.5 | How does a manager of several branches see what needs a decision? | V1 |  |
| BR-781 | I1-Q01.7 | Does V1 manage equipment and repairs? | split |  |
| BR-783 | J1-Q01.2 | How do platform orders count? | V1 |  |
| BR-785 | J1-Q01.4 | How are branches compared? | split |  |
| BR-788 | J1-Q01.7 | Does V1 show profit or loss? | split |  |
| BR-799 | J3-R01 | What if the platform cancels or refunds an order? | V1 |  |
| BR-800 | J3-R02 | Can a manager of two branches compare them? | V1 |  |
| BR-801 | J3-R03 | Does the sales file match the sales report? | V1 |  |

## Build stage 3

| BR | Decision | Question | Kind | Tests |
|---|---|---|---|---|
| BR-308 | A2-Q02.33 | What happens when a relationship ends? | V1 |  |
| BR-309 | A2-Q02.34 | How are correction, download and deletion requests handled? | V1 |  |
| BR-535 | A4-Q03.2 | How does platform support view business data? | split |  |
| BR-536 | A4-Q03.3 | May the platform access data without consent in an emergency? | V1 |  |
| BR-537 | A4-Q03.4 | May support change data for the organization? | V1 |  |
| BR-538 | A4-Q03.5 | Who may export all organization data? | V1 |  |
| BR-539 | A4-Q03.6 | What does the full export contain? | split |  |
| BR-541 | A4-R01 | How does the owner contact confirm without an account? | V1 |  |
| BR-596 | A7-Q02.1 | When may the platform suspend an organization? | V1 |  |
| BR-597 | A7-Q02.2 | How does suspension for overdue fees proceed? | split |  |
| BR-598 | A7-Q02.3 | What happens in a security incident? | V1 |  |
| BR-599 | A7-Q02.4 | Who may close an organization? | V1 |  |
| BR-600 | A7-Q02.5 | What must be done before closing? | split |  |
| BR-601 | A7-Q02.6 | Is there a waiting period? | V1 |  |
| BR-602 | A7-Q02.7 | What happens to staff accounts? | V1 |  |
| BR-603 | A7-Q03.1 | Who decides how long data is kept? | split |  |
| BR-604 | A7-Q03.2 | How long are financial records kept while the organization is active? | V1 |  |
| BR-605 | A7-Q03.3 | What happens to a former employee's data? | V1 |  |
| BR-606 | A7-Q03.4 | Who handles a person's deletion request? | split |  |
| BR-607 | A7-Q03.5 | What happens to a closed organization's data? | V1 |  |
| BR-609 | A7-Q03.7 | How does deletion run? | split |  |
| BR-610 | A7-R01 | What happens to a personal account nobody uses? | V1 |  |
| BR-611 | A7-R02 | How long can a hold last? | V1 |  |
| BR-612 | A7-R03 | What happens to an organization that never pays? | V1 |  |
| BR-616 | A8-Q01.4 | How long are logs kept? | V1 |  |
| BR-622 | A8-Q02.3 | How is an organization recovered when its only administrator is lost? | split |  |
| BR-623 | A8-Q02.4 | Are copies of identity documents kept? | V1 |  |
| BR-624 | A8-Q02.5 | What if two people claim to own the organization? | V1 |  |
| BR-631 | A8-Q03.5 | How are organizations told about an outage? | V1 |  |
| BR-635 | A8-R02 | Can a dispute freeze be abused? | V1 |  |
| BR-794 | J3-Q01.1 | What is the fee based on? | V1 |  |
| BR-795 | J3-Q01.2 | How many plans does V1 have? | split |  |
| BR-796 | J3-Q01.3 | Is there a trial? | V1 |  |
| BR-797 | J3-Q01.4 | How is the fee collected? | split |  |
| BR-798 | J3-Q01.5 | Which branches count? | split |  |
| BR-802 | J3-R04 | What happens to a trial that never becomes a service? | V1 |  |
| BR-804 | A8-R05 | What happens to the closing wait during a freeze? | V1 |  |
| BR-805 | A8-R06 | Does a freeze delay closing for an unpaid fee? | V1 |  |
| BR-806 | A8-R07 | What happens to an administrator recovery during a freeze? | V1 |  |
| BR-807 | A8-R08 | Can a restricted organization request closing? | V1 |  |
| BR-808 | A8-R09 | Does emergency access replace granted support access? | V1 |  |
