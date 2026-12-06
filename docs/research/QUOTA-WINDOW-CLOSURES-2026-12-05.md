# Quota window closures, 2026-11-26 to 2026-12-03

Research date: 2026-12-05. Data window: 2026-11-26 14:25 UTC to
2026-12-03 14:25 UTC. UTC is Coordinated Universal Time. Each time in this
note is UTC unless it names a zone.

- Code read: `main` at `2cc761e` (0.12.1). The controller in the data ran
  0.12.1 (`1d7c255`).
- Run: `/home/user/deep-sprinter`, two workers, profile `claude-alt` (the
  z.ai coding plan, model glm-5.4).
- This note records evidence for a decision. It changes no code.
- Update, 2026-12-06: items A, B, and C are implemented on the branch
  `quota-window-fixes`. See "Implementation status" at the end.

## Summary

- The five-hour usage window of the provider closed four times in the week.
  Each time Looper set `retry_at` seven hours late, because it read the
  reset stamp on the local clock and the provider prints UTC+8.
- Each pause ended through the procedure of the operator: `looper stop`,
  `looper requeue`, and a new start. The run was idle for 13 h 11 min.
  5 h 34 min of that was avoidable.
- `[1302] Rate limit reached for requests` has no reset time. Looper still
  classes it as a closed usage window. Three task runs ended on it, and each
  one used one count of the pause budget.
- The data does not support a lower limit on worker concurrency for the
  five-hour quota. The windows that closed used fewer tokens than several
  windows that stayed open.
- The data supports a lower limit for the request rate. A minute with 30 or
  more requests on the key has a `[1302]` retry in 41 percent of the cases.
  Two Looper workers send about 8 of these requests.

## Sources

- `looper events --full --json` in `/home/user/deep-sprinter`, read on
  2026-12-05: 62,077 events. The notes below name event identifiers.
- Agent session records of both devices through the read-only `sql` engine
  of ohya: token usage per response, and the `API Error` records of the
  retried requests. The run time of a session runs from its first main-thread
  response to its last one.
- Operator log entries 57 and 110 in
  `/notes/2026-11-27-looper-run-tracking.md`.
- `/notes/2026-12-02-deep-sprinter-looper-quota-closure-3.md`.
- `/notes/2026-12-03-agent-session-inefficiencies-7-days.md`.
- The quota page of the provider, read by session `5d53c6c2` at 08:19:52 UTC
  on 2026-12-01: `GET /api/monitor/usage/quota/limit`.

## How the pause works today

1. `classifyFailure` (`internal/looper/agent.go:407`) reads the failure text.
   A match of `quotaFailure` (`agent.go:405`) gives the class `failureQuota`.
2. `quotaResetTime` (`agent.go:476`) reads the reset time. A stamp without a
   zone is read on the local clock (`quotaStampTime`, `agent.go:518`).
3. `pauseOnQuota` (`internal/looper/quota.go:62`) records one pause for the
   profile. With no usable reset time, the pause lasts
   `LOOPER_RATE_LIMIT_DELAY` (60 seconds).
4. `holdQuota` (`quota.go:434`) blocks the attempt with `quota_window`. The
   work stays retained.
5. `expireQuotaPauses` (`quota.go:132`) runs at each loop boundary. It ends
   the pause only when `retry_at` has passed, then requeues the held tasks.
6. While the pause is active, `quotaPaused` stops dispatch, planning, and
   review for the profile (`internal/looper/run.go:700`).

## Defect 1: a reset stamp without a zone is read on the local clock

The provider answers a closed window with this text (event 28938):

```text
API Error: Request rejected (429) · [1308][Usage limit reached for 5 hour. Your limit will reset at 2026-11-30 21:05:55][2026113020355241bcc888fb2848bd]
```

`quotaStampTime` reads `2026-11-30 21:05:55` in the zone of the controller.
The controller runs in CET (Central European Time, UTC+1), so the pause ends
at 20:05:55 UTC. The provider prints the time in UTC+8. The real reset is at
13:05:55 UTC. The difference is seven hours.

The comment at `agent.go:441` states the assumption: "The agent process
shares the controller's clock". That holds for the clock of the controller.
It does not hold for the zone of the provider.

### Evidence that the stamp is in UTC+8

- **The identifier.** Each 429 message ends with a bracketed identifier. Its
  first 14 digits are a date and a clock. In the example, `20261130203552`
  is 2026-11-30 20:35:52. The journal recorded the failure 2 seconds later,
  at 12:35:53 UTC. In the data window, 411 real `API Error: Request rejected
  (429)` records exist (47 with `[1308]`, 364 with `[1302]`). In all 411, the
  identifier clock is 8 hours ahead of the record time, within 3 seconds.
- **The quota page of the provider.** It showed `TOKENS_LIMIT` with a 5-hour
  window at 100 percent, with the reset at 2026-12-01 10:06:30 CET. That is
  09:06:30 UTC. The stamp of that closure was 17:06:30, which is 8 hours
  later.
- **The first request that passed.** After each closure, the first successful
  response on the plan started 3.5 to 10 minutes after the stamp minus 8
  hours. In the records of both devices, no response passed between the
  closure and that time.

### The four closures

| Closure | Quota event | Workers that stopped (cached tokens, minutes run) | Stamp | Recorded `retry_at` | Real reset | First request that passed |
| --- | --- | --- | --- | --- | --- | --- |
| C1, 2026-11-30 | 28938 at 12:35:53 | T023 `1c118080` (27.3M, 44.8), T024 `3f8e01e4` (29.5M, 45.0) | 21:05:55 | 20:05:55 | 13:05:55 | 13:14:06 |
| C2, 2026-12-01 | 35874 at 07:23:57 | T025 `3360a94a` (43.5M, 83.7), T030 `efb29217` (33.4M, 87.1) | 17:06:30 | 16:06:30 | 09:06:30 | 09:13:04 |
| C3, 2026-12-02 | 43318 at 07:54:51 | T106 `f8a845fe` (25.7M, 103.1), T043 `4fa8e004` (22.3M, 72.9) | 18:13:27 | 17:13:27 | 10:13:27 | 10:23:25 |
| C4, 2026-12-03 | 49489 at 08:18:01 | T036 `a77c9b98` (33.6M, 51.1) | 19:23:40 | 18:23:40 | 11:23:40 | 11:27:08 |

### What the operator sees

The journal holds two different instants for one pause:

- The message of the `quota` event prints the digits of the provider:
  "retries automatically at 21:05:55". The digits are correct in UTC+8, but
  the message names no zone.
- `retry_at` in the data is `2026-11-30T20:05:55Z`. The `unblock_when`
  promise of the task prints the same local reading with `+01:00`
  (operator log entry 57).

### Cost

| Closure | Idle, closure to restart | Unavoidable, closure to real reset | Avoidable |
| --- | --- | --- | --- |
| C1 | 44 min 07 s (events 28938 to 28951) | 30 min 02 s | 14 min 05 s |
| C2 | 3 h 54 min 06 s (35874 to 35888) | 1 h 42 min 33 s | 2 h 11 min 33 s |
| C3 | 5 h 03 min 04 s (43318 to 43331) | 2 h 18 min 36 s | 2 h 44 min 28 s |
| C4 | 3 h 29 min 52 s (49489 to 49496) | 3 h 05 min 39 s | 24 min 13 s |
| Total | 13 h 11 min 09 s | 7 h 36 min 50 s | 5 h 34 min 19 s |

The four manual restarts saved 22 h 26 min against the recorded `retry_at`
values.

The seven stopped runs used 215.4M cached tokens over 8.1 worker-hours of
session time. Each task ran again in a new session with the retained
worktree. Each of the seven tasks is `done` in the backlog (`to-do.json` of
the repository, read on 2026-12-05).

| Task | Stopped run (cached tokens) | Next run or runs (cached tokens) |
| --- | --- | --- |
| T023 | `1c118080`, 27.3M | `daed47d7`, 259.4M |
| T024 | `3f8e01e4`, 29.5M | `cd803f9e`, 25.2M |
| T025 | `3360a94a`, 43.5M | `769bae1f`, 159.0M |
| T030 | `efb29217`, 33.4M | `50f7180d`, 2.6M (stopped on `[1302]`), then `9cfd88fe`, 15.8M |
| T106 | `f8a845fe`, 25.7M | `4ab4a84f`, 23.4M |
| T043 | `4fa8e004`, 22.3M | `fcf7e9a1`, 9.3M (stopped on `[1302]`), then `05bea046`, 35.5M |
| T036 | `a77c9b98`, 33.6M | `effbb291`, 33.8M |

## Defect 2: only the clock ends a pause

`expireQuotaPauses` is the only code that ends a pause.

- `looper requeue` on the live run sets the task to `todo`
  (`applyRequeueRequest`, `internal/looper/dashboard_data.go:270`). It does
  not clear the pause. The dispatch gate then holds the task until
  `retry_at` (operator log entry 57).
- The requeue is also refused while any attempt is active.
- The recovery action that a quota failure journals names `looper requeue`
  as the path for an operator after the pause budget is spent
  (`quotaRecoveryAction`, `agent.go:428`). In a pause that is still active,
  the same command does not end the pause.

The operator used five steps at each closure:

1. `looper stop`.
2. `looper requeue` for each held task, on the stopped run.
3. Check the tree and the task file.
4. End the old tmux session.
5. Start the controller. A new planning pass runs before the first dispatch.

| Closure | Stop | Requeue | Controller start |
| --- | --- | --- | --- |
| C1 | 28947 at 13:19:18 | 28949, 28950 at 13:19:31 | 28951 at 13:20:00 |
| C2 | 35884 at 11:17:24 | 35886, 35887 | 35888 at 11:18:03 |
| C3 | 43327 at 11:06:22 | 43329, 43330 at 12:57:30 | 43331 at 12:57:55 |
| C4 | 49493 at 11:47:07 | 49495 at 11:47:17 | 49496 at 11:47:53 |

In C3, 1 h 51 min passed between the stop and the requeue. In C2, a session
of the operator stopped on the same key, and no one acted for about two
hours (operator log entry 110).

## Defect 3: `[1302]` is classed as a closed usage window

The provider has two different 429 messages:

- `[1308] Usage limit reached for 5 hour. Your limit will reset at <time>]`
  closes the usage window. It carries a reset time.
- `[1302] Rate limit reached for requests]` limits the request rate. It
  carries no reset time.

`quotaFailure` (`agent.go:405`) matches `request rejected (429)` on its own.
So `[1302]` gets the class `failureQuota`. Looper then pauses the profile
for 60 seconds, holds the attempt with `quota_window`, requeues the task into
a new session, and counts one window against the pause budget.

`TestClassifyTimedQuotaFailures` (`quota_test.go:23`) pins this result: the
case "observed rejection alone" wants `quota`. The comment on the pattern
(`agent.go:397`) describes a rejection "that carries a usage limit and
a reset time". `docs/observability.md:219` describes the same rejection
"with a reset time". The code and the test accept a rejection with neither.

### Evidence

| Event | Time | Session | Text class | `retry_at` | `windows` |
| --- | --- | --- | --- | --- | --- |
| 36137 | 2026-12-01 11:38:33 | T030 `50f7180d` | `[1302]` | 11:39:33 | 1 |
| 36144 | 2026-12-01 11:39:34 | T030 requeued | quota-resume | | |
| 45170 | 2026-12-02 18:34:01 | T043 `fcf7e9a1` | `[1302]` | 18:35:01 | 1 |
| 45246 | 2026-12-02 18:40:19 | Looper session `7eef4521` (planning or review) | `[1302]` | 18:41:19 | 2 |
| 45964 | 2026-12-02 20:37:55 | T039 `dfe95794` | `[1302]` | 20:38:55 | 3 |

Each `quota` event says "quota window closed" for a rate limit. Each resume
says "the provider quota window reopened".

A Looper session that is not a task (`7eef4521`) stopped on `[1302]` too.

Three task runs ended on `[1302]`:

| Task | Session | Cached tokens | Minutes run | Failure |
| --- | --- | --- | --- | --- |
| T030 | `50f7180d` | 2.6M | 6.3 | 2026-12-01 11:38:33 |
| T043 | `fcf7e9a1` | 9.3M | 16.9 | 2026-12-02 18:34:00 |
| T039 | `dfe95794` | 54.4M | 91.5 | 2026-12-02 20:37:52 |
| Total | | 66.3M | 114.7 (1.9 worker-hours) | |

### Why `[1302]` occurs

The key of the plan is shared. Two workers, the planner, the review, and the
interactive sessions use it. In the week, 477 requests of these sessions
were retried: 375 with `[1302]`, 85 with `[1308]`, and 17 with other errors,
in 45 sessions.

A request here is a model response or a retried request of a session on the
plan, on both devices. The minutes of the week had a median of 5 requests.
The 82 minutes with a `[1302]` retry had a median of 24 requests. The share
of the minutes with a `[1302]` retry rises with the requests in the minute:

| Requests in the minute | Minutes in the week | With a `[1302]` retry | Share |
| --- | ---: | ---: | ---: |
| 0 to 9 | 7,558 | 6 | 0.1 percent |
| 10 to 14 | 1,497 | 7 | 0.5 percent |
| 15 to 19 | 663 | 15 | 2.3 percent |
| 20 to 29 | 304 | 30 | 9.9 percent |
| 30 or more | 59 | 24 | 40.7 percent |

- 69 of the 82 minutes had 15 requests or more. 13 had fewer. The three
  minutes before T039 stopped had 4, 8, and 7 requests. So the request rate
  explains most of the `[1302]` minutes and not all of them. The cause of
  the other minutes is unknown. One candidate is requests that ohya does not
  see (headless runs or direct API calls).
- Each active session sends about 3 to 4 requests per minute. Two Looper
  workers send 8.2 requests per minute together. Two task sessions were
  active in 2,265 minutes of the week.
- In the 1,027 minutes with 15 requests or more, a median of 4 sessions sent
  requests at the same time. Interactive sessions were 54 percent of these
  session-minutes, and Looper tasks 39 percent. A session-minute is one
  session that sends in one minute.

At the three failures:

- In the 5 minutes before each failure, 4 to 7 sessions sent requests on the
  key. One or two of them were Looper workers.
- Claude Code retried for about 3 minutes in two runs (10 retries each) and
  for about 10 minutes in the third run (17 retries). Then the process
  exited with the error.

## What the data does not support: a lower limit on concurrency

A lower limit on workers helps only if the usage of Looper causes the
closure. The data does not show that.

The table sums all responses of the plan on both devices, by reconstructed
5-hour window. A window starts at the first request after the previous
window ended. The anchors are exact to about 10 minutes. The four closures
end the windows W0, W4, W9, and W14.

| Window | Start | Hours open | Responses | Cached tokens | Uncached input | Output tokens | Closed |
| --- | --- | ---: | ---: | ---: | ---: | ---: | --- |
| W0 | 11-30 08:06 | 4.50 | 1,621 | 254.9M | 7.1M | 1.92M | C1 |
| W1 | 11-30 13:08 | 5.00 | 2,956 | 464.1M | 11.1M | 3.88M | no |
| W2 | 11-30 18:08 | 5.01 | 2,673 | 425.6M | 8.4M | 2.94M | no |
| W3 | 11-30 23:08 | 5.00 | 2,411 | 383.9M | 7.8M | 2.76M | no |
| W4 | 12-01 04:08 | 3.26 | 1,701 | 260.0M | 6.6M | 1.82M | C2 |
| W5 | 12-01 09:13 | 5.00 | 2,619 | 405.1M | 11.4M | 3.48M | no |
| W6 | 12-01 14:13 | 5.00 | 2,756 | 433.6M | 8.4M | 3.51M | no |
| W7 | 12-01 19:13 | 5.00 | 3,253 | 503.3M | 12.9M | 4.52M | no |
| W8 | 12-02 00:13 | 5.00 | 2,345 | 364.4M | 8.5M | 3.02M | no |
| W9 | 12-02 05:13 | 2.69 | 660 | 98.6M | 3.5M | 0.95M | C3 |
| W10 | 12-02 10:23 | 5.00 | 3,121 | 447.8M | 11.8M | 4.04M | no |
| W11 | 12-02 15:23 | 5.00 | 3,398 | 516.2M | 14.4M | 4.95M | no |
| W12 | 12-02 20:23 | 5.00 | 2,573 | 369.9M | 9.3M | 3.78M | no |
| W13 | 12-03 01:23 | 5.00 | 1,529 | 235.4M | 6.2M | 2.17M | no |
| W14 | 12-03 06:23 | 1.91 | 505 | 78.9M | 2.6M | 0.68M | C4 |

- W9 and W14 closed after 98.6M and 78.9M cached tokens. W11 stayed open for
  5 hours and used 516.2M.
- No measure in the records separates the two groups. The sum of the 5 hours
  before a closure was 215.0M to 368.2M cached tokens. Other periods of 5
  hours reached 605.4M with no closure (2026-12-01 16:05 UTC, sampled every
  10 minutes). For requests, cached tokens, uncached input, and output
  tokens, the sum of the 5 hours before a closure was at the 33rd to the
  70th percentile of the samples of the week.
- Looper task sessions were 39 percent to 75 percent of the cached tokens in
  the windows that closed, against 20 percent to 84 percent in the other
  windows. Other sessions on the same key used the rest.
- A pattern with four events only: the three closures C2, C3, and C4
  occurred between 07:23 and 08:18 UTC. The 11 windows that were not open
  at that time of day stayed open. W0 was open then and closed 4.5 hours
  into its window. This can be chance.

The unit of the quota is unknown. Candidates are requests that ohya does not
see (headless runs or direct API calls), or a weight on cached tokens. The
quota page shows a percentage, so the unit can be learned (see "Candidate
changes", item D).

The request rate is a different case. The share of minutes with `[1302]`
rises steeply above 15 requests per minute, and two Looper workers send
about 8 requests per minute (see "Why `[1302]` occurs"). So the data
supports a limit for the request rate. It does not support a limit for the
five-hour quota.

## Candidate changes

Items A, B, and C are implemented (see "Implementation status"). Items D and
E are not.

### A. Read the delay on the clock of the provider

`quotaResetTime` gets the reset as a delay between two times that the
provider prints in one message:

```text
delay = reset stamp - identifier clock
retry = now + delay
```

For C2: 17:06:30 minus 15:23:55 is 1 h 42 min 35 s. The pause then ends at
about 09:06:32 UTC, 2 seconds after the real reset. The result is the same in
each zone of the controller, and the clock difference between the controller
and the provider cancels out.

- Use this reading when the message has a stamp without a zone and an
  identifier of 14 digits.
- Check the identifier before you use it. The provider does not document
  its format. Use the identifier only when both conditions are true:
  - The identifier clock is within 14 hours of `now`. Real zones are
    UTC-12 to UTC+14, so a larger difference is not a clock.
  - The delay is more than 0 and not more than the window length that the
    message names.

  If a check fails, use the fallback below.
- Without an identifier, keep the local reading. Add one bound: the message
  names the window length ("5 hour"). A reset later than `now` plus that
  length is a wrong reading. Cap the pause at `now` plus the length. With
  this cap, C2 would idle 5 hours instead of 1 h 42 min. Today the wrong
  reading makes it 8 h 42 min.
- The cap must use the length in the message. `maxQuotaPause`
  (`quota.go:42`, 24 hours) cannot do this work, because it also serves
  weekly windows.
- The cap catches a reset that is too late. It does not catch a reset that
  is too early. A controller in a zone east of UTC+8 (for example,
  `Asia/Tokyo`) reads the stamp as a time that has already passed. The
  past tolerance and the next-day rule apply to clock times only, not to
  full stamps. So `pauseOnQuota` (`quota.go:69`) falls back to
  `LOOPER_RATE_LIMIT_DELAY`. Each probe after 60 seconds is rejected and
  records a new window, until the pause budget is spent. The identifier
  reading removes this case. For the fallback, treat a stamp in the past
  without a zone as "reset unknown": wait the window length, not the retry
  delay.
- `TestQuotaResetTimeShapes` (`quota_test.go:44`) pins the local reading for
  the observed message. The case "observed wall clock" must change.

Alternatives:

- A zone setting for each agent profile. It is explicit, but it adds a flag.
  The Manifesto ("Do not make me think") asks each added flag to argue
  against the default.
- Start the controller with `TZ=Asia/Shanghai`. It was not tested. The
  workers inherit the environment, so their times and commit dates change.

### B. Let `looper requeue` end a pause on a live run

Today an operator must stop and restart the controller to end a wrong pause.
Each restart costs a planning pass before the first dispatch.

- Proposal: when an operator requeues a task that a quota pause holds, and
  no other quota-held work remains, end the pause of that profile at the
  next loop boundary. The requeue is the statement of the operator that the
  window is open.
- Risk: a requeue before the real reset costs one rejected invocation. The
  same `[1308]` message then records a new pause, and item A reads it
  correctly. That new pause also uses one count of the pause budget, because
  no work integrated between the two pauses. An operator who requeues too
  early twice can spend the budget. Decide if a pause that an operator
  ended should start a new budget cycle.
- The requeue stays refused while an attempt is active.

### C. Do not class `[1302]` as a closed usage window

Make `quotaFailure` require a reset time or a usage limit for the
`request rejected (429)` alternative. `[1302]` then falls to `transient`,
which already matches `rate.?limit` (`agent.go:394`).

- Effects: no pause of the profile, no count against the pause budget, and
  no "quota window closed" line for a rate limit.
- The transient path holds the attempt with an unknown retry guidance
  (`workerFailureBlockReason`, `internal/looper/block_reason.go:161`). A
  decision is needed on whether that path retries the task soon enough.
- A plain `transient` class can move the failure to the next session. Claude
  Code already retried for 3 to 10 minutes before it exited (see "At the
  three failures"). If Looper dispatches again at once, the new session can
  meet `[1302]` while the burst continues.
- Resolved on 2026-12-06: the transient path already waits. `Agent.Run`
  (`agent.go:198`) retries a transient failure in the same invocation loop
  after `LOOPER_RATE_LIMIT_DELAY`, doubled at each retry up to 10 minutes,
  for at most `LOOPER_RATE_LIMIT_MAX` (12) invocations. The waits are 1, 2,
  4, 8, and then 10 minutes. This wait does not pause the profile and does
  not count against the pause budget. So no new wait is needed.
- Planning and review sessions run through the same `Agent.Run` loop, so
  they get the same backoff (event 45246 was one of them).
- The case "observed rejection alone" in
  `TestClassifyTimedQuotaFailures` must change with the pattern.

### D. Record usage per window to learn the unit of the quota

The note cannot say what closes the window. A measurement can:

1. Read the quota page of the provider at a fixed interval, for example
   every 10 minutes. The read costs no model call.
2. Store the percentage, the reset time, and the time of the read.
3. At each closure, compare the series with the requests, the cached tokens,
   the uncached input, and the output tokens of the same hours.
4. Decide on a limit for concurrency only when one of the measures agrees
   with the percentage.

Until then, a limit on workers has no evidence for the five-hour quota.

This measurement fits a script for the operator better than a Looper
feature. The quota page needs the session credentials of the provider, and
its path and fields belong to this one provider. Looper reads agent output
only and does not depend on a provider.

### E. Cap the request rate on the key

`[1302]` follows the request rate of the minute (see "Why `[1302]` occurs").
Two options:

1. One worker instead of two (`LOOPER_JOBS=1`). This removes about 4
   requests per minute in the 2,265 minutes in which two task sessions ran.
   It needs no code change. It also halves the number of tasks that Looper
   runs at the same time.
2. A rate limit in the controller for each profile. The controller delays a
   dispatch when the workers of the profile sent more than a fixed number of
   requests in the last minute. It keeps the number of workers when the
   interactive sessions are idle. Cost: new state, a setting, tests, and a
   rule for the planner and the review sessions, which use the same key.

The controller cannot see the requests of the interactive sessions. So it
cannot hold the key under one rate by itself.

The interactive sessions are the larger part of the busy minutes. In the
minutes with 15 requests or more, they were 54 percent of the
session-minutes, and Looper tasks were 39 percent. So fewer interactive
sessions on the key during a run can help more than option 1. This needs no
code change and costs Looper no throughput. Option 2 cannot see these
sessions, so it controls less than half of the busy minutes. The data does
not support the cost of option 2 now.

## Recommended order

1. C, then A. Both changes are small, and tests guard them. Together they
   remove almost all of the 5 h 34 min that was avoidable, and the counts
   of the pause budget that a rate limit used.
2. B. An operator can then end a wrong pause without a stop and a new
   planning pass.
3. D as a script for the operator, outside Looper. Decide on E only when
   the series of D and the request rates give evidence.

## Tests to add with the changes

- A shape test for the four messages of the closures, with the real stamps
  and identifiers. Run it with `TZ` set to `Europe/Zagreb`, `UTC`,
  `Asia/Shanghai`, and `Asia/Tokyo`. Each run must give the same
  `retry_at`.
- A fallback test without an identifier, with `TZ=Asia/Tokyo`: the stamp
  reads as a time in the past, and the pause waits the window length, not
  the retry delay.
- A guard test: an identifier whose clock is more than 14 hours from `now`,
  or that gives a delay longer than the window, is ignored.
- A route test like `TestWorkerQuotaPauseResumesAutomatically`
  (`quota_test.go:505`): a zone-free stamp in UTC+8 resumes the held task
  at the real reset, with the controller in another zone.
- A classification test: `[1302] Rate limit reached for requests` is
  `transient`, and the pause budget stays unchanged.
- With item B: a live requeue of a quota-held task ends the pause, and a
  requeue of a task that another profile holds does not.
- With item E, option 2: a dispatch is delayed when the profile sent more
  than the limit in the last minute. A dispatch is not delayed after the
  minute passes.

## Open questions

- What unit does the five-hour quota count? W9 and W14 closed with one
  fifth of the usage of W11. See item D.
- Do the closures at 07:23 to 08:18 UTC repeat? Three closures in that
  period in three days can be chance. The quota page can answer this.
- Does the provider give usage more weight at peak hours? 07:23 to 08:18
  UTC is 15:23 to 16:18 in UTC+8, the zone of the provider. A weight at
  peak hours can explain why W9 and W14 closed at low usage. This is a
  hypothesis only. No source in this note confirms it. The series of item D
  can test it.
- With item C, how soon must Looper retry a task that stopped on a rate
  limit? A fresh session must read the context again. T039 used 54.4M
  cached tokens in 91.5 minutes before it stopped.
- Does a third worker close the window sooner? Operator log entry 57 says
  so. The records of the week cannot confirm it.
- What explains the 13 minutes with a `[1302]` retry and fewer than 15
  requests? Does ohya miss requests of other clients on the same key?
- Is the identifier of the provider a stable format? Item A depends on its
  first 14 digits.

## Related records

- Papercut report `pc_01M8P9XSBNZ2J5M0N0RXVDFB4S` (2026-11-30): the pause
  lasts seven hours more than the window.
- The notes for T125, T136, T141, T145, T146, and T148 in `NOTES.md` record
  the design of the pause.

## Implementation status

Updated 2026-12-06, branch `quota-window-fixes`.

- **C.** `quotaFailure` (`agent.go`) matches a 429 rejection only when it
  names a usage limit. `transientFailure` matches a bare `Request rejected
  (429)`. `[1302]` takes the in-run backoff, and `pauseOnQuota` ignores it.
- **A.** `quotaZoneFreeReset` (`agent.go`) resolves a reset stamp without a
  zone. It uses the delay from the identifier clock when the guards pass:
  the identifier clock is within 14 h 10 min of `now`, and the delay is
  from minus 10 minutes to the window length. If no window is named, the
  bound is 24 hours. Without an identifier, it caps the local reading at
  the window. A reading already past beyond the tolerance waits the full
  window. A message that names no window keeps the local reading.
- **B.** `endQuotaPausesOnRequeue` (`quota.go`) ends a pause when a
  `requeue` or a `requeue-fresh` releases the last task that the pause
  holds. It journals `quota-resume` with `operator_requeue: true`. The
  pause budget is not reset. A requeue that is too early costs one count,
  and the default budget is 12.
- Tests: `TestQuotaResetReadsTheProviderClock` (C1 to C4 in five zones),
  `TestQuotaResetWithoutIdentifierStaysInsideTheWindow`,
  `TestQuotaResetIgnoresAnImplausibleIdentifier`,
  `TestAgentRequestRateLimitIsTransient`,
  `TestWorkerQuotaPauseReadsTheProviderClock`,
  `TestRequeueEndsTheQuotaPauseOfItsLastHeldTask`, and
  `TestRequeueKeepsTheQuotaPauseWhileOtherWorkIsHeld`.
- The test fixture `tomorrowReset` now names a weekly window. A reset a day
  out in a five-hour window is now capped as a wrong reading.
- Only C1 has its real identifier in the note. The tests for C2 to C4
  build the identifier from the journal time minus 2 seconds. That gap
  matches all 411 error records.
- Docs: `docs/observability.md` and three rows in
  `docs/AGENT-CONTRACT-MIGRATION.md`.
- Still open: D (a script for the operator) and E (wait for the data from
  D).
