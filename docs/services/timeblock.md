# Time block

The time block starts a workflow at regular times, and can make one wait. It needs no account: the catalogue shows it enabled unless an admin disables it. Package: `server/internal/services/timeblock`.

## Actions

### `every`: every N minutes, hours, days, months or years

Detection: `clock`. The server keeps the next due time of each enabled workflow and starts a run when it is reached ([UC-X1](../architecture/use-cases/uc-x1-detect-action.md)).

| Field | Type | Required | Values |
|---|---|---|---|
| `value` | integer | Yes | 1 to 999,999 |
| `unit` | string | Yes | `minutes`, `hours`, `days`, `months`, `years` |
| `time_zone` | string | No | An IANA name, such as `Europe/Paris`. Empty: `UTC` |

| Published key | Type | Example |
|---|---|---|
| `time` | string | `2027-01-03T09:00:00+01:00`: the due time, RFC 3339, in the time zone |
| `date` | string | `2027-01-03`: the date in the time zone |
| `weekday` | string | `sunday`: `monday` to `sunday`, in the time zone |

How the due times are counted:

- **From the time the workflow was enabled**, the anchor: anchor + 1 interval, anchor + 2 intervals, and so on. They never drift.
- **Minutes and hours are elapsed time.** Every hour stays 60 minutes apart across a daylight saving change.
- **Days, months and years keep the time of day** in the time zone, across a daylight saving change. A time that does not exist that day (in the hour skipped in spring) moves forward by the gap.
- **A day missing from a month is the month's last day.** Monthly from 31 January: 28 February, 31 March, 30 April. Yearly from 29 February: 28 February, then 29 February in the next leap year.
- **Due times missed while the server was down are skipped.** The next run is at the first due time after the restart.

Refusals, as a `catalog.FieldError`: `value` `not_an_integer`, `too_small` or `too_large`; `unit` `unknown_option`; `time_zone` `unknown_time_zone` (also for `Local`, the server's zone).

## REActions

### `sleep`: wait N seconds, minutes, hours or days

The next nodes of the branch start once the time has passed. The other branches go on meanwhile.

| Field | Type | Required | Values |
|---|---|---|---|
| `value` | integer | Yes | From 1, for a wait of 7 days at most |
| `unit` | string | Yes | `seconds`, `minutes`, `hours`, `days` (of 24 hours) |

It publishes no key.

- **The 30-second limit of a REAction does not apply.** `sleep` has no `Run`: it sets `Wait`, and the engine waits itself ([runtime flows](../architecture/backend/runtime-flows.md#from-an-event-to-a-finished-run)).
- **A run whose branches all sleep is not one of the 20 runs at once**: it leaves its place to another, and takes one again when it wakes up. It may then start a little late, when 20 runs are going.
- **A run that sleeps is still a run in progress.** It finishes even when its workflow is switched off, changed or deleted meanwhile, and the workflow cannot be run by hand until then ([UC-W11](../architecture/use-cases/uc-w11-run-now.md)).
- **A stop of the server ends the wait.** Runs are in memory: like any other, one still asleep 30 seconds after the stop ends as `failed`.
- **The access to a service is checked again after the wait**: a service disconnected meanwhile fails the node that uses it.

Refusals, as a `catalog.FieldError`: `value` `not_an_integer`, `too_small` or `too_large`; `unit` `unknown_option`.

## Scopes

None: the time block has no account.

## Credentials

None. The time zones are built into the server (`time/tzdata`), so the image needs no zone files.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-10 | First version: the `every` Action (AREA-305). | Liam |
| 2026-12-23 | The `sleep` REAction. | Liam |
