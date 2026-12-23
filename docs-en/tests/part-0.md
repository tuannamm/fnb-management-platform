# Test cases · Part 0 · Foundation

[Test method](README.md) · [Requirement map](../srs/traceability.md) · [Technical design](../technical-design.md)

**Status: every case has a passing test on the branch of part 0.** The product owner has not accepted the part yet.

29 test cases cover all 19 rules of this part.

## Isolation and scope

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.01 | BR-04, BR-521 | Database | Mây Coffee and Lá Tea each have one record | The application account reads with Mây Coffee stated | Only the record of Mây Coffee returns |
| TC-0.02 | BR-04 | Database | No organization is stated | Any business table is read | No row returns |
| TC-0.03 | BR-04 | Database | Mây Coffee is stated | A record of Lá Tea is changed or deleted by its identifier | No row changes |
| TC-0.04 | BR-04 | Database | Mây Coffee is stated | A row is added with the organization Lá Tea | The database refuses it |
| TC-0.05 | BR-04 | Database | A parent record belongs to Lá Tea | A Mây Coffee row links to it | The database refuses the link |
| TC-0.06 | BR-04 | Database | One connection has just served Mây Coffee | The same connection serves Lá Tea | Nothing of Mây Coffee is visible |
| TC-0.07 | BR-07 | API | Nam owns Mây Coffee and Bếp Nhà | Nam works in Mây Coffee and asks for a record of Bếp Nhà | The answer is `not_found` |
| TC-0.08 | BR-522, BR-527 | API | A record is managed by CN01 | A person with scope CN02 asks for it | The answer is `not_found` |
| TC-0.09 | BR-488 | API | CN01 has 12 records and CN02 has 8 | A person with scope CN01 asks for the list and its total | 12 rows and a total of 12 |
| TC-0.10 | BR-521 | Database | Lan created a record and has left | The record is read | It still belongs to its unit and names Lan as creator |

## Permissions

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.11 | BR-472, BR-481 | Unit | A route is registered without a permission | The checks run | The check fails and names the route |
| TC-0.12 | BR-472 | API | A person has no right to a route | The route is called directly | The answer is refused, although the screen hides the function |
| TC-0.13 | BR-471 | API | A person may view at CN01 and edit at CN02 | The person edits a record of CN01 | Refused, because rights of two roles are never combined |
| TC-0.14 | BR-482, BR-483 | API | A role may view and edit but not approve | Approval is called | Refused with `not_allowed` |
| TC-0.15 | BR-472 | API | A right is revoked during a session | The next request arrives | Refused without a new sign-in |
| TC-0.16 | BR-510 | API | A person may not see a phone number | The record is requested through the API | Only the masked value is in the answer |

## Encryption

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.17 | BR-427 | Database | Test values for name, phone and email are saved | The whole database is exported | None of the values can be read |
| TC-0.18 | BR-427 | Unit | A value was encrypted with key version 1 | Version 2 becomes current | The old value still opens and new values use version 2 |
| TC-0.19 | BR-427 | Unit | The same email is saved twice | Both encrypted values are compared | They differ, while the fingerprints are equal |
| TC-0.20 | BR-427 | Unit | An encrypted value is moved to another record | It is opened | Opening fails |

## Log

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.21 | BR-614 | Database | A log entry exists | The application account changes or deletes it | The database refuses both |
| TC-0.22 | BR-615 | Database | A change and its log entry are saved together | Saving the log entry fails | The change is not saved either |
| TC-0.23 | BR-515 | API | A request is refused | The log is read | It names the person, role, action and reason, without the sent values |

## Repeated submissions and connection

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.24 | BR-462 | API | An action was saved but the answer was lost | The same identifier is sent again | The first result returns and one record exists |
| TC-0.25 | BR-462 | API | An identifier was used | It is sent with different content | Refused with `repeated_id` |
| TC-0.26 | BR-462 | Database | The same identifier arrives twice at the same moment | Both run | One record exists and both get the same result |
| TC-0.27 | BR-462 | Browser | The connection is cut | The user presses save | Sending is blocked, a bar shows the last update and nothing is stored on the device |

## Applications

| Test | Rules | Level | Given | When | Then |
|---|---|---|---|---|---|
| TC-0.28 | BR-793 | Browser | A browser from the list in SRS-0.9.2 | Both empty applications open at 390, 1024 and 1440 px | The frame is usable without registering the device |
| TC-0.29 | BR-636 | API | A function of stage 2 is not built | Its address is called | The answer is `not_found` |
