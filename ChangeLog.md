# ChangeLog

## Version 0.9.18 (2026-06-??)
* Filter separation between counters and tasks.
* Simplify VERSION updating, and create a build rule for the VPS docker container.

## Version 0.9.17 (2026-06-01)
* Bugfix: Fixed editing of counters shared with the user.

## Version 0.9.16 (2026-05-31)
* New feature: edit Initial Value.
* New feature: punt repeating tasks.
* Log version on startup.
* Refactoring: router and REST handlers
* Start using Go testing package.
* Initial work on backend-using command-line version.

## Version 0.9.15 (2026-05-21)
* Account setting: alternative notification email address w/verification step.
* Added OAuth via GitHub.
* List pending invites (additionally) under tag sharing.
* Bugfixes: delete counter, email links for test env.

[forgot about this file]

## Backend 0.8.2 (2026-04-29)
* Bugfix: Make soft-deleted counters not be returned when querying counters for a user.
* API-keys: update lastused timestamp when API key is used.

## Frontend 0.9.1 (2026-04-27)
* CSS adjustments.
* Improved landing page / login screen.

## Backend 0.8.1 (2026-04-27)
* API access authorization via "Authorization: Bearer {api-key}" header.
* Deleting your account also deletes all your API-keys.

## Backend 0.8.0 (2026-04-27)
* Start of ChangeLog.

## END
