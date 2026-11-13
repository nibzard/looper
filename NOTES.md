# Diagnosis findings from the margin run, 2026-10-12

Source: looper-diagnose observation of the `margin` project, session
`run-a2af312a6b687569`, Looper 0.7.1. Evidence window: event log
2026-10-11T11:37Z to 2026-10-12T14:31Z, 3,407 events.

## Finding 1: Controller exits leave no record

- **Observed:** Eight `resume` events in the margin log, zero `stop`
  events, no retained `daemon.log`. T050's worker was cut mid-flight
  three times in 52 minutes (13:19, 13:41, 13:57 on 2026-10-11), each
  time with fresh worker output before the restart. A double resume
  occurred at 05:50:08 and 05:52:15 on 2026-10-12. T052's overnight
  attempt (8 h 23 m of worker output) ended with no event; the 09:41
  repair cites "recorded failure evidence" that never appeared in the
  log.
- **Expected:** Every controller exit writes a durable event that
  states the reason. A resume states how the previous session ended.
- **Cause (confirmed in source):** The only exit path that logs is the
  graceful drain, `internal/looper/run.go:223`. The SIGINT cancel,
  panic, and external kill paths write nothing. The `resume` event,
  `internal/looper/engine.go:354`, carries no cause and no link to the
  previous session's end. The installed 0.7.1 retains no daemon log.
- **Change:** Emit a shutdown event with a reason from every exit path
  (SIGINT, drain, panic through `defer`, wait failure). On resume,
  detect the missing stop event and record that the previous session
  ended uncleanly, with the last seen event id.
- **Verify:** Fixture test with a stub agent. Send SIGINT to the
  controller and assert the event exists. Send SIGKILL and assert the
  next resume marks the unclean end.
- **Caution:** The uncommitted LOOP-CORRECTNESS work (owner-goroutine
  event rule) may already cover event durability at shutdown. Verify
  that before writing new code.

## Finding 2: Findings can be identical twins

- **Observed:** Hotel events 3152 and 3153 are byte-identical
  "Ignored follow-up" messages. A reader cannot tell one follow-up
  logged twice from two distinct follow-ups.
- **Expected:** Each finding event identifies its subject.
- **Cause:** The finding message does not include the follow-up
  identifier or title.
- **Change:** Include the follow-up identifier in the finding message.
  One line.
- **Verify:** Unit test that two findings about different follow-ups
  produce distinguishable messages.

## Finding 3: Per-task timing is not queryable

- **Observed:** `timing.available` is false on the installed 0.7.1.
  Reconstructing per-task durations required mining 2,775
  `worker_activity` records, and the result still mixes worker time
  with check time.
- **Expected:** `looper status` reports per-task elapsed time without
  manual event mining.
- **Cause:** The timing and statistics subsystem
  (`internal/looper/timing.go`, `internal/looper/statistics.go`) is
  uncommitted and unreviewed, and the installed binary predates it.
- **Change:** No new code. Review and land the existing work.
- **Verify:** After landing and installing, `looper status --json`
  on a new run reports non-null `worker_seconds`.

## Not Looper defects

Do not chase these in Looper. All are margin-side and tracked in its
backlog:

- Root disk at 98 to 99 percent full caused an IO_FAILED flake class
  (margin T092).
- Benchmark exclusivity waits are per margin's own spec (T082, T087).
- Budget misses are real product work (T084, T090, T091).
- Repair cycles on an environmental fault are honest verification per
  margin SPEC 18.4, not a control loop defect.
- Check serialization is the `check_limit` knob, not a defect.

## Suggested order

1. Commit LOOP-CORRECTNESS. It gates the rest.
2. Fold Finding 2 into that work.
3. Verify Finding 1 against LOOP-CORRECTNESS, then implement what is
   missing.
4. Review and land the statistics subsystem (Finding 3).

The live margin controller still runs 0.7.1. None of this reaches it
until a run is restarted.

## Prompt transport work, 2026-10-12

The completed goal implements the revised prompt transport plan. Existing margin
diagnosis findings above remain separate work.

- Keep hard limits at the execution boundary. Prompt byte targets remain
  advisory: 4 KiB for planning and 16 KiB for other roles.
- Send Codex and Claude prompts through standard input. Zcode retains its
  documented argument transport until a live binary verifies another method.
- Keep complete context in durable files and private worktree copies. Workers
  receive focused task inputs. Final review retains every applied requirement.
- Missing, unreadable, or changed applied artifacts stop the operation. The
  controller preserves their receipts for recovery.
- Report helper and target launch failures through a separate pipe. An exit
  code of 127 alone does not establish a launch failure. Launch failures retain
  work and do not consume implementation repairs.
- Run setup, verification, and assessment from private script files. Preserve
  raw logs. Normalize the script path in repair feedback so repeated failures
  retain the same identity.

The first live smoke test found a Git exclusion error when an agent ignored
the context directory. The fix removes owned context from the temporary index
after staging. Regression coverage includes ignored context and changed
ownership markers. The second smoke test passes: T2 publishes a nonempty
README, and T10 remains pending.

The context comparison runs planning, repair, and review twice per arm.
All 12 runs pass independent fixture checks. File context reduces median input
tokens for planning and review, but takes longer. Repair results vary. Two
repeats do not establish a general quality gain. Keep small task contracts
inline and measure actual usage, including file reads.

The recovery test now completes a new runnable task after an invalid backlog
edit. It confirms that completed work does not repeat in the same controller
session.

`make test` and `make race` pass on the final implementation, including the
script-error normalization change. Race-enabled helper processes use
`GORACE=atexit_sleep_ms=0`; the default sanitizer exit delay caused test timeouts.
Darwin arm64 compilation passes. Darwin runtime validation and a live Zcode
transport test remain release follow-ups. No change is installed or published.

Detailed evidence: [context transport results](docs/research/CONTEXT-TRANSPORT-RESULTS-2026-10-12.md).

## Run monitoring, 2026-10-12

A recurring observer watches the two live runs every 10 minutes. Session job
`00b819ee`. Snapshots and diffs live in `/tmp/looper-monitor/`. Baseline taken
at 15:32Z; ticks through 16:00Z. The margin run (`run-a2af312a6b687569`, PID
2077775) used the old installed binary until 15:59Z, then restarted as
`run-08d65e21efda86a7` (PID 319425) on the 17:00 local install with worker
limit 2. The echo run (`run-dac67b00a161a719`, PID 2861537, started
15:01Z) uses the same new binary with timing, statistics, and prompt
transport.

### Hotel state

Parked since 15:18Z (event 3630): 65 of 94 done, 28 blocked, 1 todo, 0 ready,
0 in flight, 10 integrated. All 28 blocked tasks share one failure class:
`execution: exit status 126`, a command that exists but cannot execute. Each
blocker retains its evidence file under `margin-e7d63a59/runtime/`. The
controller idles at zero usage. One root cause, 28 blockers.

### Echo state

Healthy and active. 77 of 119 done, 13 integrated, 1 in flight at 15:54Z.
T105 passed its check and integrated at 15:39Z; T112 is in repair round 2.
Twelve blocked tasks group into three classes:

- 9 tasks: repair limit reached after `pnpm db:up` failed because Docker
  cannot create networks ("all predefined address pools have been fully
  subnetted"). The plan setup script documents a `docker run --network
  bridge` workaround, but the check setup script does not use it. Hotel-side
  fix, one backlog edit.
- 2 tasks: no 26.2 host pair reachable. Environmental.
- 1 task: C-18 needs a product decision on configurable submission expiry.

Churn: 57 repairs, 66 failed checks against 13 passes. Usage at 15:54Z:
89 reports, 537.4M tokens (509M cache reads), 159.8 USD estimated, 368.5 USD
reported, model glm-5.3. Active intervals burn roughly 5 to 11 USD per
10 minutes. Worker saturation near 100 percent in every observed interval.

### Findings for Looper development

- **Finding 2 (identical findings) looks fixed in the new binary.** Observed:
  events 6732 to 6734 carry task IDs and titles ("T117 Added follow-up: ...").
  Expected: distinguishable findings. Verify against source and add a
  regression check if LOOP-CORRECTNESS did not already cover it.
- **Finding 3 (timing) confirmed live on both sides.** Hotel, old binary:
  `timing.available` false, statistics null. Echo, new binary:
  `timing.available` true, `worker_seconds` advances with wall time, pricing
  populated, 89 of 89 reports priced. Landing the statistics subsystem
  resolves it; restart margin's run to benefit.
- **New: circuit breaker for identical execution failures.** Observed: margin
  spent 38 attempts, 28 of them against the same exit 126 launch error, one
  task at a time. Expected: after N identical execution failures, stop
  scheduling tasks that use the same launcher and surface one aggregated
  blocker. Change: count consecutive identical execution errors per agent
  command in the engine; block with a single combined reason. Verify: fixture
  test where the agent command is not executable; assert later tasks are not
  attempted.
- **Parked runs cost nothing.** A drained controller emits a clear waiting
  event and burns no usage. No timeout or restart pressure is needed.

### Blocker response procedure

Blocking is triage, not failure. The controller already skips blocked tasks
and continues until nothing is ready. To unblock: read `blocked.reasons` and
`unblock_when`, open the cited evidence file, fix the class (host, setup
script, or spec decision), then set the task to `todo`. The controller
watches the backlog and resumes without repeating finished work. Use
`looper stop` only when a parked run should end.

### Post-restart learnings, 16:00Z tick

- **Durable stop confirmed live.** The old margin session ended with event
  3631 at 15:59:39 ("Stopped after draining active work"), the event class
  that was entirely absent from 3,407 events on 0.7.1. This exercises the
  graceful-drain path only; SIGINT, SIGKILL, and panic paths remain
  unverified in a live run.
- **Timing history imports on restart.** The restarted margin session
  reports `timing.available` true with 107,556 worker-seconds reconstructed
  from retained records. Finding 3 is closed on both live runs.
- **A restart does not clear blockers.** The new margin session re-planned
  and re-parked within the same second (events 3632, 3633). Blockers record
  conditions in the world, not controller state. Counters were identical
  across the restart: no work repeated. Worker limit is session
  configuration: margin restarted with 2 implementing workers while
  echo keeps 1.
- **`timing.tasks` is not live yet.** Both runs return null for it. The
  17:00 local install predates the later timing-task change. Verifying a
  fix requires knowing which build a run uses; the working tree moves
  faster than the install.
- **`worker_seconds` sums processes.** Echo advanced 700 s over
  roughly 360 s of wall time while a worker and a check overlapped. Treat
  it as utilization, not elapsed time; concurrent workers can exceed 100
  percent.
- **Repairs convert within limits.** T112 failed one check, then repair
  round 2 integrated cleanly at 15:54:11 with the recorded failure
  evidence. The repair limit matters only when conversion stops, as on the
  nine Docker-blocked tasks.
- **Estimated and reported cost diverge.** At 16:00Z echo reports
  160.4 USD estimated against 370.0 USD reported, a factor of 2.3. Check
  the pricing table before budgeting on `estimated_usd`.

### Monitoring close-out, 18:25Z

The observer stopped after 15:32Z to 18:25Z (17 ticks plus baseline).
Hotel ended stopped and resumable (last event 3634). Echo ended
healthy: 83 of 130 done, 19 integrated, 13 blocked, T121 in flight,
session `run-dac67b00a161a719` alive throughout.

Window totals for echo: done 76 to 83, integrated 12 to 19,
backlog 116 to 130, tokens 519.8M to 627.6M, cost 154.6 to 186.3 USD
estimated and 356.5 to 428.6 USD reported, worker time plus 12,543 s.
Completions: T105, T110, T112 (repair round 2), T119, T120, T116.
T114 blocked on missing infrastructure with three named reasons.

Additional learnings from the final hour:

- **The review phase is event-silent; the planner is not.** A 27.5
  minute milestone review emitted one start event and nothing else, while
  planners stream activity plus 30 s controller heartbeats ("Controller
  waiting for planner, last activity ..."). Extend those heartbeats to
  review; an events-only operator currently cannot distinguish a long
  review from a hang.
- **Two worker slots doubled throughput.** With one slot, one task
  completed every 15 to 30 minutes; with two, every 7 to 10 minutes,
  and worker_seconds tracked the in-flight count exactly (601, 1201,
  1327 s per 600 s interval). No contention anomalies appeared.
- **Reviews keep the backlog honest.** Fourteen new tasks were filed
  during the window and the done count still rose by seven. "Total done"
  is a moving target; integrated count is the stable progress measure.
- **Zero repair churn in the final hour.** All six completions passed
  their checks on the first attempt after the milestone review replanned
  the work. The earlier 57-repair churn concentrated on tasks whose
  check setup hit the Docker network limit.
- **Blocking classes seen in practice:** environment (Docker address
  pools, no host pair, no Proxmox credentials), product decision (C-18,
  T121, T127), and launcher failure (margin exit 126). The system files
  its own unblock work: T125 turns the missing agentlabd deployment
  into a backlog task.
- **Duplicate follow-ups are ignored with the subject named** (events
  7094, 7688), confirming the Finding 2 fix live, twice.
- **Usage cost lands in lumps.** Reports arrive when an agent run
  completes, so a 10 minute interval shows either zero cost or the full
  cost of a finished task (0.5 to 8 USD observed). Per-interval cost
  deltas measure completions, not spend rate.

## Diagnosis fixes, 2026-10-12

This goal addresses Findings 1, 2, and 3 in the source tree. The earlier
findings describe the installed margin run and remain as historical evidence.

- The controller commits a structured shutdown event and session end together.
  It records completion, drain, cancellation, errors, dispatch limits, and
  controller panic. It waits for supervised work to stop before recording exit.
  A recording failure leaves the session open for the next startup to detect.
- Restart reports the previous exit reason and event ID. An unclean exit reports
  the last event ID and an unknown cause. SIGKILL cannot record its own cause.
  Controller panic retains the original panic after recording its exit.
- Rejected findings include a sanitized title and a short content identifier.
  Distinct unnamed findings remain distinguishable. Duplicate handling is unchanged.
- Existing timing records lacked a task report. `status --json` now exposes
  `timing.tasks`; `inspect` exposes the matching task timing in JSON and text.
  Worker, check, and other durations include all saved attempts and repairs.
  Active time merges overlaps. Elapsed time includes gaps between task processes.
  Missing records remain unavailable or partial; unknown ends add no duration.
- Runtime coverage found that read-only stores lacked their artifact directory.
  Preserve the directory so observers classify worker and check records correctly.
  A regression test exercises timing through a read-only store.

Focused coverage includes atomic exit writes, controller panic, rejected findings,
SIGINT, SIGKILL recovery, timing across repairs, overlapping checks, and missing
history. The runtime timing fixture uses a start barrier to guarantee overlap.
`make test` and `make race` pass, each with all 53 runtime tests. The checks
also include Go tests, static analysis, package fixtures, and skill checks.
Darwin arm64 compilation passes.

The live margin controller remains unchanged. Changes remain uncommitted.
Package checks install only in temporary fixtures. No change is installed for
the live run, and no restart or publication occurs. Darwin runtime validation
remains a follow-up.

## Release preparation, 2026-10-12

The release runbook selects 0.8.0 for the new context and observation features.
An isolated candidate includes 63 product and documentation files. Shared
source changes remain outside the real index until the user confirms scope,
as required by `docs/release.md`. Local agent instructions, AXINBOX metadata,
working notes, the simplification review, and the edited improvement research
remain excluded.

The candidate uses VERSION 0.8.0 and passes `make test` and `make race`, including
all 53 runtime tests in each run. The normal binary reports `looper 0.8.0`.
Darwin arm64 compilation and candidate whitespace checks pass. The pinned price
snapshot matches its source checksum. Source files still match the candidate.

The working VERSION and installed binary remain 0.7.1. No content commit,
version bump, user installation, tag, push, or GitHub release occurs during
preparation. Temporary packaging fixtures test installation. The live margin
controller remains unchanged. Commit release content before the version-only
bump, then build and install after scope confirmation. Publication needs an
explicit request.

The exact file list and remaining steps are in `docs/RELEASE-PREP-0.8.0.md`.
Release notes are in `docs/release-notes/0.8.0.md`.

## Review of monitoring actions, 2026-10-12

Reviewed the 16:00Z retained snapshots, current launch handling, public usage
records, and focused regression coverage. No live run or project backlog changes.

- Finish the existing release for shutdown records and task timing. Retained
  live databases contain no structured shutdown records, and the snapshots have
  no task timing. Those observations describe older builds, not missing source fixes.
- Do not add a circuit breaker based only on exit 126. Current source stops
  the controller on confirmed launcher failures and retains work without repairs.
  A process that starts and returns 126 remains an execution failure. One margin
  blocker log is empty, so its underlying cause remains unknown. Diagnose the
  launcher or wrapper before choosing a shared-failure mechanism. Empty logs
  alone do not prove a launch failure.
- Audit cost provenance before changing rates. The mismatch exists within
  individual stored usage reports, not only dashboard aggregation. A echo
  sample records 0.59735 USD estimated and 1.485591 USD reported for the same
  model usage. Estimated cost uses the pinned provider rates; reported cost comes
  from public agent fields. Neither value alone establishes the actual charge.
  Compare endpoint, model, cache counters, and the agent's rate basis. Do not
  apply a fixed multiplier from the aggregate ratio.
- Treat Docker network exhaustion, unavailable hosts, and expiry policy as
  project or environment work. Verify the exact check setup failure before
  choosing a backlog or setup edit. Current Looper uses the accepted setup
  command for both workers and checks; the notes do not establish a distinct
  controller-side omission.
- Add build provenance as a useful follow-up. Several different binaries retain
  version 0.7.1. A commit or build identifier in version and session metadata
  would make deployment verification direct. It need not block the prepared release.
- Leave parked controllers alone. No evidence here calls for a timeout or an
  automatic restart. Historical blockers need their underlying conditions fixed.

Focused tests for launcher failure, retained work, controller panic, and read-only
per-task timing pass. This review changes notes only; the release candidate is unchanged.

## Implementation and local release, 2026-10-12

The user approves the proposed plan and requests a goal. At this goal's start,
another session has already committed the 0.8.0 content and bump in `d87ca35`.
Preserve those commits. Follow-up diagnostics first land as 0.8.1, then the
verified build-stamp correction lands as 0.8.2. No published tag is replaced.

Implemented and committed:

- `a83d909`: retain executable identity in JSON version output, controller
  metadata, and durable session events. Retain public agent provider and cost
  basis in usage records and report unknown or mixed bases in statistics.
  Publish review log identity and 30-second heartbeats. Preserve agent tools,
  result contracts, cancellation cleanup, and existing acceptance checks.
- `ffc70a3`: synchronize the existing parallel runtime fixture. The first full
  candidate run reproduces a timing flake: one short worker ends about one
  millisecond before the other starts. The shared start barrier fixes the test
  without changing production scheduling.
- `a81b33b`: record verified database recovery and mark the old release
  preparation report as historical.
- `5724707`: version-only 0.8.1 bump. Installation exposes missing automatic
  Go VCS metadata in the clean worktree, even with `-buildvcs=true`.
- `1d7629d`: explicitly stamp revision and modified-source state in normal
  builds, race builds, and installation. Fixtures cover clean and modified
  repositories, detached worktrees, version overrides, and archives inside an
  enclosing repository. Archives retain revision `unknown`.
- `29377a8`: version-only 0.8.2 bump after final checks.

Final 0.8.2 validation passes: `make test`, `make race`, all 53 runtime tests in
both runs, build-stamp fixtures, static analysis, packaging, skill checks, and
Darwin arm64 compilation. A final isolated runtime check passes on the clean
release build. It checks task timing and session build identity against Git HEAD.
The installed binary matches the clean build byte for byte and reports:
release 0.8.2, revision 29377a8f7f9083d71f32ffd055aa37d71ec02b3e, modified false.
Installation updates future runs and installed skills; existing controllers
retain their original executable. No branch push, tag, GitHub release, or
Homebrew formula update occurs. Darwin runtime validation remains a follow-up.

Diagnosis decisions:

- All 28 retained margin exit-126 logs are empty. Prompts are small. The lost
  evidence cannot establish the cause. A fixture confirms that current launch
  handling distinguishes a non-executable target from a started target returning
  126. No circuit breaker based only on that exit code is added.
- The cost sample calculates exactly to 0.59734892 USD from the pinned rates.
  The agent reports 1.485591 USD with cost basis unknown. Preserve provenance
  rather than changing rates or applying a multiplier.

Project recovery progress:

- A fresh 18:40Z observation shows margin stopped, and echo active with
  84 done and 13 blocked. Nine blockers cite the old Compose address-pool failure.
- The accepted setup now contains a default-bridge workaround. An isolated
  fixture from the accepted source tip runs that database portion and
  `pnpm db:check` successfully against PostgreSQL 18.6. The SQL round trip takes
  36 milliseconds. Its temporary container and volume are removed successfully.
- Nine guarded requeue requests target T057, T059, T100, T102, T104, T106,
  T107, T109, and T111. A guarded settings request saves the tested setup for
  the next controller run. All ten requests are still pending during synchronous
  review at the final acknowledgement check. Submission is not application.
  Request records: `/tmp/looper-release-requeue-requests.json` and
  `/tmp/looper-release-setup-request.json`.
- T050 needs the expiry-policy choice: an operations setting or a bounded
  per-request field. Keep the seven-day default until the user answers.
- T108, T113, and T114 need the two-host benchmark profile in SPEC section 26.2.
  Recorded evidence says no usable provisioning credentials or second dedicated
  host are available. Host information and configured access remain required.

The goal remains active for controller acknowledgements and unresolved project
inputs. Do not restart the active controller, guess a product policy, or report
unacknowledged requests as applied. Preserve the other session's pending notes
and AXINBOX metadata. Detailed diagnosis: `docs/research/MONITORING-ACTIONS-2026-10-12.md`.

### Goal continuation audit, 19:11Z

The previous goal turn makes concrete progress: the final 0.8.2 build is
installed and verified. This continuation checks current state. Main remains
at 29377a8. The installed release still reports that exact revision with a
false modified flag. Only existing working notes and AXINBOX metadata are dirty.

The echo process, PID 2861537, is confirmed live with `ps`. It moves
from review into planning, and planner activity advances. Ten queued requests
remain unacknowledged, with no request-error events. A bounded wait polls the
same live process and request IDs. Do not resubmit or restart it because a
client observation times out. Completion remains unproven until acknowledgements
arrive and required project policy and host inputs are supplied.

### Blocked audit, 19:12Z

The original implementation turn and both continuations retain the same missing
project inputs: the expiry-policy choice and usable benchmark-host access.
The previous continuation is a verified wait on live PID 2861537 and the exact
queued request IDs. This audit reconfirms that process, advancing planner events,
and nine requeues plus one setup request still pending. The release remains
installed at 0.8.2, revision 29377a8, modified false.

No safe implementation step remains without the missing inputs or a controller
boundary that acknowledges requests. Do not guess the policy, invent host access,
restart the live controller, or claim queued requests are applied. The blocked
threshold now reaches three consecutive goal turns. Mark the goal blocked;
leave the authorized requests queued and the live controller running. Resume
when the user supplies the project inputs or controller acknowledgements arrive.


## Notes action review, 2026-10-12, 19:27Z

Read the full notes and check current request acknowledgements. The installed
binary remains 0.8.2 at revision 29377a8, modified false. Earlier shutdown,
finding identity, timing, build identity, cost provenance, and review visibility
work is complete. Darwin runtime validation and live Zcode transport validation
remain follow-ups. Publication remains outside this review.

The ten requests are no longer pending. The setup request
`settings-545679dbaf4e41e2` is applied: saved for the next controller run.
All nine requeue requests have conflict acknowledgements: "Wait until active
work finishes before requeuing this task." They did not reopen the tasks.
Retry requires fresh guards after checking the current task and session state.

Echo PID 2861537 exists at the first process check, then disappears
during this inspection. At 19:26:57Z, status and doctor report no controller
ownership and retained work. Process records show T115, T132, and T128 ending
around 19:26:46Z. The last retained event is 8020 at 19:26:42Z; no exit reason
is recorded. The cause remains unknown. Do not infer a crash or request failure.
The retained view reports 84 done, 14 blocked, and 20 integrated. It does not
match an active controller.

Next project actions: establish why the controller stopped, retry the nine
requeues with current guards, and resume retained work with the saved setup.
The expiry-policy choice and benchmark-host access remain required inputs.
This review updates notes only. It does not restart a controller, change a
project backlog, resubmit requests, install a build, or publish a release.

## Echo integration error, 2026-10-12, 19:51Z

The user reports `looper tui` exiting with "project files changed during
integration; verified work is retained without marking the task done".
Read-only status, doctor, events, Git snapshots, and check artifacts establish
the cause. No controller or project edits occur during this investigation.

- The failed restart is session `run-030588487ba971b6`, installed Looper
  0.8.2, revision `29377a8`. Events 8021 and 8022 record its start and error
  shutdown at 19:50:44Z. No controller owns the project at observation time.
- A retained publication belongs to T115, attempt `task-f0840342fc489adf`.
  Its verified commit is `8f0104cd27cdabe6b2584635439ff892ee4462e5`.
  The journal records `ok: true`; the retained verification log ends with
  passing tests. The task remains unfinished.
- The accepted tree is `0f96dc87d867b1a600d006a05da4cf4bdaa0ef80`.
  The candidate tree is `5a1b6465ab1ef188d8919146c290bb0f810db178`.
  Repeating both snapshot comparisons with a temporary Git index yields
  `c1991927972480a92f34027d4bbf6230db5d9655`, which matches neither.
  These comparisons leave the user's index and files unchanged.
- Relative to the accepted tree, 17 files differ: submission expiry wiring,
  operator configuration, documentation, and conformance coverage. Examples
  include `packages/server/src/proposals.ts`, `deploy/compose/docker-compose.yml`,
  and `conformance/expiry/expired-submission-refused-without-sweep.fixture.json`.
  Their modification times range from 18:39:58Z to 18:58:20Z. They precede
  T115's check completion around 19:26:46Z. File contents do not establish
  which person or process made those edits.
- `publish()` in `internal/looper/integration.go` accepts only the complete
  accepted tree or candidate tree. It applies the candidate only when the
  accepted-tree comparison matches. This restart fails that comparison and
  exits without applying the candidate. The guard protects existing edits.
  The message's "during integration" wording does not establish when edits
  occurred. The previous controller's exact exit reason remains unrecorded.

Evidence and separate binary patches for local edits and T115 are retained in
`/tmp/looper-integration-diagnosis/`. Recovery must preserve the local edits,
restore the accepted Looper tree, resume retained integration, then merge and
verify the local edits against the integrated result. Git HEAD is older than
Looper's accepted tree; restoring HEAD is not equivalent. Do not delete the
runtime state or mark T115 done by hand.

Smallest useful improvement: report the differing file paths and both expected
states in the integration error, with recovery guidance. A regression fixture
should edit an unrelated project file before publication, assert the diagnostic
names it, and confirm the file, task, and publication journal remain retained.
Existing publication guard tests pass with `go test ./internal/looper -run
'^TestPublish' -count=1`. No source change or live recovery is requested.

### Diagnostic fix

The user requests a fix. The integration error now identifies the task,
accepted tree, verified candidate tree, and retained runtime directory. It lists
up to 20 differing paths per tree and reports any remaining count. Recovery
guidance tells the user to preserve local edits, restore the accepted tree,
resume Looper, and merge and verify local edits afterward. The comparison and
publication rules do not change.

The new regression test adds an unrelated local file before application and
after application. Both cases reject publication and retain the file, staged
Git index, candidate files, task status, accepted tip, and durable journal.
The focused publication tests, full Go suite (`go test ./...`), static analysis
(`go vet ./...`), and diff checks pass. No installation or echo recovery
occurs as part of this diagnostic change.

### Authorized echo recovery, 20:04Z

The user asks the agent to perform recovery. A fresh observation confirms no
controller owns echo and the saved reverse patch still passes its check.
Back up the original local patch, verified T115 patch, current status, user
index, and task file to `/home/user/.looper/recovery/echo-20261012/`.
Reverse only the saved local patch, then run `looper start` from echo.

The new session is `run-f7803453a9ce5f6b`, PID 2662749, release 0.8.2.
At 20:05:02Z, controller ownership and view matching are true. T115 is done,
the publication journal is clear, and the accepted tip is its verified commit.
Planner events continue through 8050. No task status is edited manually.

The local edits are restored in `/home/user/echo-local-recovery`, branch
`recovery/local-edits-20261012`, based on T115's integration commit. Three
conflicts in two files combine the event notifier and expiry settings in
`http-server.ts` and `listener.ts`. Both settings remain in every affected
service object. The resolved changes are staged. A separate merged binary patch
is saved beside the original backup. No commit or publication occurs.

Pinned dependency installation, build, required-database tests, and staged diff
checks pass. Verification uses a temporary PostgreSQL 18.6 container on the
default bridge with an assigned loopback port, independent of the live run.
Service conformance passes all 48 regular cases and the recovered expiry case
(49 total, zero failures or errors). Temporary database cleanup succeeds.
Verification logs and exit codes are copied to the durable recovery directory.

At 20:09:05Z, the same controller owns echo, the view matches, T115 is
done, and the publication journal remains clear. The event cursor advances from
8033 to 8080 during this recovery. The live project retains only Looper-owned
changes; the recovered local edits stay staged in the separate worktree.

## Docker postgres accumulation, 2026-10-12, 20:25Z

Found during a host disk-space check. The root filesystem is 89 percent full
(129G of 146G used, 18G free). `/var/lib/docker` holds 40G and grew by 24G
during the inspection itself. `docker ps` lists 85 `looper_*` containers, all
running: 83 postgres instances plus two task-named databases. All are
`postgres:18.6-alpine` pinned by digest.

- **The accepted setup command provisions one postgres per task run.** The
  echo profile (`~/.looper/echo-5b2241b5/runtime/profile.json`)
  names the container from `LOOPER_RESOURCE_PREFIX`. Every task receives a
  unique prefix, so the `docker container inspect` guard never matches and
  each task starts a fresh container on the default bridge network. The
  database is required: the verify command (`pnpm test`) needs `DATABASE_URL`.
  Compose stays unusable on this host ("all predefined address pools have been
  fully subnetted"), so the setup script runs `docker run --network bridge`
  with a digest pin, a free loopback port, and matching durability settings.
- **Nothing removes the containers.** The setup script only creates. Task
  agents sometimes remove their own (`t128`, `T115` notes record "removed
  afterwards"), but no controller path enforces it. Containers from sessions
  that ended hours ago remain running. At observation, the live echo
  daemon (PID 2662749, session `run-f7803453a9ce5f6b`) dispatched new tasks
  every few minutes, so creation is ongoing.
- **Two containers are agent-made, not setup-made:** `looper_t132_pg` and
  `looper_2639a612be532232ed96_t128_pg`, private test databases named by
  their tasks.
- **Looper-side implication:** a session teardown or container lease that
  removes `LOOPER_RESOURCE_PREFIX` resources would stop the accumulation.
  Until then, growth is one container plus volume per task run.

Cleanup path: stop finished sessions, then remove `looper_*` containers and
their volumes when no live session owns the prefix. The echo session
was live at observation; do not stop it without user confirmation. Docker
(40G) plus `~/.looper` (9.9G) hold most of the recoverable space; the rest is
project build artifacts outside Looper's scope (`~/margin/target` 12G,
`~/uhm/target` 2.4G, Go build cache 2.2G).

### Accumulation audit, 20:26Z

The user asks to check this finding. Current Docker evidence confirms the
accumulation: 88 containers total, 87 running PostgreSQL containers. Of those,
86 have Looper-related names: 59 start with `looper_`, and 27 start with
`sw-looper`. All 86 have a Docker volume mount. Some started on October 11.
The remaining PostgreSQL container belongs to `shared-work-dev`.

Docker reports 127 volumes totaling 8.509 GB, including 1.921 GB classified
as reclaimable. The root filesystem remains 89 percent full with 18 GB free.
These figures do not independently verify the earlier 40 GB directory size
or its reported growth. Docker's aggregate storage report and directory size
measure different things.

The saved echo setup creates a container on the default bridge. It uses
`LOOPER_RESOURCE_PREFIX` and an inspect guard, but contains no `docker rm`,
`--rm`, or cleanup trap. The verify command contains no cleanup either.
Source confirms that the prefix derives from the operation artifact directory
(`agent.go:339`), not only from a task or controller session. Worker invocations
and candidate checks can therefore create separate resources for one task.
Revise the earlier "one container per task run" description to one per distinct
operation prefix that reaches setup. The actual container count per task can
be greater than one.

At 20:26:34Z, echo session `run-f7803453a9ce5f6b` still owns the project.
No containers, volumes, or networks are removed in this audit. Prefixes and
container age alone do not establish that deletion is safe. A lifecycle fix
needs explicit resource ownership and cleanup after workers and checks finish,
plus recovery for resources whose owner ended. A trap in the setup shell alone
would remove the database before the later worker or check uses it.

### Resource lifecycle implementation, 2026-10-12

The user authorizes the lifecycle fix and removal of confirmed leftovers.
The first regression run fails because both successful and failed checks leave
their fixture database behind. The worker fixture also lacks cleanup evidence.

Implement a project-independent cleanup contract. Setup and agents receive
`LOOPER_RESOURCE_CLEANUP_FILE`. They register an idempotent Bash script before
creating external resources. A durable `resources.json` records the operation
directory, prefix, controller session, process identity, status, and errors.
The worker owns the setup-to-report lifetime; the check owns setup, verification,
and assessment. Nested agent calls reuse that lifetime. Other agent operations
have separate leases. Cleanup runs after the operation finishes, not after setup.

Cancellation retains ownership and resources. Recovery preserves leases for
unfinished workers and checks, skips live owners, and reclaims completed work.
Cleanup failures retain a retry record and emit an event without changing the
verification outcome or consuming repairs. Cleanup runs from the artifact
directory with a separate 30-second deadline. Invalid ownership fails closed.
Linux uses the process start identity; Darwin uses the process start time from
`ps`. No broad Docker removal is built into Looper.

Echo's prepared setup registers Docker cleanup before provisioning. It
labels private containers with the exact operation prefix and artifact directory,
records their IDs, checks both labels before removal, and removes their anonymous
volumes. Two guarded settings requests are acknowledged as applied, with the
setup saved for the next controller run. A real Docker fixture confirms that
worker and check containers and their volumes disappear after completion.

The old echo controller receives a graceful drain request. T124 and T126
remain active at 20:49Z; their databases remain protected. Installation and
restart initially wait for the completed drain. After 25 minutes, the drain still
waits on T124's verification and T126's worker. Use the tested cancellation and
resume path to activate the fix. Verify the old session and process identity,
send SIGINT, and confirm shutdown event 8759 records cancellation with exit 130.
Both tasks retain their work and logs. Register their three remaining private
databases in durable leases with exact container IDs and zero-client guards.

Host cleanup removes 87 completed-operation PostgreSQL containers and their
unshared volumes. The audit maps exact prefixes to retained operation directories
and task state, checks recorded process identities, then rechecks zero connected
clients immediately before removing each container by ID. Two older T054
databases lack process sidecars but map to the completed task. The task-named
T132 database is separately identified in the prior audit and its task is done.
Thirty empty Compose networks belong to those retired operations and are removed
by ID. Shared development services, unfinished tasks, and unidentified volumes
remain untouched. Free root disk space increases from 18 GB to 23 GB.

Audit manifests, removal results, prepared setup, and the real Docker fixture
result are retained in `/home/user/.looper/recovery/docker-cleanup-20261012/`.
The existing integration diagnostic changes and recovered echo branch
remain separate work. Source changes are not committed or published.

Final validation passes: the full `make test` checks (54 runtime tests), the
full race checks on the first candidate, the final Go race suite, and focused
ownership, deadline, failure, cancellation, and recovery tests. The additional
runtime test kills the controller with SIGKILL and confirms that its abandoned
lease survives until resumed work finishes. Both cancellation and SIGKILL
recovery fixtures pass. Darwin arm64 compilation passes; Darwin execution is
not tested here.

The final labeled Docker setup also records container IDs at creation and
removes a stale ID file before replacement. Its real Docker fixture passes after
this change. All three guarded setup requests have applied acknowledgements,
with the final script saved for the next controller run. The script remains
idempotent when a candidate operation reuses an artifact directory.

The normal fixed binary is installed and matches `build/looper` byte for byte.
It reports 0.8.2, revision `d66ef125c3a98bf914e3dddaa050af4028ba74bb`, modified
true. That intervening commit belongs to another session's notes work; preserve
it. The resource fix is still uncommitted. No version bump or publication occurs.
At 20:56Z, the old controller still drains: T124 has advanced to verification,
and T126 continues implementation. Do not claim the active controller uses the
installed fix until its replacement starts.

The first replacement, `run-d46bbe33227d38fb`, starts on the fixed build at
21:06Z. It resumes T124's verification and T126's worker. Recovery cleans both
T124 leases and retains T126's database until its worker finishes. Source and
logs remain retained; task status is not edited manually.

Activation exposes a separate command precedence defect. Retained operations
reuse the old plan's setup command before the controller replans, despite a
configured setup saved for the new run. Both new regression tests fail for this
reason. Workers and checks now apply the immutable operation's configured setup;
checks also apply its configured verification command. This keeps startup
configuration authoritative without changing scopes or repeating planning.
The focused tests pass. Repeat full validation and replace the controller with
the command-precedence correction before claiming cleanup is active.

The final command-precedence build passes `make test`, including all 55 runtime
tests, the Go race suite, static analysis, packaging, build stamps, and skill
checks. Both real-process recovery fixtures also change setup and verification
commands between runs and confirm that resumed workers and checks use the new
values. The real Docker fixture passes on the final installed binary. Darwin
arm64 compilation passes again. Final logs are copied to the recovery directory.

Cancel the interim session through the same retained-work path, capture its
remaining container IDs, and append guarded cleanup to its leases. Preserve any
cleanup the worker already registered. The final controller is
`run-ac9291e173998d32`, PID 1785667, started at 21:12:54Z. Its build matches the
installed normal binary: 0.8.2, revision `d66ef125`, modified true. At 21:16Z,
ownership and view matching are true. T124 is done; T126 is retained for resume
while the controller replans. The saved setup exactly matches the tested script,
and no nonempty setup environment override is present.

Three migrated T124 operation leases clean their old databases during recovery.
Two old T126 databases remain under retained leases until that task finishes.
The shared development PostgreSQL service remains outside cleanup. Unknown
unattached volumes also remain untouched. The final controller uses configured
commands at each execution boundary, even while its persisted plan still shows
the previous setup during replanning. No backlog status is edited manually.

## Charlie bootstrap failure, 2026-10-13, 11:57 local

The user reports `looper` in charlie failing at bootstrap with
`execution: exit status 1`. The bootstrap event log
(`~/.looper/charlie-ec294870/runtime/bootstrap-35de505f7f0949b9/events-00.jsonl`)
shows the spawned `claude` CLI failed its first API call with HTTP 400,
"Credit balance is too low" (`billing_error`, request
`req_011Cfz37kF1SLYTgq1pEgBkq`). The profile pins `agent: claude`, which
authenticates through `ANTHROPIC_API_KEY`. Not a Looper or project defect:
the Anthropic API account behind that key has no remaining credit. Fix on
the user side by topping up the balance or switching the agent, then rerun.
The bootstrap died before task creation, so a fresh run starts clean.

Resolution: run `CLAUDE_BIN=claude-alt looper`. Looper resolves the claude
agent command from `CLAUDE_BIN` (config.go), so the user's existing Z.AI
wrapper supplies the token, base URL, and GLM model mapping. The `pass`
entry resolves without prompting. Caveat: the wrapper calls `pass show` per
agent invocation; a cold gpg-agent cache could block a headless run.

### Follow-up diagnosis after the rerun, 12:01 to 12:18 local

Four sessions in `state.db`, none reaching a controller:

- 11:57 `run-39e9fe669896fa8f`: the billing failure above, status failed.
- 12:01:43 `run-4f39faa5451b464d`: cancelled after 4.7 s, hooks and init
  only. Model glm-5.3[1m], apiKeySource none, so the wrapper was active.
- 12:01:51 `run-c7732d328275a1d1`: cancelled after 16 minutes. This is the
  real attempt. The bootstrap agent worked normally for about 2.5 minutes
  (32 assistant messages, 20 tool results, reading the design and code),
  with the last timestamped event at 10:04:23Z. The log then shows 5,222
  `thinking_tokens` ticker events with no further assistant output and one
  `api_retry` (error "unknown") at line 7518, spanning 13.5 minutes until
  the user interrupted. The turn stalled mid-completion on the gateway.
- 12:18:03 `run-005db0f2f6f1eb17`: cancelled after 1.9 s.

No Looper defect: sessions, processes, and cancellation are recorded
correctly, the charlie tree is clean, and no backlog was created. The
wrapper's `API_TIMEOUT_MS=3000000` (50 minutes) removes timeout pressure,
so a stalled gateway stream hangs until a human interrupts instead of
erroring and retrying. A post-mortem probe through the same wrapper
returned promptly, so the stall was transient. Next step for the user:
rerun `CLAUDE_BIN=claude-alt looper` in charlie. Optional hardening:
shorten `API_TIMEOUT_MS` in `~/bin/claude-alt` so dead streams fail fast.

### TUI shows STOPPED during bootstrap, 12:24 local

The successful rerun (session `run-2fc4e78638cb970b`, foreground) displays
"LOOPER STOPPED" in the TUI header while the bootstrap agent works. Cause:
`StatusLabel` (internal/ui/dashboard.go) reports STOPPED when the poll
returns no published controller view, and no view exists until the engine
starts after bootstrap. The run history lines come from state.db, so they
update while the banner claims STOPPED. Improvement candidate: a distinct
BOOTSTRAPPING label while `controller.json` names a live process that has
not yet published a view. The 12:24 bootstrap streamed about 9 KB/s on
glm-5.3 through the wrapper, healthy unlike the earlier stall.

### Bootstrap visibility implementation, 2026-10-13

Implements the improvement above, authorized by the user as "implement all":
a distinct BOOTSTRAPPING state, an evidence-driven braille spinner, and
last-activity age in the TUI.

- The observer synthesizes a snapshot before the controller publishes its
  first view: a live owner from `controller.json` plus a missing or stale
  `view.json` yields a bootstrap view carrying the newest
  `bootstrap-*/events-*.jsonl` path, size, and idle seconds
  (internal/looper/dashboard_data.go). A dead owner still reports nothing,
  so STOPPED keeps its meaning.
- The TUI shows BOOTSTRAPPING with a `bubbles` braille Dot spinner that
  animates only while the bootstrap event stream grows between polls, with
  a five second grace period for sparse writes. A stalled stream freezes
  the spinner and states "no agent output for Xm" after one minute. The
  board panel names the stream size, output age, and the [l] log shortcut.
- `plannerLog` accepts bootstrap streams, so [l] shows readable bootstrap
  agent activity through the existing activity parser.
- Coverage: label table case, board evidence and stall rendering, spinner
  growth lifecycle through `Update`, observer synthesis including stale
  view and dead owner cases, and bootstrap log path validation.

Uncommitted; no install or publication.

## Charlie diagnosis, 2026-10-13, 11:21 to 11:24Z

Looper-diagnose observation of `/Users/air/dev/charlie`, requested by the
user. Installed Looper 0.8.2, revision `397baaf09057`, modified false. No
fault is established. The run is healthy.

- Session `run-5b6a18d9ff145e6c` (PID 62187, `looper tui`, foreground)
  owns the project. It started at 11:18:40Z. Controller ownership and view
  matching are true.
- Board: 3 done, 52 todo, 0 blocked. T010 ("Brewing data framework") is in
  flight with zero repairs.
- The worker is active. Its agent stream grew from 1,568 to 23,789
  estimated thinking tokens during the observation, at roughly 113 tokens
  per second, with no `api_retry` events. This is a long thinking phase on
  a large task, not the gateway stall seen earlier the same day.
- The previous session `run-2fc4e78638cb970b` ended uncleanly. Resume
  events 201 and 202 record `previous_exit_reason: "unknown"` with last
  event 199. The detection and the retained-work resume worked as designed.
  No shutdown event exists, so the end was a hard kill or a closed
  terminal, not a SIGINT drain. Cause on the user side; no Looper defect.
- Usage at observation: 5.9M tokens, 2.46 USD estimated against 7.66 USD
  reported. This matches the known estimated-versus-reported provenance
  difference already documented. No new finding.

Next useful evidence if the run misbehaves later: the same status, doctor,
and event commands, plus the worker stream tail to separate generation
from a ticker-only stall.

## Test suite status on Darwin, 2026-10-13, 13:35Z

Correction to the diagnosis above: the unclean end of
`run-2fc4e78638cb970b` at about 13:07 local was caused by this Looper
development session, not the user. A `pkill -f "looper.t"` meant to stop a
stuck test binary also matched `looper tui` and killed the live charlie
controller. Retained-work recovery behaved as designed; the 13:18 session
resumed with no lost work. Lesson recorded: process patterns must not
match live controllers.

Full-suite findings while validating the bootstrap visibility work:

- The `internal/ui` package passes with the new bootstrap coverage.
- The `internal/looper` package fails on Darwin at clean HEAD 397baaf
  (verified by stashing the working tree and reproducing). The failures
  are independent of the bootstrap visibility change.
- Failure class 1, path duality: TestParse* compare a `/var/folders/...`
  root against a `/private/var/folders/...` spelling of the same
  directory. Darwin resolves the `/var` symlink where the flag path does
  not. Nine config tests fail on string comparison.
- Failure class 2, publication guard: TestRunPublishesAfterAssessmentTimeout,
  TestRunNonzeroAssessmentExitStillPublishes,
  TestRunWithoutAssessmentAddsNoProcess,
  TestCancelDuringAssessmentResumesVerification, and
  TestLargeTaskRunsFromCompleteSnapshot report runtime files
  (`plan-*`, `state.db-*`, `index-*.lock`) inside tree comparisons, so
  publication refuses to apply candidates. Likely the same root: symlink
  evaluation confuses repo-root or worktree boundaries on Darwin.
- Failure class 3, daemon fixture hang: TestRunDaemonReadinessAndCleanup
  blocks on an `__exec codex exec` helper that never returns. The first
  timed-out run also left a detached test daemon behind; both were
  cleaned up. A wedged run may also swallow the Go test timeout.
- Prior validation of this tree ran on Linux. Darwin runtime validation
  was already an open follow-up; these are that follow-up arriving.

The bootstrap visibility change remains uncommitted with green UI tests,
a green build, and clean vet. Fixing the Darwin suite is separate work
that needs its own decision.

## Charlie drain after sleep diagnosis, 2026-10-13, 13:08–13:10Z

Requested diagnosis using looper-diagnose; no restart, cancellation, project
edit, or implementation requested. Installed and running build: 0.8.2,
397baaf09057, unmodified. Session run-5b6a18d9ff145e6c, controller PID 62187.

- Observed: controller ownership and view matching remain true, draining=true,
  5/62 done, T009 implementing. Event cursor stays 536 across observations;
  last tool event is Bash at 12:31:19Z. Worker log stays 7,433,348 bytes,
  last modified 13:00:27Z, ending with api_retry (unknown error, attempt 1/10).
  No new output is observed after full wake. This supports a quiet API wait,
  not proof of a permanently hung process or a known network failure cause.
- macOS power log: clamshell sleep 14:31:44 local, intermittent dark wakes,
  full lid wake 15:06:25. Sleep plausibly interrupted the API connection;
  causation is not established. claude-alt sets API_TIMEOUT_MS=3000000
  (50 minutes), so a quiet request can wait a long time before failing.
- Controller, supervisor PID 57957 (matching 14:13:52 start), and Claude child
  PID 57958 remain alive. T009 has retained modified and newly created files
  in its private worktree, but no completed check or integration record.
- Confirmed Looper defect: doctor says worker_process_missing and status
  reports running=false for that live process. controller.go runIdentityCommand
  only reads Linux /proc; Darwin sidecars lack identity. observeWorker requires
  a nonempty matching identity and mistakes unknown for absent. Expected:
  platform-appropriate identity checks and explicit unknown evidence.
  Smallest fix: Darwin identity implementation shared with observation/timing;
  verify current-process observation on macOS plus exited and reused PID cases.
- Visibility defect: fresh STOPPING snapshots and Finishing active work hide
  the old worker activity and API retry. Expected: drain identifies the pending
  task, last output age and latest retry/wait evidence without asserting progress.
  Verify with a quiet stub worker during drain; snapshot refresh alone must not
  imply worker progress. Drain intentionally stops scheduling new tasks and
  waits for active work; waking does not clear drain.

Papercut reports: pc_01M4TP48PG72TBV66284QT3VM9 (drain visibility),
pc_01M4TP48Q844MED6GA2WX1HVVZ (Darwin false missing-process warning).
No live processes were signaled or restarted. Recovery, if requested, should
use a controlled interrupt retaining work followed by resume; avoid broad
process-name matching and account for the broken Darwin signal identity check.

### Drain resolved; log and statistics readability, 2026-10-13, 13:11–13:15Z

User asks whether Claude logs were checked, why the overview says the worktree
was removed, and requests easier logs/statistics formatting. Rechecked the
Looper-owned Claude stream (not private agent transcripts). At 13:11:24Z it
still ended in the same API retry, with no growth since 13:00:27Z. It then
recovered without intervention: event 537 at 13:11:56Z is fresh Bash activity;
538–539 record structured output and a result at 13:13:01Z. T009 passes its
executable check at 13:13:19Z (90 tests per retained result), integrates as event
545, and events 546–547 record a clean drained shutdown with exit 0. Two
follow-ups were added, leaving six completed tasks out of 64. No restart needed.

The worktree message originates only from attemptDiff. Successful tasks remove
their temporary worktrees in engine.result; retained logs remain available.
The user's log screen selects completed T010, while the overview names active
T009. T009's worktree was present during diagnosis. The original selection that
triggered the error is not retained, so T010 is likely, not proven. The global,
unqualified error persists on the overview and incorrectly suggests work loss.

Changes in this turn (preserve preceding uncommitted bootstrap work):
- Completed-task missing worktrees open an informational diff view naming the
  task and explaining cleanup, with directions to retained logs. Other stat
  errors retain the actual cause and task ID instead of claiming removal.
- API retry records become readable activity. Structured-only logs without
  recognized actions show an unknown-progress explanation rather than raw JSON;
  plain-text tool output remains available.
- Log presentation collapses repeated blank lines and highlights suites,
  summaries, passes, failures, and retries. All nonempty text remains available.
  Log/diff footers show back and scroll shortcuts; completed task logs are labeled.
- Statistics headings and effort bars have color, checks distinguish success
  and failure, daily headers share the data column widths, and leading days
  without recorded effort or usage are summarized rather than filling the chart.

Two new regression cases failed before the changes (cleanup error and raw retry
JSON). The full internal/ui suite passes, including viewport sizes and scrolling;
focused Looper diff/log/activity tests pass. go vet on both packages and diff
whitespace checks pass. Inspected the rendered 100x24 statistics fixture. Full
Darwin suite remains subject to the previously documented unrelated failures.
No install, commit, publication, or live-run mutation. The Darwin process identity
bug remains a separate unresolved issue; these edits do not fix process absent.
Papercuts: pc_01M4TPDZCFBXF1CDV9NXTDZE1C and pc_01M4TPDZD6DC0FDDWSB49RDJCN.

### Clear terminal outcome after TUI drain, 2026-10-13

The user shows the local TUI returning silently to the shell at 15:13:20 and
asks whether it died. Events 546–547 confirm the clean drain at 15:13:19;
runDashboardController discarded normal engine output and printed only errors
after Bubble Tea restored the terminal. The clean shutdown was invisible in
shell scrollback. Papercut pc_01M4TQESVAK9AHDV8SN8A72NBX.

The local dashboard wrapper now prints its recorded session exit reason after
returning from the TUI. Drain says active work finished and Looper stopped
cleanly, followed by a resume command with a reminder to use the usual agent
settings. Cancellation says work is retained; completion, no runnable tasks,
and dispatch limit have distinct messages. Missing or inconsistent exit records
fall back to the actual exit code and an events command, never an invented
success reason. Existing error output and exit codes are preserved. The query
matches the exact controller session, so another session cannot supply its reason.

Regression: drain and cancellation tests fail before the change due to empty
terminal output, then pass afterward. Focused local-dashboard drain, cancel,
error, session matching, completion-message and missing-record checks pass;
go vet and diff whitespace checks pass. The pre-existing full controller
completion fixture fails on this Darwin machine: despite its intended finished
state, it enters review and tries /bin/false (absent here). That unrelated
fixture issue is not changed. No installation, restart, or publication.

### Agent identity and overview hierarchy, 2026-10-13

User requests the current agent name and easier scanning of the overview,
with a screenshot of planning in charlie. Planning/review snapshots now carry
an activity_agent; planning uses the captured operation configuration, and
clears the name when it ends. Controller metadata retains the bootstrap agent
for observers before the first snapshot. Worker rows show each attempt's agent.

The operation and agent appear before long activity paths. The overview uses
bold operation/project labels, green completion, blue work counts, yellow
blockers, and dim metadata, paths, queue/capacity and timing. Text labels stay
available without color. Existing unrelated working-tree changes are preserved.

Validation: full internal/ui suite; focused snapshot, planner, observer,
bootstrap and build checks; go vet for UI and Looper; diff whitespace check.
Agent visibility is checked at widths 45, 80, 100 and 160. No installation,
commit, publication or live-controller restart. The previously recorded full
Darwin suite failures remain outside this change.

### Startup label wording, 2026-10-13

Replace CONNECTING with LOADING while the TUI waits for its first snapshot.
The user pointed out that connecting suggests network activity; loading
describes fetching the initial presentation state for local and attached views.
Updated the existing state-label test; internal/ui tests pass.

### Commit and local installation validation, 2026-10-13

User authorizes committing all pending work, pushing main, building and
installing. Full UI suite, focused Looper dashboard/log/planner/bootstrap/
observer/snapshot/build checks, dashboard drain/cancel/error cases, and
go vet ./... pass. A broader selection reproduces the documented Darwin
failures in TestLargeTaskRunsFromCompleteSnapshot (runtime paths entering
publication comparisons) and TestDashboardControllerCompletion/complete
(absent /bin/false). These pre-existing issues remain unresolved.

## Echo check wedge, 2026-10-13, 06:35Z

The echo controller (run-ac9291e173998d32) sat idle from 03:40 to 05:54
local time because one check's verify command hung forever. Findings from the
post-mortem:

- The check ran `pnpm test` in worktree check-5e2945f97f4982f6 at integrate
  commit 0624940. A CLI test failed with EADDRINUSE on the fixed default
  operations port 127.0.0.1:9090 (a concurrent review session's `shared-work
  serve` held it). The failing start path leaks the already-bound main
  listener, so the test process never exits; `node --test` has no default
  timeout, so the suite hangs. Reproduced end to end outside the daemon.
- The verify process had no timeout and no liveness watchdog: "1 checking"
  persisted for ~3 hours while no task could finish, and the dead check held
  its leased Postgres container for the same period.
- Session cleanup retried and logged "context deadline exceeded" on every
  task completion while the check hung; it could not reclaim the task's
  resources until the verify process died.
- The verify log lagged about 30 lines behind the process (buffered recursive
  pnpm output), so the log looked frozen mid-suite and the spec reporter's
  failure detail (printed only at run end) was never captured. The recorded
  failure evidence carries no cause.
- I unblocked the run by signaling the stuck runner; the signal killed the
  parent (no --report-signal installed on that process), the check was
  recorded as failed, and the controller began repairing T151 although T151's
  own work was sound. The repair re-provisions the benchmark VM pair.

Follow-ups for looper: add a configurable timeout (or progress watchdog) to
check verify commands; flush or tail verify output so the log tracks the
process; capture partial output on abnormal termination so failure evidence
names the failing test; make sure a dead check's leased resources are
reclaimed without waiting for the next completion.

Resolution addendum, 2026-10-13: the echo-side follow-ups are closed.
Task T215 (98dc0b3) fixed the leaked-listener catch path and moved the CLI
suite's operations port to ephemeral; the runner-level per-test timeout
(--test-timeout, SHARED_WORK_TEST_TIMEOUT_MILLIS override) landed as PR #1 on
nibzard/echo from branch fix/port-collision-hang, commit 0d3f57c.
The looper-side follow-ups above (verify timeout, streamed output, partial
capture) remain open.

## Release 0.8.3, 2026-10-14

The user runs the release runbook and picks 0.8.3 from HEAD. The untagged
0.8.0 through 0.8.2 stay untagged by choice, so v0.8.3 is the first published
tag since v0.7.1. The 0.8.3 notes state that those entries are included.

Release notes land first (a67821f). The full suite passes on that tree: go
test, vet, build stamp checks, 55 runtime tests in 100.7 seconds, package
smoke, and skill regression. The version bump follows as its own commit
(80ba239). The release helper repeats the full suite against the bumped tree
(55 runtime tests in 107.7 seconds) before publishing.

Publication: tag v0.8.3 on 80ba239, main and tag pushed, GitHub release
created from docs/release-notes/0.8.3.md, and the tag archive downloaded,
verified, and hashed into Formula/looper.rb as f48cbdd. The installed binary
reports release 0.8.3, revision f48cbdd, modified false. That revision adds
only the formula change to the tagged content. Existing controllers keep
their previous executable.

## Echo follow-up control, 2026-10-14

The user requested fixes for cleanup, evidence retention, and follow-up
scheduling. Credential rotation, external publication controls, and live
infrastructure changes are outside this change.

- Observed: Echo T125/T137/T138/T141 repeatedly reported the same
  missing access. T170 emitted an operator-only publication follow-up;
  T179 then ran as a coding task. Retained prompts and structured results
  establish the sequence without relying on private agent reasoning.
- Cause: `addFinding` deduplicated only normalized titles and appended every
  finding as `todo`. No ownership marker survived into the ready queue.
- Change: follow-ups carry `owner`, `key`, and `existing_task_id`. Repeated
  keys or explicit task references record evidence in the task-linked journal.
  Existing acceptance criteria and completed status remain intact. Finding
  identity tags are excluded from task contract hashes, so new evidence
  cannot invalidate a running worker. Operator ownership remains in the hash.
  Keys use existing task tags, so project backlog schemas need no migration.
- Operator work becomes blocked with an explicit unblock condition and a
  `looper:operator` tag. The scheduler excludes that tag even after a generic
  retry. A narrow legacy wording check also excludes tasks explicitly
  assigned to an operator. This is scheduling policy, not a security sandbox
  or a substitute for enforcement of external-action permissions.
- Echo owns the maintained benchmark cleanup helper and its fake-HTTP
  regression tests. The helper uses Agentlab's supported POST destroy route,
  validates exact ownership, fails on unavailable inventory, and verifies
  physical absence. No Agentlab API extension was needed. Historical cleanup
  scripts and active resource leases remain unchanged.
- Recovered Echo evidence lives in `benchmarks/evidence/2026-10-14-recovery/`.
  Its manifest records hashes, source paths, redactions, and missing remote
  reports. The original T170 write-up remains missing; its patch is rebuilt
  from the retained commit. No measurements or infrastructure actions were repeated.

Regression tests first failed on duplicate creation, operator dispatch,
lost identity, reopening completed work, and invalidating active contracts.
A legacy wording regression also verifies that operator-facing product
requirements remain coding work.

Validation: `make test` passes, including 55 runtime tests, build stamp checks,
package smoke checks, and skill checks. After the final classifier refinement,
`go test ./...`, `go vet ./...`, and focused race tests pass. Echo's
29 root tests pass, including 12 cleanup cases. All 221 recovered file hashes
match, available source hashes match, and every archived JSON file parses.
Source changes are not installed, published, or applied to a running controller.


## Bravo bootstrap sources and skill scope, 2026-10-14

Bravo session run-0f555d74014a88ae accepted a bootstrap source pointing
at to-do.json.context/bootstrap-73c63b41735051bf/backlog.json. The retained
snapshot contains an empty backlog. Removing the bootstrap worktree made
that source unavailable to T001. This is a source validation defect, not
missing product requirements.

Bootstrap now rejects private context paths, absolute paths, and paths
outside the project before saving the backlog. The prompt explains source
ownership. A stub-agent regression reproduced acceptance before the fix.
Existing run state and contracts are not rewritten by this change.

Rename todo-json-manager to looper-backlog, git-conventional-commit to
git-commit, and release-runbook to github-release. Narrow backlog guidance
to Looper and prefer existing project release processes. Default installation
includes only looper-diagnose and looper-backlog; --with-workflow-skills adds
the generic helpers. Existing global skill copies are not removed implicitly.
Preserve the checkout's existing follow-up scheduling edits.

Validation: make test passes, including all Go tests, vet, build stamp checks,
55 runtime tests, package smoke, and skill helper checks. All four skill
manifests pass quick_validate.py. The bootstrap regression fails before the
fix and passes afterward; path tests include custom backlog names and valid
project context files. No live-agent skill activation evaluation was run.
No binary or global skills were installed, and no active run was changed.

## Latest-release installer, 2026-10-14

The user requests commit, push, build, and installation, plus a curl entrypoint
for future release installs. scripts/install-latest.sh resolves GitHub's latest
release redirect and downloads that tag's source archive over HTTPS. It builds
with the release's installer. The current v0.8.3 release has no binary assets.
The default installs only the binary; --with-skills opts into that release's
bundled skill policy. A pinned --version skips latest-release discovery.

Eight isolated tests verify argument handling, download failures, invalid
redirects and tags, missing installers, failed builds, and temporary cleanup.
The README distinguishes released code from main. Existing unrelated
follow-up scheduling edits remain outside this commit and installation.

## Unattended recovery implementation, 2026-10-15

Implement UNATTENDED-RECOVERY-PLAN.md in the existing controller and journal.
Keep the pending stable finding keys and operator ownership changes.

- Verification distinguishes failed commands, failed snapshots, and file changes.
  Retain a name/status comparison beside each check. Bound feedback to 20 paths.
- At a drained idle boundary, consult once for proven empty private bootstrap
  sources or repeated setup/check failures. Missing credentials alone do not
  trigger consultation. Reuse an optional proposal from task diagnosis.
- Save consultation identity before calling the agent. Save application and
  reopened task state through the existing export journal. Consume both original
  and corrected command identities. Restart resumes the retained retry.
- Only remove a private bootstrap source with a retained empty backlog snapshot.
  Preserve implementation acceptance criteria. Require retained work to reopen.
  Check private backlog edits separately because Git snapshots exclude that file.
- Persist previous and replacement effective commands in run state. Correct a
  setup override only when it references proven disposable context. Correct a
  verification override only when future task requirements preserve it. Later
  user command changes take precedence. Global profiles remain unchanged.
- Administrative closure requires the looper:orchestration tag, the removed
  private source in the task details, and a reason. It never adds integrations.
  Legacy recovery tasks without this evidence stay blocked.
- Show executable and controller builds in structured status. Show both builds
  in normal status when they differ and explain that restart changes the build.

The synthetic combined fixture retains T001 work, corrects its source and gates,
reports a generated .cache path, repairs its ignore rule, integrates T001, and
starts and integrates T002. It also runs after losing in-memory state directly
following repair application. All agent calls use local shell fixtures.

Validation: `make test` passes, including all 55 runtime fixtures, static
analysis, installer checks, build checks, packaging, and skill checks. Focused
race tests pass on the final controller changes. Diff checks pass. No installed
binary or unrelated live run changes.

Validation findings: an initial runtime pass times out on the first-commit
fixture. The next pass completes that fixture but fails the dispatch fixture's
two-second timing assumption. Replace that sleep with a bounded start barrier:
T002 remains active until T003 starts. This directly checks overlapping dispatch.
Both previously failing fixtures pass together. Recovery dispatch saves state
only when a recovery outcome changes. Retry failures and integrations now save
with their task results. A stale consultation returns to backlog refresh before
review or dispatch. The final full suite passes with all 55 runtime fixtures. Focused race tests
pass on the final changes, including retry outcomes and overlapping dispatch.

## Release preparation, 2026-10-15

The user authorizes committing all current changes, pushing, following the
release runbook, and local installation. Select 0.9.0 for unattended recovery
and finding ownership. Include the pending finding changes and working notes.
Commit release content first, then change VERSION in its own commit. The
combined source passes make test and focused race tests before preparation.
GitHub tags and release publication remain a separate runbook phase. Existing
controllers keep their executable; local installation does not restart them.

## Bravo diagnosis, 2026-10-15, 05:09 UTC

Use the looper-diagnose skill for read-only observations of /home/user/bravo.
Installed Looper is 0.9.0 at 8a5affd, modified false. Compare status at
05:09:12Z and 05:09:46Z: no controller ownership, no workers, unchanged accepted
revision and backlog, and no events after 1238. No restart or project edit.

The last controller is run-8f8986e91f7b7e90, Looper 0.8.3 at a09e08d.
Event 1238 records an error shutdown at 2026-10-14T23:15:01Z: no space left
on device while writing the task-file export. T006 has a matching context
mkdir failure. T012 exits 101; its Looper-retained log contains Codex recorder
errors with StorageFull and operating-system error 28. This establishes disk
exhaustion for both tasks. It does not identify which workload filled the disk.
Current capacity is 25 GB free, 88 percent used; inode usage is 9 percent.
The current project and Looper runtime total approximately 246 MB.

Seven implementations integrated. Nine tasks are done, including the two
administrative closures T038 and T040. Sixteen tasks are blocked: T006 and
T012 on disk exhaustion, four on provider resources, three on deployment or
performance resources, and seven on naming evidence. All 26 todo tasks depend
on blocked work. No task is ready. External blockers contain stale references
to the old bootstrap snapshot; accepted source_files contains only bravo.md,
and the workspace and corrected current-stage commands exist.

The export journal is pending. The project task file matches the saved prior
export hash and still shows T006 as doing; saved execution state shows it
blocked. Startup can replay this known export transition. T012 retains changed
archive code, documentation, ignore rules, and a new capture test. T006 retains
its workspace but has no product changes. Preserve both workspaces.

Recovery recommendation: let startup finish the pending export, explicitly
reopen T006 and T012 after checking available disk capacity, then resume retained
work. Version 0.9.0 does not automatically reopen disk-exhaustion blockers;
this is an external resource failure, not a proven orchestration contract defect.
Provider resources, deployment access, and the naming decision remain separate
inputs. No new Looper source defect is established by this incident.

Possible observation improvement: doctor should explicitly flag a pending
export and explain that the task file can lag saved execution state. Verify
with an export-journal fixture where saved T006 is blocked and its prior export
still says doing. Preserve the existing guarded journal replay behavior.

Evidence snapshots and structured task inspections are retained locally in
/tmp/looper-bravo-diagnosis-20261015/. Raw agent logs remain in the runtime
directory and are not copied into project documentation.

## Bravo backlog staging, 2026-10-15

The user requests questions first, then backlog edits only. No controller,
implementation task, provisioning, correspondence, or product test is started.
Owner decisions: develop/test here with R2 and a disposable private GitHub test
repository; verify configured Cloudflare/GitHub access before provisioning.
Defer actual S3/B2 tests, the real-user study, fresh-VM deployment, and full-size
benchmarks until after implementation. Final VMs use AgentLab on pve2. Naming
clearance is the last final-validation prerequisite. Preserve original release
requirements rather than claiming those external checks passed.

Update the accepted backlog and its task-file projection through Engine.export
under the repository lock. Replay the previous pending export first. A one-shot
Go overlay helper calls only state/export functions; it starts no engine session
or agent. Back up SQLite, the accepted state, the original task file, and the
proposal in runtime/backlog-maintenance-ad73c53df82b425c before mutation.

Split local and final acceptance. T052 gates implementation/local evidence.
T053/T054 cover final S3/B2 access and evidence. T055 covers fresh pve2 VMs.
T056 gates complete public-release acceptance. T051 runs full-size benchmarks
only on the final pinned VM. T031/T032 defer the entire real-user study. T033
retains naming requirements after other final validation. T034 now prepares
local release documentation, with complete release acceptance retained in T056.

Administratively consolidate eleven duplicate resource/naming reports into
T004, T028, and T033. Their entries retain original details plus explicit
administrative closure reasons. These closures establish no product completion
or external evidence. Preserve all nine previously completed tasks, all attempt
records, seven integrations, and T006/T012 implementation contracts. Clear their
resolved disk blockers to queue retained work for a future run.

Validation: project JSON schema passes. Dependencies are acyclic, and T052 has
no deferred final gates in its dependency closure. State and task-file content
match; the export hash matches; export_pending is false. T004, T006, T012, and
T028 are ready. The controller remains stopped. Only the requested backlog and
its execution-state projection change in Bravo.

## Bravo follow-up diagnosis, 2026-10-15, 06:38 UTC

Compare status at 06:38:16Z and 06:38:34Z. The controller is stopped, workers
are absent, and no attempts or integrations follow backlog maintenance event
1239. This matches the owner's backlog-only instruction. Installed Looper is
0.9.0 at 8a5affd. The backlog has 33 todo, three final-stage blockers, and 20
done entries. Eleven done entries are administrative consolidations; actual
integrations remain seven. T004, T006, T012, and T028 are ready. T006/T012
retained workspaces still exist. The project task file matches saved state and
its export hash. No export is pending. No new Looper fault is established.

Disk capacity has fallen again: 192 GB used of 195 GB, with 2.4 GB free
(99 percent used). Current largest home-directory users include walgit at
54 GB, oss-ai-stack-map at 20 GB, and margin at 17 GB. walgit/target accounts
for 53 GB of the walgit total. Bravo's Looper runtime is approximately
243 MB. These observations identify present storage use; they do not prove
which workload caused the previous disk-full shutdown or recent growth.
Reclaim appropriate build output before starting further builds, after checking
its owning workload. No files are deleted, no resources are provisioned, and
no controller is started during this diagnosis. Evidence is retained in
/tmp/bravo-diagnosis-repeat/.

## Bravo check, 2026-10-15, 08:22 UTC

Disk now has 42 GB free (79 percent used). Session run-105e6eb1bd25faae runs
Looper 0.9.0 at 8a5affd with a matching live view. Between 08:22:27Z and
08:22:37Z the event cursor advances from 1744 to 1747, and T015 emits new
activity. Seven prior integrations increase to eleven: T012, T014, T006, and
T013 integrate at events 1343, 1409, 1551, and 1669. T015 is running; T018
and T028 are dependency-ready. No export is pending.

T004 is the new development blocker. Event 1452 and its saved summary report
verified GitHub identity and R2 listing access, but the configured GitHub token
lacks delete_repo for disposable-repository cleanup. No resources were created.
The three other blockers remain the explicitly deferred final gates. This
check changes no Bravo files, permissions, resources, or controller state.

## Bravo diagnosis, 2026-10-15, 13:18 UTC

Session run-105e6eb1bd25faae still owns the repository with a matching view,
Looper 0.9.0 at 8a5affd. Compare 13:18:38Z and 13:19:23Z: event cursor
2695 and 20 integrations stay unchanged; no workers or checks run. Event 2695
records waiting at 11:13:30Z. Disk has 54 GB free, 73 percent used. Nine
implementations integrate after the previous check: T015, T016, T018, T017,
T019, T020, T021, T028, and T024. The backlog has 33 done, 19 todo, and
four blocked tasks. Thirteen done entries are administrative; integrations
remain the product progress measure. No export is pending.

External blocker: T004 still requires disposable GitHub cleanup permission.
A read-only GitHub API request confirms the current OAuth scopes are gist,
read:org, repo, and workflow; delete_repo is absent. Every pending task has
T004 in its unresolved dependency ancestry. The remaining operator blockers
are the explicitly deferred T032, T033, and T053 final gates.

New Looper defect: confirmed review findings on completed coding tasks have
no runnable remediation. Review result review-058c32b98169f46f/result.json
reports three independent agent-owned findings with stable keys and parent IDs:
remote-archive-readback-verification and large-git-pack-capture refer to T012;
b2-durable-archive-publication refers to T006. Events 2685 through 2687 attach
these keys and evidence to those tasks, leave both done, and create no tasks.
The final review then waits despite reporting three implementation gaps.

The retained review reports a missing remote pack still producing a current
and verified result because readback uses the local cache; a 64 MiB child-output
limit preventing a roughly 68 MB pack from being published; and B2 capability
handling that prevents durable cloud publication. These are the review's
reproductions, not independently rerun experiments during this diagnosis.
Deferred actual S3/B2 provider tests do not establish that B2 implementation
already satisfies the product contract.

Cause confirmed in internal/looper/findings.go: existing_task_id selects a
completed task, the existing-task branch adds the new key and event, then
returns without scheduling work. This behavior was added to preserve completed
status and avoid repeated prerequisite tasks. It also suppresses distinct,
evidence-backed coding defects that refer to a completed implementation.

Expected: preserve completed implementation history while giving a new verified
agent defect a separately tracked, runnable repair outcome. Keep operator
prerequisite deduplication and active contracts unchanged. Smallest useful fix:
distinguish the completed source task from the active finding task, deduplicate
by stable defect identity, and route repeated reports to that repair task.
Already attached unresolved findings in retained journals need a recovery path.
Verify with a completed T012, two distinct defect keys referencing it, and a
second report of either key: two runnable repair tasks, stable deduplication,
and unchanged completed T012 contract/status. Include an operator duplicate
case and live-contract preservation coverage. No fix or project mutation is
performed during this diagnosis. Evidence lives in /tmp/bravo-diagnosis-current/.

## Bravo GitHub permission and retry, 2026-10-15

The user completes GitHub CLI device authentication for delete_repo. A read-only
API response confirms scopes delete_repo, gist, read:org, repo, and workflow.
The user then authorizes reopening T004 for provisioning. The live controller
is still run-105e6eb1bd25faae. Remove T004's operator-only tag and obsolete
permission blocker from the idle backlog, retaining blocked status for an
explicit guarded retry. The controller imports the edit at event 2696 and
starts a synchronous review at event 2697.

Submit request requeue-cf69082b341f931b with the current session and task
revision through the dashboard request transport. The request is pending during
review. Verify its acknowledgement before claiming application or resubmitting.
The user's authorization now includes the T004 retry and its existing disposable
R2/GitHub provisioning scope. Other project defects and deferred gates remain
separate work. The controller is not restarted.

The review re-adds T004's operator tag at event 2711 despite the verified
permission and explicit user delegation. Request requeue-cf69082b341f931b
receives a conflict acknowledgement because that task revision changes. After
review completes, apply owner removal and todo status together in a guarded
atomic task-file edit. The controller imports the combined edit, retains T004's
agent ownership, and starts planning its retry at approximately 13:33 UTC.
No controller restart or direct database mutation is used. The normal requeue
transport cannot change ownership, and a separate ownership-only edit triggers
an unnecessary final review before retry. A combined delegation/requeue request
would avoid this delay and review-driven reversal.

Retry dispatch confirmed at 13:34 UTC: T004 is doing, with a running worker
using retained attempt task-1249c40e5cfd6e43 and fresh work session
24ef263ea0dac0ad. Worker activity appears through event 2804. This establishes
that the task is reopened and execution resumes, not that provisioning or
integration has completed. GitHub delete_repo remains verified.

## Bravo remaining work, 2026-10-15, 13:48 UTC

After the authorized T004 retry, event 2859 reports a private GitHub test
repository and disposable R2 bucket created, with listing/readback/privacy and
cleanup checks passing. T004 remains blocked: Cloudflare scoped-token creation
returns HTTP 403, code 9109, and R2 S3-compatible runtime credentials are absent.
The GitHub delete_repo issue is resolved; R2 listing access alone does not
establish authority to mint credentials or run signed adapter tests. Do not
change token permissions or claim live provider acceptance during this check.

The latest completed review, ending at event 2883, reproduces the 64 MiB
capture limit and adds a restore-restart defect: accepted restore jobs remain
queued after reconstructing daemon state because restore execution queues are
initialized empty and only fresh plan_apply submits execution. B2 protection
also remains unsupported by the conditional-create path. Events 2873–2875
again attach distinct findings to completed T012/T014/T006 without runnable
repair tasks. Product remediation and the Looper finding-routing fix remain
separate required work. At 13:48 the controller owns the project and reviews
another refreshed baseline; integrations remain 20. No project edits occur.

## Bravo R2 credential handoff, 2026-10-15

The owner supplies bucket-scoped R2 S3 credentials for bravo-dev-tests.
Store only the access key, secret key, and nonsecret storage configuration in
/home/user/.config/bravo/r2-test.env with directory mode 0700 and file
mode 0600. Do not copy credential values into notes, task files, or output.
The separate Cloudflare API token is not stored.

A bounded signed S3 probe verifies listing, object write, readback, and delete
under bravo-development/.looper-access-check/. The exact owned temporary
object is removed. Its nonsecret receipt is r2-access-check.json beside the
private environment file. This verifies access, not the full provider contract.

Update T004 through a checked atomic backlog edit while the live controller
is idle. Remove operator ownership and queue todo in the same edit. The new
contract explicitly sources the private runtime file, permits only owned-prefix
object cleanup, and preserves the owner-provided bucket. Token creation and
its old HTTP 403 are no longer prerequisites. Keep GitHub disposable-fixture
cleanup and prior resource evidence separate. No secrets enter the backlog.
Controller import and retry dispatch remain to be confirmed.

Follow-up status confirms the live controller imports the credential handoff.
T004 is todo without operator ownership, and the private file mode is 0600.
No worker dispatch or full provisioning completion is claimed at this point.

## Bravo review repair, 2026-10-15, 19:58 UTC

The owner requests fixes after diagnosis of session run-58f364dd4667b5a2.
Events 5178 and 5179 report unresolved B2 publication and guided setup defects
against completed T006 and T020. Event 5190 waits with no runnable work.
The running binary and source both use revision 8a5affd.

Fix finding handling by reopening completed coding tasks and appending repair
criteria and evidence to idle coding tasks. Keep completed attempt history,
operator ownership, blockers, and active or retained contracts protected.
This uses the existing task identity rather than the separate repair tasks
suggested by the earlier diagnosis. Multiple findings retain all repair criteria;
exact repeated reports do not duplicate them. Clear stale completion and plans.

Regression tests reproduce the original failure by ID, key, and title. Additional
cases cover multiple defects and retained attempts. Targeted tests pass.
The full check suite is in progress. No binary is installed or controller restarted.

Recover the live Bravo run through its supported idle backlog refresh.
A guarded atomic edit reopens only T006 and T020 with the current review evidence
and concrete acceptance criteria. Validate the schema and dependency graph first.
Preserve the five external operator blockers and deferred live provider tests.
Back up the original and proposed task files in /tmp/bravo-review-repair-*.

Recovery confirmation: event 5191 imports the edit and event 5192 starts planning
in the original session. At 20:01:17 UTC, T006 has a running worker and T020
remains queued. The five operator blockers remain unchanged. These observations
confirm resumed execution, not completed product repairs.

Validation complete: make test passes, including Go tests, go vet, eight installer
tests, build stamp checks, 55 runtime tests, package smoke tests, and skill checks.
git diff --check passes. Changes remain uncommitted. The built fix is not
installed, so the live controller still uses its original binary.

The owner then requests installation. Run ./install.sh --skip-skills to install
only the fixed binary at /home/user/.local/bin/looper. No controller restart
is requested or performed. Existing controllers retain their loaded binaries.

## Foxtrot review recovery and clipboard, 2026-10-18

Observed Foxtrot session run-19ebffa67b339858 on Looper 0.9.0, revision
8a5affd849b7 with local changes. Events 768-772 show a cancelled review,
restart, and zero workers despite three ready tasks. Five integrations
were saved, but reviewed_at was zero and review_pending was absent.
The milestone limit then prevented dispatch without scheduling a review.

The run loop now derives overdue reviews from integration counters and
persists review_pending before launching review. The regression fixture
loads the old inconsistent state, cancels two reviews, and confirms that
successful review permits worker dispatch. It uses only stub agents.
Idle snapshots expose the pending review as a dispatch reason.

Planning, bootstrap, import, and finding guidance now separates development
rounds and local proposal preparation from external publication. Findings
can provide defer_until. Looper retains these as blocked tasks with a
looper:deferred tag and a concrete resume condition. Generic retries cannot
dispatch them. They remain required work. Task views show deferred status;
doctor reports an informational finding instead of an urgent blocker.
Existing operator restrictions remain separate and unchanged.

The c shortcut copies full run state, the selected task and blockers, or
an open log, diff, or activity view. It copies data rather than a clipped
viewport, strips terminal controls, and does not intercept search input.
OSC 52 output goes through Bubble Tea's terminal release and restore path.
The notice reports a sent request, because terminals do not acknowledge
clipboard changes. Real terminal clipboard integration remains untested.

Preserved pre-existing edits to findings.go, findings_test.go, and this file.
No installation or live controller restart is part of this source change.

Validation: make test passes, including Go tests, static analysis, installer
and build checks, the runtime suite, package smoke tests, and skill checks.
Focused race checks pass for review cancellation and restart, deferral,
clipboard output, and narrow screens. Import and requeue regression tests
pass after the final deferral changes. The final binary builds, and
`git diff --check` passes. The binary remains in build/looper; it is not
installed. Existing controllers retain their loaded binaries.

The owner clarifies that copying should prepare a paste into a coding agent.
The c shortcut now creates a self-contained diagnosis request with the project
root, session, snapshot time, event cursor, selected task and blockers, and
commands to verify live state. It retains full blocker text and adds relevant
attempt paths and up to eight recent events. Large logs and diffs have labeled
excerpts. Old snapshots explicitly report an unavailable project root.
Focused clipboard, handoff, snapshot, and narrow-screen tests pass. The binary
builds and the diff check passes. This update is not installed.

The owner requests installation. Installed with ./install.sh --skip-skills.
The installed /home/user/.local/bin/looper matches build/looper byte for byte.
Version reports 0.9.0 at 8a5affd849b7 with local changes. Existing controllers
are not restarted. New TUI sessions use the agent-handoff copy shortcut.

## Foxtrot controller replacement and retained publication, 2026-10-18

Observed Foxtrot session run-27e0c879608a4e5c end at event 3497 because
Git HEAD moved. T023 had passed its executable check. Its publication
remained retained. The new commit contained the accepted project files
plus the backlog files. A backed-up state repair allowed session
run-5110029aa6d38455 to publish T023 and continue.

The attached overview still showed 22/36 tasks while Tasks showed current
work. Source confirms that overview polling captured the original session,
while task inspection read the current database. An attached viewer now
follows a replacement controller. It rejects actions and task reads until
the replacement session is displayed. Session changes discard pending task
details and confirmation dialogs. Disconnected work shows its last phase
and unknown process status instead of claiming a running process.

Startup recovery now accepts a descendant commit on the same branch only
when committed and working project files equal the accepted tree or the
verified publication candidate. Backlog hashes, staged project changes,
branch identity, ancestry, and normal publication checks remain enforced.
Recovery records the old and new HEAD values. It does not rewrite Git history.
Doctor reports a moved branch and the last recorded shutdown. Status and
inspection label attempts retained when no controller owns the repository.

Isolated regression fixtures cover accepted and candidate commits, rejected
file/index/branch/backlog changes, replacement sessions, disconnected actions,
late task details, stale process labels, and recovery diagnostics. Existing
uncommitted work remains preserved. No live controller is restarted and no
binary is installed as part of this change.

Validation: make test passes, including Go tests, static analysis, installer
and build stamp checks, all 55 runtime tests, package smoke tests, and skill
checks. Focused race tests pass for attachment, startup recovery, diagnostics,
observation, and dashboard behavior. Final UI checks cover stale labels and
confirmation invalidation. The final binary builds and git diff --check passes.
The build remains local; existing controllers and installed binaries are unchanged.

## Foxtrot clipboard through tmux and iPhone, 2026-10-18

The owner reports that dashboard c does not reach the iPhone clipboard while
using Termius through tmux on this VM. Read-only checks find tmux 3.4 with
set-clipboard external, allow-passthrough off, and an attached xterm-256color
client advertising the clipboard capability. Looper emits plain OSC 52.
Tmux documents that external rejects requests from applications inside panes.

Set set-clipboard on in the running tmux server and persist that option in
/home/user/.tmux.conf. Keep passthrough disabled; plain OSC 52 uses tmux's
clipboard support. The option and Ms capability are verified after the edit.
No Looper restart or binary change is required. Actual iPhone paste remains
unverified and requires the owner to press c and paste on the phone.
If terminal clipboard support still fails, tmux show-buffer displays the
latest accepted payload for manual selection; do not claim this proves
Termius copied it into the iOS clipboard.

## Worktree consolidation, 2026-10-23

The owner requests consolidation of retained worktrees into the main branches.
The existing source edits are committed on main. Context notes record the backup
location and validation. The retained release worktree registration is pruned.

Validation: make test passes. This includes Go tests, go vet, installer and build
checks, all 55 runtime tests, package smoke checks, and skill regression checks.
Four runtime tests initially fail under concurrent builds. All four pass in an
isolated rerun, and the complete make test rerun passes. No binary is installed.
The Bravo controller is stopped for repository consolidation.

## Delta bootstrap schema failure, 2026-10-27

Observed session run-6ff531538c0cfed1 in /home/user/delta.
Events 1–3 show bootstrap failing with json: unknown field "round".
The installed binary reports 0.9.0 at 8a5affd849b7 with local changes.
The retained bootstrap result contains task-level round fields and priorities
6 and 7. No backlog or saved run exists. The schema permits priorities 1–5
and does not permit round fields.

Bootstrap now supplies the full backlog schema and instructs agents to keep
development rounds in details or tags. Decode, backlog validation, and source
validation failures share one bounded correction attempt. A second rejection
reports the retained result path. Context and project mutation checks remain
in place. Strict decoding continues to reject unknown fields.

Stub-agent regression tests cover task and backlog unknown fields, invalid
priorities, invalid status, successful correction, and repeated rejection.
All bootstrap tests pass. The full make test suite passes, including all 55
runtime tests, static checks, installer checks, package checks, and skill checks.
git diff --check passes.
No Delta files are changed, no controller is started, and no binary is installed.

The owner requests installation and Delta recovery. Installed with
./install.sh --skip-skills. The installed binary matches build/looper byte
for byte and reports 0.9.0 at 9928fced909b with local changes.

Recovered Delta's to-do.json from the retained bootstrap result. Moved
each round value into a development-round tag and capped priorities at 5.
All 24 tasks, dependencies, acceptance criteria, and six blocked statuses
remain preserved. JSON Schema validation, unique IDs, dependency existence,
cycle checks, source existence, and comparison of preserved fields pass.
Original and corrected copies are in /tmp/delta-backlog-repair-yy_17khk.
Doctor reports no findings and no controller. No run is started; the owner
can rerun looper tui from /home/user/delta.

## Golf Codex account lapse, 2026-10-30

The user reports `looper tui` in golf failing with `execution: exit status 1`.
Session `run-b4c61acbd2a1e1ef` (Looper 0.9.0, 9928fce with local changes)
ran normally from 12:54Z: bootstrap, three plans, and two integrated tasks.
At 13:13:27Z every Codex invocation started failing within 2.5 s with
`The 'gpt-6-astra' model is not supported when using Codex with a ChatGPT
account.` The owner confirms the cause: the Codex subscription lapsed at that
moment. `~/.codex/config.toml` pins `model = "gpt-6-astra"`; `auth.json` is
in chatgpt mode, so the CLI rejects that model on every call. Not a project
or Looper orchestration defect.

Observed handling: workers T007 and T015 blocked with work retained
(correct). The final review then retried the identical failing invocation
three times in eight seconds and the controller exited with error 1. Every
operator-visible message said only `execution: exit status 1; see <path>`;
the account error sat in the agent stream. Same diagnostic gap as the
charlie `billing_error` incident on 2026-10-13.

Fixes implemented (uncommitted; preserved the pending Delta bootstrap
edits in the same tree):

- Agent failures now surface the agent's own error text. `streamErrorMessage`
  scans the event-stream tail for Codex `error`/`turn.failed` and Claude
  `is_error` result events and includes a bounded message in the
  `AgentError`: `configuration: exit status 1; agent reported: <text>; see
  <log>`. The text reaches worker blockers, review-error events, the
  shutdown record, and the TUI exit output without opening the log.
- Account and entitlement failures classify as `configuration` instead of
  `execution`: unsupported model for the account, credit balance, billing,
  quota, usage limit. Rate-limit wording stays transient and is checked
  first.
- The review retry loop stops immediately on `configuration` and
  `invalid_request` failures instead of a three-attempt burst. Other
  classes keep the existing three attempts. Work is retained either way.

User-side recovery for golf: restore Codex access (renew the subscription or
point `~/.codex/config.toml` at a model the ChatGPT account supports), rerun
`looper tui`, then requeue the two blocked tasks per the blocker procedure;
their work is retained.

Validation: the new runtime fixture (`review_account`) reproduces the
incident on the pre-change build from a clean HEAD worktree (three rapid
`execution: exit status 1` review errors, no cause) and passes after the
change (one attempt, cause in the review-error and shutdown records, task
work retained). `make test` passes with 56 runtime tests, and focused race
tests pass for the review paths.

Installed 2026-10-30 with `./install.sh --skip-skills` at the owner's
request. The installed `/home/user/.local/bin/looper` matches
`build/looper` byte for byte and reports 0.9.0, revision 9928fced909b,
modified true. Existing controllers keep their loaded binaries; changes
remain uncommitted and unpublished.


## Alpha retained-state recovery, 2026-11-02

The owner authorized repair after `looper tui` rejected the saved identity.
The saved task path was `init`; default TUI startup selected `to-do.json` and
bootstrapped before detecting the mismatch. An earlier controller had passed
T007 verification but stopped before publication because the backlog changed.

Recovered through native engine methods in an isolated copy, without agents.
Preserved the edited original backlog, all 28 tasks, and changed documents.
Completed the verified T007 publication, imported the edits as a new baseline,
and migrated the saved identity to the default `to-do.json` task path.
Applied the tested state and exact tree under the repository lock. All original
files and runtime records are backed up under
`/home/user/.looper-recovery/alpha-20261102T205212Z`.
Debug and Release builds and CTest pass. Doctor reports only deferred tasks.
No binary was installed and no agent run was started.

Confirmed diagnostic defect: on an unborn branch, doctor calls `rev-parse HEAD`
and compares its failed stdout (`HEAD`) against an empty saved head. Engine
Head uses `rev-parse --verify HEAD` and returns an empty value instead. The
reported branch movement was false. A future fix should share the checked
lookup and add an unborn-branch regression fixture. Startup should also check
saved task identity before bootstrap and report both mismatched task paths.
Full evidence and recovery checks are in `/notes/looper-diagnose-2026-11-02.md`.


## Alpha full-run session analysis, 2026-11-03

Analyzed all 46 Claude transcripts of the alpha run plus the runtime
artifacts. Full report with evidence: `/notes/alpha-session-analysis-2026-11-03.md`.
Run topline: $162.71 recorded, 4,184 turns, 15/18 task checks passed first
try, working game delivered. Agent-side behavior was strong (no test
weakening, clean schema compliance, deep verification). The costly defects
are controller-side:

- T014 burned $23.90 over 6 attempts on a verify gate that cannot pass by
  construction: plan-3ec868cb authored a `git status --porcelain` cleanliness
  gate (induced by the plan prompt's "leave tracked files unchanged" line),
  while `prepare()` delivers the integrated candidate to the check worktree
  uncommitted. Repair feedback was byte-identical across all five retries,
  and the `diagnose()` repeat-escalation never fired because the feedback
  hash includes volatile `worktrees/check-*/` paths. Fix candidates: commit
  the candidate in the check worktree, lint verify commands against the
  delivery model, normalize the feedback hash, cap identical-signature
  repairs, and put attempt counts plus prior result summaries into repair
  prompts.
- Scheduling findings were never acted on: three reviews reported T023
  unblocked and T024 mis-owned, and the loop idled two hours until a human
  edited the backlog. A finding whose `unblock_when` is met should flip the
  task or halt-and-surface.
- Cost is dominated by cache reads (81-91%): the auto-compact threshold
  (~500K on the 1M window) is too high. Compacting at ~150K would cut ~30%
  per large session. `Read` injects 5.4x more context than `Bash`; full-file
  reads of `main.cpp`/`SPEC.md`/`backlog.json` repeat in every session. The
  `analyze_image` vision path on this gateway failed 4/4 and forced both
  auto-compactions; PIL pixel classification is the working standard.
- Minor: `shortText(b.Goal, 512)` truncates every task prompt mid-sentence;
  the 20:25 fail-fast discarded the verified T007 result.

## Alpha improvement plan validation, 2026-11-03

Validated the plan against the current source, existing tests, and retained T014
feedback. The five repair inputs have distinct hashes from check paths and timings;
their command/error headers match. The repeat-detection defect is confirmed.
The plan misses a failureEvidence caller in recovery.go, repair prompt data flow,
and a defined traversal for review deltas. A header-only signature can hold distinct
test failures. Idle messages improve visibility but do not resolve scheduling.
Smart mode needs explicit model precedence; its role in the incident is unproven.
Six focused existing tests pass. No source implementation or live run is changed.
Full findings: /notes/looper-improvement-plan-validation-2026-11-03.md.

A revised improvement plan from the same analysis is in
`/notes/looper-improvement-plan-2026-11-03.md`. It now prioritizes five local
changes with no new saved fields or configuration options. Repeat detection keeps
diagnostic output and normalizes only generated check IDs and CTest durations.
A local experiment maps all five retained T014 inputs to the same comparison text;
changed command, error, and diagnostic variants stay distinct. Repair context uses
the existing feedback and result files. Startup checks identity before bootstrap.
Long goals refer to the complete accepted goal instead of a clipped value.
Review traversal and model-default changes are deferred. Waiting output is optional.
This revision changes documentation only; implementation and live validation remain.

## Alpha improvement plan implementation, 2026-11-03

Implemented the five changes from `/notes/looper-improvement-plan-2026-11-03.md`
in the working tree at `9928fce` plus its existing local changes. No saved
fields, configuration options, agent roles, or scheduling rules were added; the
ladder, `MaxRepairs`, and the publication model are unchanged. All edits are
uncommitted alongside the earlier golf and Delta work; no binary is installed
and no live run is touched.

- **Check worktree contract:** the planner prompt states that setup and
  verification must preserve the project files they receive, that checks
  receive uncommitted candidate changes in a detached worktree, that an empty
  Git status or HEAD-derived candidate history must not be required, that
  Looper compares project trees to detect changes, and that workers implement
  ignore rules. The worker prompt carries the same explanation in one
  condensed sentence. Legitimate Git-metadata product checks stay valid.
- **Repeat detection:** `failureEvidence` keeps stripping `Artifacts:` lines
  and now normalizes only the observed incident noise: the generated
  16-hexadecimal `check-` identifier directly under `worktrees/` (replaced by
  `check-GENERATED`, with a non-hex boundary so project paths like
  `worktrees/check-1.patch` stay distinct) and the trailing duration of lines
  starting `N/M Test #K:` or `Total Test time (`. Seconds inside test names,
  counts, results, commands, errors, and other diagnostic text keep distinct
  signatures. `repair()` hashes the normalized evidence; `run.go` passes the
  raw candidate feedback so agents keep artifact paths and unmodified output.
  All five retained T014 feedback files map to one value under the final
  regexes; every meaningful variation tested stays distinct.
- **Startup identity:** `initializeState` loads saved state first and rejects
  a version, root, or task-file mismatch before bootstrap or schema writes,
  naming the saved and selected task paths. Saved state also suppresses
  bootstrap when the task file is missing on disk; that case now reports the
  missing saved task file instead of rebuilding the backlog or failing on a
  bare read error. Fresh bootstrap, legacy import, and matching-state recovery
  are unchanged.
- **Repair context:** after computing the signature and incrementing
  `a.Repairs`, `repair()` prepends a header with the repair count, the latest
  worker report bounded to one line (omitted when no summary exists), the
  attempt directory, and two guidance lines. The header and diagnosis text
  never enter the signature. The worker repair paragraph asks the worker to
  read the feedback and the earlier attempt records it names for the failure,
  without rereading every log or rerunning every command.
- **Long goals:** a goal over the 512-byte inline budget is replaced by an
  instruction to read and extract the `goal` field of the accepted backlog
  snapshot; short goals stay inline. `shortText` is unchanged.

Adversarial multi-agent review confirmed eight findings; all were fixed before
final validation: the CTest normalization replaced every seconds value on a
matching line (now only the trailing duration), the identifier pattern
accepted short decimal project paths (now exactly 16 hex with a boundary), the
normalized marker could collide with a literal path (now `check-GENERATED`),
`Total Test time` admitted non-CTest continuations (now requires the
parenthesis), the raw-feedback call site had no pinning test (a reviewer
proved it by reverting the call and passing the whole suite; now pinned by a
Go test and by the runtime fixture's retained `Artifacts:` assertion), the
missing-task-file case surfaced a bare read error, the version/root branch of
the identity check had no test, and this NOTES entry was missing. Reviewer
claims about indented CTest output and the recovery consultation gate were
refuted: the plan accepts other unstable output reaching the repair limit,
and the raw `verification failed` label already satisfied that consultation
gate before this change.

Validation: `go test ./...`, `go vet ./...`, `git diff --check`, and
`make test` pass, including all 56 runtime fixtures. The repeated-verification
fixture now runs a verify command that prints its changing check worktree path
and CTest timings; it asserts two repairs, one controller `diagnosis` event
beside the stub's `diagnose` record, a hold after the third matching failure,
and retained raw `Artifacts:` lines. One earlier `make test` run failed only
`TestCancelledCheckRetainsResourcesUntilRecovery` while review agents built
concurrently inside the repository; it passes in isolation and in the final
clean run, matching the documented concurrent-build flake class.

Remaining limits: prompt wording reduces recurrence but cannot repair saved
plans, task commands, or explicit verification overrides. Unrecognized
unstable output still reaches the existing repair limit by design. The
optional waiting summary was not implemented; deferred work in the plan is
unchanged. No live agent test, installation, or publication was performed.

## Improvement plan diff review, 2026-11-03

Recommend holding the commit until failureEvidence normalization is narrowed.
An exact-source Go reproduction confirms that different commands, project patch
filenames, and unrelated notworktrees directory paths can receive the same
comparison value. Normalize observed output only and require directory boundaries.
The startup identity error also suggests moving the task file, which leaves the
saved identity unchanged and cannot resolve the mismatch. Source edits remain
untouched. go test ./..., go vet ./..., and git diff --check pass during review.
Full findings: /notes/looper-improvement-review-2026-11-03.md.

## Improvement review fixes, 2026-11-03

Fixed both review findings at the owner's request. failureEvidence normalizes
generated check directories and CTest durations only inside observed output.
Directory boundaries preserve project patch filenames, unrelated notworktrees
directories, and suffixed check directory names. Command and error text stays
unchanged. Generated check directories at the end of output still normalize,
including Windows paths. The identity error recommends the saved task file and
no longer suggests moving it without changing saved identity.

New regression tests fail before the fixes and pass afterward. Focused repair,
recovery identity, feedback, and startup tests pass. The exact updated Go
normalizer maps all five retained T014 inputs to one comparison value.
Final validation: make test and git diff --check pass. This includes all Go
tests, static checks, installer and build checks, all 56 runtime fixtures,
package smoke tests, and skill helper checks.
Changes remain uncommitted. No binary is installed and no live run is changed.

## Alpha dashboard and scheduling correction, 2026-11-03

Research and evidence: [/notes/alpha-looper-diagnosis-2026-11-03.md](/notes/alpha-looper-diagnosis-2026-11-03.md).

The user requests a fix after the dashboard lists completed tasks T001 and
T010 as repeated failures. The existing workspace change excludes done tasks
from attention based on retained repeat counters. Its existing regression
test fails against the original selector through a Go overlay, then passes
against the corrected selector. Active failures remain visible. No duplicate
implementation was added.

Alpha session run-4a22b14f976cf978 ends cleanly at event 4043. With no
controller or retained work, the user-authorized backlog maintenance changes
only T028: add T030/T031/T032 to dependencies, clear obsolete blockers, remove
operator/deferred tags, and set todo. Keep T027 and all acceptance criteria.
JSON schema validation and Looper Backlog.Validate pass. Looper Backlog.Ready
returns exactly T028. This uses the editable backlog boundary supported by
initializeState; SQLite remains untouched until a later run imports it.
All other tasks, including physical and publication gates, are unchanged.
The original backlog is retained at /tmp/alpha-diagnose/to-do-before-fix.json.

Validation for the authorized fix: go test ./... passes (Looper package
67.3 seconds), go vet ./... passes, and git diff --check passes. The original
selector fails TestWorkspaceAttentionAfterRepair/done; the corrected selector
passes. Installed the verified build with ./install.sh --skip-skills. cmp
confirms build/looper matches /home/user/.local/bin/looper. The old binary is
retained at /tmp/alpha-diagnose/looper-before-fix. No controller was
started. The next user-started run imports the corrected backlog and uses
the updated dashboard. Existing source edits remain uncommitted.

## Alpha import scheduling and event fixes, 2026-11-03

Source: /notes/alpha-looper-diagnosis-2026-11-03-latest.md. The owner
requests only the Looper fixes. Active ALPHA work remains untouched.

Two isolated reproductions fail before the fixes: ten import polls emit ten
identical wait events, and a successful check integrates the first task but
exits at the dispatch limit with queued requirements still waiting. The latter
reproduces the boundary skipped between ALPHA T025 and T026.

Move the retained-work wait event into the ImportWaiting transition. Suppress
per-import drain polling messages; the controller drain outcome already explains
why receipts stay queued. No receipt schema change is needed.

After a check drains all work, run the import pass again in the idle branch,
after baseline/input validation and before recovery, review, planning, or
new dispatch. Preserve stop precedence, cancellation, invalid-input handling,
and active contracts. An import failure becomes a failed receipt; it does not
starve the next queued import or create a retry loop.

Tests use stub agents and an explicitly released executable check. They cover
two queued imports, successful and conflicting proposals, explicit drain,
retained-work wait event counts, and drain event counts. The original selector
fails apply/failed scheduling cases; the drain case already passes and remains
protected. Existing retained-work and refreshed-baseline import tests pass.

Changes are limited to imports.go, the import boundary in run.go, the new
import_boundary_test.go, and this note. All earlier edits remain preserved.
No live agent smoke test, installation, publication, or controller restart.

Final validation: make test passes, including all Go tests, go vet, installer
and build checks, runtime fixtures, package smoke, and skill helper checks.
The new focused regressions also pass with the Go race detector enabled.
git diff --check passes. Validation log: /tmp/looper-import-fixes-make-test.log.
The rebuilt binary is only a build artifact; the installed binary and live
ALPHA controller remain unchanged. No commit or push was requested here.

## Commit and install, 2026-11-03

Committed all accumulated batches since 8a5affd as cdafca9 "Harden
agent failures, bootstrap, and scheduling": the Delta bootstrap schema
fixes, the Golf agent-failure surfacing, the Alpha improvement plan
with its review fixes, the import scheduling and event fixes, and the
attention-list correction. One commit because the batches share files
(run.go, engine.go, integration.go). Pushed to origin/main. A context
note with the incident history is attached under refs/notes/context and
pushed.

go build, go vet, and git diff --check pass before the commit. The
recorded make test result covers the identical tree. Built and installed
with ./install.sh --skip-skills; cmp confirms the installed binary
matches build/looper and reports 0.9.0 at cdafca95bbf8.

## Dev version stamping, 2026-11-03

The owner requires every build landed after fixes or features to carry a
bumped version. A binary built at 22e1941 still reported 0.9.0 because
VERSION changes only at release time. Chosen format (owner confirmed):
builds after the last VERSION bump stamp <next patch>-dev.<N>, where N
is the commit count since the bump; the revision hash stays in the
existing parenthetical. No release bump now; releases stay deliberate.

scripts/build-ldflags.sh derives the stamp when it is called without an
explicit version: it finds the last commit that touched VERSION, counts
the commits after it, and bumps the patch with base-10 arithmetic
(0.9.9 goes to 0.9.10). The Makefile passes no version by default and
still honors a VERSION override from the command line or environment.
Formula builds, explicit arguments, archive builds, and builds at the
bump commit keep the plain version.

build-test.py gains fixtures for the derived stamp (0.8.2 to 0.8.3-dev.1),
numeric patch arithmetic without carry, and the explicit-argument escape
india. docs/release.md documents the stamp; the github-release skill
notes that interim builds may report it.

Validation: build-test.py passes, the derived stamp on this repository
is 0.9.1-dev.4 at 22e1941, make -n confirms the override wiring, and
make test passes end to end, including package smoke and skill
regression.

## End-to-end bug review, 2026-11-03

Full report with all evidence and verifier verdicts:
/notes/looper-e2e-bug-review-2026-11-03.md

An orchestrated review covered the whole repository at the state
committed as cdafca9. Thirteen finders covered ten Go file groups, a
concurrency sweep, the then-uncommitted diff, and the scripts, shell,
Makefile, and Node adapter. Two independent adversarial verifiers
checked every finding; a finding counts as confirmed only when both
upheld it. A completeness critic then added four gap rounds (cost math,
settings queues, prompt transport, uninstall and release scripts).
110 agents total, all read-only; the working tree stayed untouched
during the run (cdafca9, 22e1941, and 2a37e4c were committed by the
owner mid-run; none invalidate the findings). go build and go vet pass.

Result: 52 confirmed (8 high, 16 medium, 28 low), 6 disputed, 3
refuted. The confirmed high findings:

- `looper tui` as the controller installs no signal handlers. SIGTERM
  closes the UI but leaves workers running with the terminal blocked in
  `<-done`; a second signal hard-kills the process with no shutdown
  event (internal/looper/cli.go:98).
- runIdentityCommand reads only Linux /proc, so on darwin liveness
  detection, statistics, and timing drop every live worker
  (internal/looper/controller.go:107, internal/looper/statistics.go:105).
- Request queues wedge permanently once the request directory holds more
  than 100 entries: claiming refuses, the error is only logged, and the
  idle loop spins without sleep with unbounded journal growth
  (internal/looper/run.go:513, internal/looper/settings.go:379).
- classifyFailure scans the tail of the agent's own event log, so
  ordinary project text that matches account or configuration patterns
  aborts the run (internal/looper/agent.go:206).
- The `looper tui` non-interactive fallback re-parses with nil args and
  silently drops --plan and every other flag (internal/looper/dashboard.go:28).
- uninstall.sh deletes skills the default install never installed,
  including user-authored ones (uninstall.sh:142).

No fixes were applied. The confirmed high and medium findings are
tracked as T018 through T036 in to-do.json; T037 triages the low and
disputed findings. Each task cites its finding location and ends with an
acceptance clause. The six disputed findings still need an owner
decision.

## Backlog audit against the codebase, 2026-11-03

Every task in to-do.json was audited against the tree at 2a37e4c
(52 agents: one auditor per task over a frozen backlog snapshot, an
adversarial confirmer for every verdict that would change the backlog,
and one hygiene pass; no file in the repository was modified).

Result for the seventeen done tasks: six verified outright (T002, T004,
T005, T007, T010, T016) and eleven partial. Of the partial ones, ten
deliver the capability but lack discriminating tests for some
acceptance clauses; their gaps are consolidated in new task T038, and
T003 and T012 carry appended audit notes (formula drift and a NO_COLOR
wording correction). T011 was reopened by the owner's decision: the
first-run form can never appear on the looper tui path (cli.go:98
dispatches before the form gate at cli.go:146), the same dispatch-order
defect as T018; it now depends on T018.

Result for the twenty open tasks: seventeen confirmed open as written;
T020, T027, and T036 were corrected. T020's citations were off (the
logging callers are settings.go:662-666, dashboard_data.go:239-242, and
imports.go:142-145; the no-sleep return is run.go:526); T027
undercounted (24 unpriced glm-* ids, not 8); T036 conflated two
distinct defects (unguarded value-option reads on all bash versions and
empty-array expansions before bash 4.4). Notes-level corrections went
into T019 (controllerAlive also breaks looper stop on darwin),
T026 (stranding mechanism is the clearSessionFiles skip at
settings.go:429-432), T028 (the loss window ends at the delete; the
naive fix would break resume-after-drain), and T037 (triage scope is
C25-C52 plus D1-D6; four lows are already folded into T020, T027, T029,
and T036).

New tasks: T038 pins the unpinned acceptance criteria of T001 through
T017; T039 records the detached mode in controller metadata
(publishController always writes "foreground"). Overlap guards:
T022 depends on T018 and T029 depends on T020, so two workers cannot
make conflicting edits to one function.

The hygiene pass claimed T023 sits at priority 2; the snapshot shows
priority 1, so that item was discarded. The backlog now holds 39 tasks:
16 done and 23 todo.

## Alpha promise review, 2026-11-03

Full report with evidence: /notes/alpha-promise-review-2026-11-03.md.
The question: across all alpha sessions (10 controller sessions, 81
transcripts, $304.17 reported total), did looper deliver its README and
manifesto promise? Verdict: yes on the core loop, with integrity intact;
three of the five cdafca9 fixes verified live, two unexercised.

- Fix scorecard live on run-0a86489 (0.9.1-dev.5): import flood gone
  (490,671 poll events over 3 h on the old build; six on the new build),
  import starvation gone (five queued imports processed within 21 min of
  the first check drain), no cleanliness gate composed since 07:30 while
  every prompt from 13:15 carries the delivery-model wording. Repeat
  detection and the repair header remain unexercised: no repeated check
  failure and no repair has occurred since the fixes landed.
- New finding: import conflicts are terminal. Four of five owner-queued
  plan imports ended status failed with sound scope reasoning (two wanted
  to land before the integrated T026; one contradicted SPEC v1.0
  exclusions; one cross-referenced the rejected plan), but no task,
  blocker, or board entry records the follow-up. The plans live only in
  runtime/acks/. A conflict should become a blocked task with its unblock
  condition.
- Deferred gaps confirmed live again: scheduling findings stayed tag-only
  (T028 wiring raised five times over 2.5 h until a human edit), and the
  cost shape is unchanged (compaction at 537K-1.39M; the live T015 gate
  session is the costliest yet at ~$35 and still running).
- Accounting hole: the 15:39Z upgrade stop killed a healthy 77-minute T026
  session mid-edit; its usage report is empty, so cancelled spend is
  invisible. The restart recovered the work only because the agent diffed
  the work copy.
- Hygiene: main is stale since the human's 14:41Z publish (T026's
  integration exists only on refs/looper-tasks), and the project root sits
  on an unborn master. Working-tree publication is correct; git
  presentation confuses humans.


## Alpha scheduling fixes, 2026-11-03

Evidence and research notes: /notes/alpha-looper-diagnosis-2026-11-03.md.
Session run-187bae9c1e92c4ba waits at event 496478 with zero ready tasks.

- Confirmed ownership cause: addFinding calls holdForOperator on an idle
  existing software task when an operator follow-up references it. Preserve
  existing ownership instead. New operator tasks still stay outside the queue.
  The regression fails for todo, blocked, and done tasks before the fix.
- Confirmed missing dependency path: import proposals only add tasks and cannot
  attach a new layout task to an existing final gate. Add an explicit gates
  field that only appends dependencies to idle tasks. Validate the combined
  graph before mutation. Preserve completed and retained attempt contracts.
- Confirmed import protocol gap: accepted scheduling deviations have no field
  separate from blocking conflicts. Add adjustments to the prompt, proposal,
  durable receipt, acknowledgement, and CLI output. Keep true conflicts fatal.
  This changes the structured contract, without guessing intent from prose.
- Regression fixtures use stub agents. They cover dependency scheduling,
  atomic rejection of unsafe gates, receipt retention, and ownership.
- The Alpha backlog repair is separately authorized by the user's
  "fix all" instruction. Preserve its active controller and unrelated changes.
  New source behavior applies only to future controllers; no installation or
  restart is required for the authorized backlog correction.

Validation: isolated `make test` passes, including 56 runtime tests,
Go tests, static analysis, installer tests, build checks, package checks,
and skill checks. Focused race tests pass. The same Alpha controller
accepted the backlog correction at event 496479 and resumed planning.
Only T015, T029, and T037 changed; device and publication gates remain.
No binary installation, controller restart, commit, or publication occurs.

## Skill installation ownership, T023, 2026-11-03

The installer now records owned skill names in `.looper-installed-skills`
inside the selected skills directory. Reinstalls update owned skills and keep
earlier receipt entries, including optional workflow skills. Existing skills
without receipt entries are skipped, so installation does not claim user files.
Ownership is recorded before each copy so an interrupted copy remains removable.

Uninstall validates the complete receipt before removing files. It removes
only recorded skill directories, then removes the receipt. It needs no source
skill tree. Without a receipt, it preserves legacy skills. Invalid receipts,
including symlinks and incomplete records, stop the command before removal.
The generated receipt is ignored by Git.

Validation: nine ownership regression tests pass. They cover the required
default install, a user-authored `git-commit` skill, and selective removal.
They also cover existing selected skills, workflow reinstalls, updates,
missing source files, dry runs, skip options, legacy installs, invalid receipts,
symlinks, prefixes, and custom locations. The package smoke test passes with
the real binary and the same acceptance case. Eight release installer tests,
the build, shell syntax checks, and `git diff --check` pass.
All installation fixtures stay in private temporary directories. No shared
installation, controller, backlog, Git reference, or repository setting changes.

## T024 retained merge failures, 2026-11-03

Both retained-work merge paths discarded Git errors. Reopening a blocked task
or repairing a result could launch a worker with unresolved conflicts.

Check both merge results. Remove the failed temporary worktree and hold the
attempt with durable conflict feedback. Preserve the original worktree, base,
result commit, and prior verification evidence. Include Git standard output
in merge errors because Git writes conflict paths there. Only count a dispatched
attempt as active when its worker actually starts.

Regression tests create real divergent commits. They cover conflicting and clean
merges for reopening and repair, saved feedback, retained edits, and failed
worktree removal. A full run test confirms that a reopened conflict exits idle
without waiting for a worker. Both conflict tests fail against the original
implementation through a Go overlay and pass with the fix. Ignore generated
`to-do.json.context/` output; existing rules already cover build output.

The runtime conflict fixture expected a repair worker to receive unresolved
conflicts. Update it to the T024 contract: one task integrates, the conflicting
task blocks with its original edits, feedback names the conflict, and no repair
worker starts. The updated fixture passes. Focused Go race tests also pass.

Final validation: `make test` passes, including all 56 runtime fixtures,
package smoke tests, and skill helper checks. Focused Go tests pass with the
race detector. `git diff --check` passes. No installation, commit, push, or
backlog edit is performed.

Repair 1 resolves the integration conflict in this file. Preserve the integrated
T023 ownership note and the retained T024 diagnosis and validation notes.
No implementation conflict remains. The focused retained-merge tests pass again
with the race detector on the integrated tree.
The integrated repair passes `make test`, including all 56 runtime tests,
package smoke tests, and skill helper checks. Both Git whitespace checks pass.

## Catalog pricing coverage, T027, 2026-11-03

The pricing resolver previously searched only the inferred provider. This
excluded GLM entries from other providers and both Codex Mini aliases.

- Resolve explicit provider IDs within that provider only. Preserve the
  Anthropic, OpenAI, and Z.AI defaults when they have a matching rule.
- Otherwise, search exact catalog IDs before model patterns. Catalog order
  resolves provider ties. Document these defaults in `prices/README.md`.
- Treat the catalog's empty price object as an explicit free marker.
  Missing rates, unsupported units, and unknown context tiers stay unknown.
- Iterate all 1,783 entries across 45 providers in the acceptance test.
  Include all 163 free markers. Check both provider-specific and bare IDs.
  Exercise scalar text estimates and the previously excluded model names.
- Ignore Go test binaries and the default coverage output. No build output
  is tracked. The pinned snapshot and its checksum remain unchanged.

Focused pricing, usage, and statistics tests pass with the race detector.
`go test ./...`, `go vet ./...`, and `git diff --check` also pass.

T027 repair 1 preserves both the integrated T024 notes and the catalog pricing
notes. The integration conflict affects only this file; pricing code and tests
merge without conflicts.

Repair validation: all 1,783 catalog entries resolve, including 163 free
markers. Focused race tests and `go vet ./...` pass. The first full Go run
times out in `TestImportAtCompletedCheckBoundary/failed` while waiting for
`Checking T001`. That test passes alone, and the full `go test ./...` rerun
passes. Both Git whitespace checks pass, with no unresolved index entries.

## T026 plan-import crash recovery, 2026-11-03

Startup preserved plan requests in `processing/`, but only claimed files in
`requests/`. A crash after claim left the submitter polling indefinitely.
Session cleanup also removed terminal acknowledgements after request removal.

Recover processing claims after state recovery and pending export recovery,
under the repository lock. Replay a receipt by request identifier before reading
source paths. Without a receipt, validate and capture the unaccepted source
again. Compare its digests with applied receipts through normal acceptance.
Accept the recovered claim across controller sessions. Ordinary unclaimed
requests retain the existing stale-session behavior. Keep retained-work and
publication boundaries unchanged.

Restore acknowledgements from saved receipts. Mark plan acknowledgements with
an optional request type, so session cleanup preserves terminal answers even
for digest replays and rejected requests without their own receipt. Keep claims
when state saves or acknowledgement writes fail. Check request removal errors.
No SQLite schema or task transition changes are required.

Regression tests kill a real helper controller process after claim, capture,
queued receipt creation, application, and request removal. They also cover a
new request with previously applied content. Two restarts must retain exactly
one receipt and one added task, and the original submitter poll must resolve.
Accepted imports recover after source deletion. Additional tests cover receipt
save failures, acknowledgement write failures, and a missing unaccepted source
that must return an explicit error instead of leaving a pending poll.

Generated test coverage is ignored in `/coverage.out`; existing `/build/`
rules cover build output and the temporary regression overlay. All fixtures
use private temporary repositories and databases. No shared service, backlog,
repository setting, installation, or publication changes are required.

Validation: `make test` passes, including Go tests, static analysis, installer
checks, build checks, all 56 runtime fixtures, package smoke tests, and skill
helper checks. The new recovery tests pass with the race detector. An overlay
that disables startup recovery makes the claim regression fail with the
original still-pending poll. Remove that temporary overlay before static
analysis because Go discovers `.go` files even under Git-ignored directories.
`git diff --check` passes. No commit, push, or backlog edit is performed.

T026 repair 1 preserves the integrated T027 pricing notes and test output
ignore rules alongside the retained import recovery changes. The integration
conflicts affect only `.gitignore` and this file.

Repair validation: `make test` passes on the integrated tree, including all
56 runtime fixtures, package smoke tests, and skill checks. The import crash
recovery tests pass with the race detector. Both Git whitespace checks pass,
and no unresolved index entries remain. Existing ignore rules cover generated
build output, Go test binaries, and coverage output.

## Negative persisted intervals, T030, 2026-11-03

Timing reads returned an error when a saved session or process ended before
its start. This also stopped statistics, status, and task inspection queries.
Clamp the end to the start during reads and warn on standard error. Keep the
saved timestamps, database schema, and JSON structure unchanged.

Regression tests cover both tables through a read-only connection. A negative
interval contributes zero to project totals, task totals, and daily statistics.
Healthy intervals still count. Plain and JSON status and inspect commands
remain usable. A Go overlay restores the original error branch and confirms
that the new tests fail against it, without changing the candidate files.

Focused timing, task timing, and statistics tests pass with the race detector.
`go test ./...`, `go vet ./...`, and the Git whitespace check pass.
Existing ignore rules cover
build output, Go test binaries, and coverage output. Tests create their database
and warning files in private temporary directories and remove them automatically.

T030 repair 1 resolves the notes conflict with the integrated T026 recovery
work. Preserve both sections. The timing implementation and regression tests
merge without conflicts. The acceptance tests and focused timing, task timing,
and statistics tests pass with the race detector on the integrated tree.

The first repair run of `make test` times out in the existing
`TestImportAtCompletedCheckBoundary/failed` test while waiting for
`Checking T001`. The complete boundary test passes alone on the same tree.
This matches the timeout already recorded under T027 repair validation.

The integrated repair passes the full `make test` rerun, including all
56 runtime fixtures, package smoke tests, and skill checks. Both Git whitespace
checks pass. No unresolved index entries remain. No backlog, shared Git
reference, repository setting, installation, or publication changes occur.

## T025 completed runs with oversized logs, 2026-11-03

The agent runner rejected event logs above 64 MiB before reading the Codex
result file. A completed run therefore lost its valid result.

Read a bounded tail for oversized event logs. Remove the first partial event
and prepend a JSON line with type `looper.log_truncated`. Atomically replace
only the retained event log. Include the marker within the 64 MiB limit.
Keep result-file limits, result validation, cancellation, and process failure
handling in place. Logs within the limit remain unchanged.

The acceptance test runs the full controller with a stub Codex process.
The process writes a valid result, creates a file, and emits 100 MiB of output.
The executable check verifies the file. The controller publishes the change
and exports the task as done. The retained log contains the marker and final
event. Additional tests cover the size boundary, missing logs, malformed
results, and process errors after oversized output. Focused tests pass with
the race detector.

Existing ignore rules cover `*.jsonl`, `/build/`, `*.test`, and `coverage.out`.
No generated build artifacts are tracked. All test fixtures use private
temporary directories. No external service or shared database is required.

Validation: `go test ./...`, `go vet ./...`, focused race tests, and
`git diff --check` pass. A temporary Go overlay restores the capped log read.
The acceptance test then fails because the task remains blocked (exit code 2).
The overlay uses the candidate source and does not change project files.
No backlog, shared Git reference, repository setting, or installation changes
are made.

## T028 startup drain requests, 2026-11-03

`NewEngine` deleted the stop file before publishing controller identity. This
could discard a request written by `looper stop` or the SIGTERM handler during
startup. Preserve the file through initialization and consume it at the final
safe boundary, after active work drains and state saves successfully. Report
request removal errors instead of claiming a completed drain.

Regression tests write the request before engine creation and after engine
creation. Both runs drain before planning or dispatch, leave the task pending,
and remove the completed request. A new engine then executes the pending task
and completes normally. A separate test covers request removal failure.
Existing signal tests confirm that SIGTERM writes the same request without
cancelling work, while SIGINT cancels.

Focused lifecycle tests pass with the race detector. Temporary Go overlays
restore the startup wipe and retain the completed stop file separately. Each
mutation makes the acceptance test fail for the expected reason. The overlays
use candidate source files and leave project files unchanged.

Existing `.gitignore` rules cover `/build/`, `*.test`, and `coverage.out`.
No generated build artifacts are tracked. Tests use private temporary
repositories and databases; they require no external services.

The first `make test` run fails in the existing
`TestCancelledCheckRetainsResourcesUntilRecovery` test: its completed recovery
retains the fixture database. The test passes alone on the same candidate.
The full checks are rerun without changing that test or the resource code.

The full `make test` rerun passes: Go tests, static analysis, installer checks,
build checks, all 56 runtime fixtures, package smoke tests, and skill checks.
The final focused lifecycle tests pass with the race detector. The Git
whitespace check passes. No backlog, shared Git reference, repository setting,
installation, or publication changes are made.


## T031 unchanged verification during run recovery, 2026-11-04

Run recovery applied the replacement-command guard to every proposal. This
rejected an unchanged command such as `head -c 1 retained.txt` because it
contains no recognized check keyword. Compare the proposal with the effective
recorded command before applying that guard. Include plan commands, explicit
overrides, and saved recovery corrections in that comparison. Preserve all
other recovery validation and the guard for changed commands.

Regression tests cover all three command sources, rejected replacements, and
retained-work validation. Controller tests recover the original keyword-less
command, integrate the retained task, and complete its successor. They also
cover restart after the recovery proposal is applied. Focused tests pass with
the race detector. A temporary Go overlay restores the unconditional guard;
both controller cases then fail because recovery is rejected. The overlay
uses candidate source files and leaves project files unchanged.

Existing `.gitignore` rules cover `/build/`, `*.test`, and `coverage.out`.
No generated build artifacts are tracked. Tests use private temporary
repositories and databases. No external services or shared resources are
required. No backlog, shared Git reference, repository setting, installation,
or publication changes are made.

Final validation: `make test` passes, including all 56 runtime fixtures,
package smoke tests, and skill helper checks. Focused race tests and
`git diff --check` pass.

## T032 nested modules in verification detection, 2026-11-04

The nested-project scan skipped markers that matched the root marker. A root
`go.mod` and a child `go.mod` therefore selected `go test ./...`, which skips
the child module. Count every supported child marker in the existing shallow
scan. Preserve ignored directories and the precedence of explicit Makefile
test targets.

Follow `docs/UI-PLAN.md`, section "Verify command detection": multiple project
roots leave the override empty so the planner selects verification. Do not
replace the planner's command with a parent-only check. Tests cover matching
Go, JavaScript, and Rust markers, ignored directories, and Makefile precedence.
A real Go fixture proves that a root-only check misses a child failure. The
planned command checks both modules, catches the failure, and passes after
the child is repaired. Empty verification remains invalid.

Focused detection tests pass with the race detector. A temporary Go overlay
restores the same-marker exclusion. All three matching-marker cases fail,
and the Go fixture confirms the child failure is missed. The overlay uses
candidate source and leaves project files unchanged.

Existing `.gitignore` rules cover `/build/`, `*.test`, and `coverage.out`.
No generated build artifacts are tracked. Tests use private temporary
directories and require no external services. No backlog, shared Git reference,
repository setting, installation, or publication changes are made.

Validation: Go tests, static analysis, installer checks, and build checks pass.
The first `make test` run reaches runtime fixtures but fails because the root
filesystem fills. Git writes and SQLite report storage errors. Rerun the
remaining checks with a private `LOOPER_RESOURCE_PREFIX` directory under
`/dev/shm`, without deleting shared files or changing tests. All 56 runtime
fixtures, package smoke tests, and skill helper checks pass there. Temporary
files are removed automatically. `git diff --check` passes.

T032 repair 1 confirms that the combined check also failed from exhausted
disk space, rather than a detection failure. Preserve the retained fix and
regression tests. The complete `make test` command passes with `TMPDIR` in a
private `LOOPER_RESOURCE_PREFIX` directory under `/dev/shm`. All 56 runtime
fixtures pass. The temporary directory is removed after the command exits.
Detection tests also pass with the race detector. Existing ignore rules cover
all generated output; no build artifacts are tracked. No shared files,
repository settings, or backlog files are changed.

## T033 settings on the first keypress, 2026-11-04

The settings key set an exit action without returning the quit command.
The next key triggered that command through the dialog handler. Return
`tea.Quit` in the same update that handles `s`. The existing wrappers then
open the settings form. Keep the current dashboard view during this handoff
because settings has no inline dialog view.

The regression test fails before the fix for both `s` and `S`, with local
and attached controls. It passes after the fix and verifies that the view
does not become blank. Tests also preserve read-only rejection and the
existing add-plan, drain, exit, help, tail, and unknown-key behavior.

Validation passes: `go test ./internal/ui -count=1`, the full interface suite
with the race detector, focused Looper dashboard and attachment tests, and
`git diff --check`. Existing ignore rules cover `/build/`, `*.test`, and
`coverage.out`; no generated build artifacts are tracked. This change needs
no external services, installation, publication, or backlog changes.

## Default coding agent changed to Claude, 2026-11-04

Owner feedback after the self-run: the controller used codex workers
because the non-interactive `looper start` path cannot ask the first-run
form, and the built-in default was codex. The owner discovered this only
after workers were running and had to fix it with `looper config` by
hand (the project profile now pins agent=claude and verify=make test).

Change (commit 468284a): the built-in default agent is now claude, the
first-run form preselects it through the same default, and a controller
start with no saved profile and no explicit agent prints a one-line
notice naming the agent and pointing at `looper config`. JSON output is
unchanged; TestParseDefaults and the new TestDefaultAgentNotice pin the
behavior.

The commit was staged selectively: settings.go and README.md also carry
uncommitted self-run task work (T023, T026), which stays in the working
tree for the resumed run to publish. The installed binary is 0.9.1-dev.9
built from 468284a alone (previous binary kept at
/tmp/looper-before-claude-default); the running alpha controller
keeps its own image and is unaffected.

## Add tasks through the controller, 2026-11-04

Reviewed Codex session `01a1a3d0-10a2-7460-be34-e15714b6dfcb` from
Alpha. It added six refactoring tasks by editing `to-do.json` because
only `add-plan` existed. Add `looper add-task <file.json> [--json]` for one
task or a batch. Reuse the typed controller request transport. Apply at loop
boundaries, including idle polling, without stopping workers. Validate the
combined backlog before mutation. Preserve existing metadata and attempts.
Reject external edit conflicts, stale sessions, duplicate IDs, invalid
statuses, unknown dependencies, and cycles. Export through the existing
journal. Requests use the existing session lifetime; they are not durable
imports across controller restarts. A timeout does not cancel a request.
Existing controllers need a later restart to support the new request type.
No live runs, backlog files, installations, or publications are changed.

Validation: focused task-add, request transport, requeue, and parser tests pass
with the race detector. `go vet ./internal/looper` and `git diff --check` pass.

The full `go test ./...` run fails in agent fixtures with `invalid_result:
final output must contain one JSON object`. A temporary Go overlay removes
the new request handler from the run loop. With that overlay,
`TestRunWithoutAssessmentAddsNoProcess` still fails with the same planner
error. This failure occurs independently of task submission. The interface
package passes. The overlay leaves repository sources unchanged.

## Claude-default test regression and tui recovery refusal, 2026-11-04

`looper tui` refuses to start with "the project branch moved" because the
killed self-run saved its session head before four commits landed; recovery
accepts only a new commit whose tree equals the run's last published tree,
so that session can never resume. The refusal is correct. The run's
integrated work sits uncommitted in the working tree and a fresh session
will carry it as the baseline.

Preparing the restart exposed a regression from the Claude default
(468284a): the agent stubs answered only through the codex result file,
and codex and claude parse different channels - codex reads the
--output-last-message file, claude reads a structured_output envelope from
stdout, and the claude adapter passes no --output-last-message at all, so
the unattended-recovery stub crashed on an empty redirect under set -e.
Commit fc79fa9 makes the stubs answer on both channels, guards the empty
redirect, and sets both bins in the two default-coupled fixtures. The full
package passes at fc79fa9 on a frozen tree; the working tree still holds
the killed run's task work and the owner's concurrent agent edits, so a
full make test runs once that work lands.

Restart procedure once the tree is quiet: make test, archive
~/.looper/looper-f42bdd84 (keep runtime/profile.json), then looper start
--jobs 1 --once; the profile pins agent=claude and verify=make test.

## Self-run restarted on Claude, 2026-11-04

The owner said "you fix it". The killed run's T025 work was half-landed:
its oversized-log fixture emitted the result envelope before the bulk
output, so the 64 MiB tail truncation dropped it and the claude adapter
saw no result ("invalid summary", then the dispatch limit). The fixture
now re-emits the envelope after the bulk output with a leading newline,
matching how real Claude streams end.

Full make test then passed on the combined tree (the killed run's stage-1
work, the concurrent add-task/config work, and the T025 finish), landed
as d26f12e with the whole validated state. Binary 0.9.1-dev.11 installed
(previous kept at /tmp/looper-before-d26f12e). The dead session moved to
~/.looper/looper-f42bdd84-killed-selfrun; profile.json kept, pinning
agent=claude and verify=make test.

Fresh controller: session run-5aff45ad4e2d0a66, jobs 1, --once, and the
first worker dispatch runs under claude. Remaining ready work: T034
(redoing, it was in flight at the kill), T035, T036, T038, T039, T040,
T041; eleven tasks stay blocked for stage 2 and the owner.

## Symlinked assessment entry, 2026-11-04

T035. The Measuretwice adapter skipped its CLI block when Node loaded it
through a symlink: Node resolves the entry module to its real path but
leaves `process.argv[1]` as typed, so the URL comparison failed, the
process exited 0, and no report was written. `assessWithin` treats a
missing report as success, so the skip was silent. Reproduced before the
fix: direct invocation with a missing evidence file exits 1 and writes an
error report; the same call through a temporary symlink exits 0 and writes
nothing.

The entry check now resolves the real path of both `process.argv[1]` and
its own module before comparing. Resolving both sides also keeps
`--preserve-symlinks` working, where the module URL keeps the linked
spelling. Verified direct, file-symlink, symlinked parent directory,
relative path, and `--preserve-symlinks` invocations; the error path and
the oversized-evidence path both write byte-identical reports to the
direct call. A regression test runs both invocations and compares the
reports. The four existing adapter tests need the optional Measuretwice
package and were validated against the local checkout at
`/home/user/measuretwice`; `node_modules` stays untracked and was removed
afterwards.

## Acceptance pinning tests, T038, 2026-11-04

T038. The 2026-11-03 audit found acceptance clauses of T001 through T017
without a discriminating test. Every listed clause now has one, and each was
verified to fail when its behavior is removed (a mutation pass over the
production code, one mutation at a time, restored after each run).

- T001: `TestResumeReceiptExpandsScopeAndBlocksDispatch` seeds a running
  attempt with a matching receipt.json whose files list a path outside the
  plan, restarts the controller, and asserts the scope expansion, the ready
  phase, and the dispatch block. `TestObserveScopeBlocksCompetingNarrowScope`
  is the TestObserveScope variant whose competing task carries its own narrow
  scope, so the block comes from the observed path and not from a whole-tree
  fallback.
- T003: `memoryFiles` is the path-injection seam; production still reads
  `/proc/meminfo` and both cgroup hierarchies. Tests cover the minimum of
  bounds, the unlimited and unreadable branches, the jobs=auto container
  clamp, and the dispatch throttle (`TestDispatchThrottleLimitsWorkersUnderLowMemory`
  holds three stub workers at one while available memory stays under 1 GiB;
  the ample-memory control keeps two).
- T006: `TestCustomTaskFileExcludesItsDerivedSchema` runs on `plans/board.json`
  and asserts the excluded pair and a snapshot without them;
  `TestCustomTaskFileGuardsSchemaSymlink` rejects a symlinked derived schema
  and a symlinked custom task file.
- T008: `TestParseVerboseFlag` covers `--verbose` and `-v`;
  `TestVerboseEmitsExactlyOneConfigEvent` runs a finished project twice and
  asserts exactly one config event when the flag is set and none without it.
- T009: `TestConflictingHeadPreparesOncePerCompletedCheck` runs two conflicting
  results with two check slots and a one-second verification: exactly one
  defer event while the first check is in flight, one retry after it
  completes, and a decision for the conflicting head. An unthrottled loop
  defers thirteen times in the same window.
- T012: `internal/looper/pty_linux_test.go` allocates a real pseudoterminal,
  because terminal detection is the behavior under test. It covers a piped
  writer, TERM=dumb and an unset TERM, --plain on a terminal, and NO_COLOR
  keeping the interactive layout without escapes. `TestEventStyleTable` pins
  the whole glyph and color table.
- T013: `TestEffortAndSessionSettingsApplyLive` applies effort and jobs
  through a settings request and checks the captured operation plus an
  unchanged check semaphore; `TestCaptureIsImmutableUnderEffortAndSessionChanges`
  runs the mid-work application under -race;
  `TestIdleWaitWakesForQueuedRequest` covers the request wake and the
  cancellation return.
- T014: `TestDispatchLimitExitReason` asserts exit code 2, the limit event,
  the dispatch_limit shutdown record for its own session, and retained
  undispatched work; `TestReadOnlyRejectsControlKeys` (internal/ui) covers the
  x, s, and a keys in both cases, read-only and controlling.
- T015: `TestTUIAttachesToOwnedRepository` runs runTUI on pseudoterminals with
  the repository lock held and detaches with q;
  `TestTUIAttachReportsUnverifiableMetadata` proves the same dispatch reaches
  the attach path; `TestRemoveControllerKeepsForeignSessionRecord` pins the
  foreign-session guard.
- T017: `TestRepairFallsBackToRecordedEvidenceWhenDiagnosisFails` covers a
  failed and a file-changing consultation, asserting the repair still
  launches with the recorded evidence, no invented cause, the diagnosed mark,
  and the diagnosis-error event.

Production change: only the memoryFiles seam in internal/looper/config.go. No
existing test was removed or weakened. Validation: `go test ./...`,
`go vet ./...`, `go test -race ./...`, and the runtime suite all pass; darwin
build and vet pass. The pseudoterminal tests carry a linux build tag and skip
where no pty is available.

## Detached controller mode, T039, 2026-11-04

T039. `NewEngine` always published `ControllerModeForeground`, so a controller
started by `looper start` recorded mode `foreground` in controller.json and in
the durable session event, although `RunDaemon` sets `Config.Detached`. The
engine now derives the published mode from that field: detached for the daemon
child, foreground for `looper run` and `looper tui`. `docs/UI-PLAN.md` Part 5
lists mode as a controller.json identity field, so the option to remove the
constant was rejected; the recorded value is now correct.

Pinning tests, both verified to fail against the original hardcoded call:

- `TestStartDetachedRecordsDetachedMode` starts the real binary through
  `StartDetached` (the `looper start` path), waits for readiness, and asserts
  controller.json reports mode detached. It stops the controller with SIGINT
  through the same cleanup guard the existing process tests use.
- `TestRunDaemonRecordsDetachedSessionMode` runs the daemon entry point
  in-process on a finished repository and asserts the durable `session` event
  in state.db, which embeds the full ControllerInfo, reports mode detached for
  the readiness session. This survives controller exit and metadata removal.

Existing `view_test.go` still pins foreground for an ordinary engine, and the
view snapshot carries the mode unchanged. No UI consumer branches on the mode
string.

Validation: the focused daemon tests, `go test ./...`, `go vet ./...`, the
Git whitespace check, focused race tests on the daemon and controller paths,
and the complete `make test` pass (8 installer tests, 9 skill-install tests,
build stamps, all 56 runtime fixtures, package smoke, skill checks). The root
filesystem was near full, so `make test` ran with `TMPDIR` and
`LOOPER_RESOURCE_PREFIX` in a private directory under `/dev/shm`, removed
afterwards. No commit, installation, push, or backlog edit is performed.

### Repair round, 2026-11-04

The first verification failed on `TestReviewHeartbeatAndCancellation/true`
with "silent review", which is unrelated to the detached-mode change. Cause,
reproduced directly: the cancel subtest gave the review 70 ms of context and
asserted a heartbeat. `runReviewAgent` does unbounded setup work before its
heartbeat loop starts, so on a loaded machine the deadline expired during
setup. The agent then returned `context.DeadlineExceeded` at once, the loop
exited before its first 10 ms tick, and zero heartbeats existed — a valid
cancellation that still reads as a silent review. A scratch call with an
already-expired context reproduced the exact signature (deadline error,
1 ms elapsed, 0 heartbeats).

The subtest now cancels from the first recorded heartbeat instead of a fixed
offset, so both of its assertions hold by construction: heartbeats exist
before the cancellation, and cancellation still returns long before the
agent's 5 s sleep would finish. The promptness bound moved from 1 s to 3 s
for the same reason; a missing heartbeat still fails the test. The unchanged
`false` subtest still pins heartbeats for a review that runs to completion.

Live confirmation of T039 outside the test harness: a temporary `looper start`
on a scratch repository published `controller.json` with `"mode": "detached"`
and the durable `session` event in `state.db` carried the same mode. The
daemon survived its parent's exit (PPID 1). It was stopped with `looper stop`
and SIGINT after it began a live review, and its scratch runtime is registered
in the session cleanup file.

Validation after the repair: 25 repeats of the review test, 10 repeats under
16 CPU load loops, the focused daemon and review tests, `go test -count=1
./...`, `go vet ./...`, the Git whitespace check, focused race tests, and the
complete `make test` all pass. Changes stay uncommitted in this worktree.

## Dashboard animation opt-out, T040, 2026-11-04

T040. `docs/UI-PLAN.md:343` requires `--no-animation`; the built revision
exited 2 with `unknown option --no-animation`, and the dashboard initialized
and advanced its bootstrap spinner without any animation preference.

- `--no-animation` now parses on every dashboard-capable command (`run`,
  `tui`, `start`, `attach`) into `Config.NoAnimation`. It changes
  presentation only: it never selects plain or JSON output, emits no events,
  and does not alter execution. Help documents the flag.
- `ui.Controls.NoAnimation` is the animation preference the engine hands to
  the UI. Both entry points thread it: `runDashboardController` (controlling
  dashboard) and `runAttach` (attached `tui`).
- With the opt-out, `spinActive` stays false, so the poll tick never issues
  spinner ticks and an arriving spinner tick is ignored without advancing a
  frame. `spinnerMark` replaces the animated braille frames with one fixed
  bullet `•`. All status evidence keeps updating: the BOOTSTRAPPING label,
  stream size, output age, the stalled-stream warning, keys, and dialogs.
  The one-second poll tick remains because it drives data refresh, which is
  execution, not motion. The dashboard help names the option.

Pinning tests, each verified to fail against a mutation that removes the
behavior:

- `TestParseNoAnimationFlag`: parse, default off, composed with `--json`,
  output mode unchanged, help entry. Mutation: delete the flag case.
- `TestNoAnimationRunKeepsEventsAndExitCode`: runs with and without the flag
  exit 0 with identical event-kind sequences and no new events.
- `TestDashboardControllerThreadsNoAnimation` (both directions).
  Mutation: drop the controls wiring.
- `internal/ui` `TestNoAnimationKeepsStatusReadableWithoutMotion`: frozen
  spinner under a growing stream, ignored spinner tick, static marker, kept
  evidence and stall text. Mutations: remove the `spinActive` gate or the
  static marker.
- `TestNoAnimationKeepsControls`: view keys, the settings handoff, and
  read-only rejection behave as before.
- `TestTUIAttachNoAnimationShowsStaticStatus` (linux PTY): a real attach on
  pseudoterminals renders BOOTSTRAPPING through the static bullet, draws no
  animated frame, and detaches cleanly on `q`. Mutation: restore the frame
  view in `spinnerMark`.

Pre-existing, unchanged: a 12-row bootstrap screen overflows its height with
and without animation alike; 14 rows fits both. Not part of this change.

Existing ignore rules cover `/build/`, `*.test`, and `coverage.out`; no
generated artifacts are tracked.

## Dashboard plan-import results, 2026-11-04 (T041)

Both dashboard modes now track every submitted import from structured state.
The finding: `runDashboardController` discarded the `waitForPlanImport`
result, the attached callback discarded the request ID, the dialog only said
"Plan queued", and `ViewSnapshot` carried no import records, so import
progress was invisible after submission and after reconnecting.

- `ViewSnapshot` gains `Imports []ImportView` (request ID, status, plan
  paths, added task IDs, coverage, conflicts, adjustments, gates, error,
  timestamps). The engine copies `State.Imports` receipts into every
  published snapshot, so `view.json` is the reconnect path; no event parsing.
- The board renders a bounded "Plan imports" section: all pending receipts
  plus the three newest terminal ones, in submission order. Labels match the
  plan: Queued, Waiting for active work, Planning, Applied, Failed, with
  added task IDs, coverage (`requirement -> task · evidence`), gates,
  adjustments, and failure detail. With a pending import and no active work,
  the activity line reads IMPORTING because an accepted import pauses
  ordinary dispatch.
- `applyPlanImport` publishes the view when a receipt enters planning.
  Analysis blocks the loop synchronously, so the boundary publish would
  otherwise arrive only after the agent finished and dashboards showed a
  stale queued status during the longest phase.
- `Controls.AddPlan` returns the request identifier. Both the controlling
  wrapper and `dashboardAttachment.addPlan` pass it through, and the dialog
  notice names it ("Plan queued import-… · path · watch it under Plan
  imports"). The dead ack-polling goroutine is removed; `waitForPlanImport`
  remains for the CLI. The applied event now lists task IDs beside counts.

Validation: new UI cases cover all five states, results, bounding, notice
identity, held dispatch, and phone-size fits. New Looper cases cover
published records read back by a fresh observer, the queued publish before
processing, the planning publish held open by a gated analysis agent, the
attachment submission path, and the controlling wrapper's published receipt.
`make test` (56 runtime fixtures) and race suites pass. Scratch render
inspected at 90 columns.

### Repair round: resource fixture tear, 2026-11-04

The first combined verification failed only in
`TestCancelledCheckRetainsResourcesUntilRecovery`: "completed recovery
retained its database". The T041 changes were green; the same test had
already flaked once during T028 and passed alone.

Reproduced under CPU load (about 15 failures per 100 iterations). The
failure path dumped the lease: status `cleaned`, no error, no
`cleanup-proof`, and a **zero-byte** `cleanup-resources.sh`. Root cause:
the test fixture created the resource (`touch database`) before
registering the cleanup script, violating the documented contract
(register cleanup before creating external resources), and the test
polled for the cleanup file's existence. Bash's `cat >` creates the file
empty before the heredoc content lands; a cancel in that window tore the
registration, the kill left an empty script, and the recovery sweep
sourced nothing, exited 0, and marked the lease cleaned while the
database survived.

Fix, test-side only: `resourceSetupFixture` now registers the complete
cleanup script first and creates the resource last, so waiting for the
database proves the registration is complete and a cancel can no longer
tear it. The poll target is the database; the assertion set is unchanged,
and the failure message now reports the lease status, error, and
registered script. Production is unchanged: with a contract-conforming
setup, an empty registration means no external resources were created,
so marking the lease cleaned stays correct.

Verification: 300 iterations under the same CPU load that produced the
failures all pass; a Go-overlay mutation that marks the lease cleaned
without sourcing the script still fails the test. Full `make test`
(installer, build, 56 runtime fixtures, package smoke, skill checks),
`make race`, and the whitespace check pass.

## Add-task request clearing the live plan, 2026-11-04

T049. Two alpha controller crashes (sessions `run-a1084b23a3fcfca4` and
`run-d87d53c1fea47bba`) ended with `controller panic: runtime error:
invalid memory address or nil pointer dereference` immediately after the
`Added 1 task(s)` event, each with one attempt implementing.

Cause confirmed in source. `applyAddTaskRequest` (internal/looper/add_task.go)
set `State.Plan = nil` so the next planning pass would rebuild, but that pass
runs only at an idle boundary. The dispatch tick that followed kept calling
`compatible`, which reads `Plan.Scope` on a value receiver; a nil plan
dereferences there. The sibling invalidations in `applyPlanImport`
(internal/looper/imports.go) and `applyRequeueRequest`
(internal/looper/dashboard_data.go) carried the same hazard, the requeue one
through the window between its active-work guard and its export. The idle
re-baseline in `refreshIdle` is not affected: it cannot run while work is
retained.

Change: all three sites keep the plan and clear only `State.PlanSignature`.
`plan` already treats a stale signature as needing a rebuild, and
`Plan.Scope` returns the full-tree scope for a task missing from the plan, so
concurrency gating stays conservative for newly added tasks until the real
replan. This is the same pattern `recovery.go` already used for command
corrections.

Regression coverage, both failing before the change and passing after:

- `TestAddTaskWhileRunningKeepsLivePlan` applies a request against a running
  attempt and a live plan, then checks the plan survives, the signature
  clears, and the added task stays incompatible with the running work.
- `TestAddTaskRequestWhileWorkerRuns` drives a full `Engine.Run` with a stub
  agent that holds the first worker, submits the request while it implements,
  and releases it only after the acknowledgement. It asserts the controller
  completes all three tasks, replans after the request, and that the request
  applied strictly between the first task's start and result events.

Test-design note: the first version of the runtime fixture let two workers
overlap a publication and exposed a separate, pre-existing race. `publish()`
snapshots the repository root while a concurrent worker's `atomicWrite`
renames a `.looper-write-*` temporary in the runtime tree; `git add -A -- .`
stats the vanishing file and exits 128, which would fail the publication.
About 5 failures in 20 runs. The fixture now scopes both planned tasks to one
write path and makes the added task depend on the first, so exactly one
attempt is ever in flight and the race cannot fire. The production race stays
open and is reported as a follow-up.

Verification: `make test` (Go suite, vet, installer, build stamp, 56 runtime
fixtures, package smoke, skill checks), `make race`, and the whitespace check
pass. 25 consecutive runs of the new runtime fixture pass.

## Root snapshots skip the runtime tree, 2026-11-04

T052. The follow-up race from the T049 fixture work: `publish()` snapshots the
repository root while concurrent workers run, and their `atomicWrite` calls
create and rename `.looper-write-*` temporaries under the runtime tree. When
`git add -A -- .` read a directory between a temporary's creation and its
rename, git stated the vanished name, exited 128, and the controller ended
with an error shutdown. About 5 failures in 20 runs originally; the dedicated
fixture below reproduces it on nearly every publication.

Verified git behavior first (git 2.47.1): an `:(exclude)` pathspec on the
runtime path prunes the traversal entirely, zero file syscalls under it; but
the same pathspec fails the add with "The following paths are ignored" when
the runtime path is itself ignored. An ignored directory is already skipped
by the plain scan without a stat, so the two cases never overlap.

Change: `Repository` records `Runtime`, the repository-relative path of the
runtime tree (empty when `LOOPER_BASE_DIR` lives outside the repository).
`SnapshotFrom` prunes that path from the staging add whenever it scans from
the repository root. A `git check-ignore -q` gate runs per snapshot: the
pathspec is passed only when the runtime path is not ignored, so the
documented ignored-pathspec failure cannot fire. Ignore rules are versioned
content, so the gate is not cached across snapshots. Scans from worktrees
keep the plain command; their pathspec is already bounded to the worktree.
Control files still leave the temporary index through the existing
`git rm --cached`.

Regression coverage, each failing before the change and passing after:

- `TestSnapshotSurvivesConcurrentRuntimeWrites` hammers the real
  `atomicWrite` against four files under the runtime tree with
  production-scale payloads (a temporary's lifetime covers its write and
  fsync) while 25 root snapshots run. Pre-fix it failed on the first or an
  early snapshot with the exact production error; post-fix 10 consecutive
  runs pass.
- `TestPublishOverlapsConcurrentWorkerWrites` drives a full `Engine.Run`
  with two stub-agent tasks on separate write scopes. The T002 worker
  churns `.looper-write-*` temporaries in its artifact directory; T001
  returns only after that churn starts, so its publication runs inside the
  overlap, and the run ends only after the fixture releases T002. Pre-fix
  the run died with `git add -A -- .: fatal: unable to stat
  '.../work-00-session-<id>/.looper-write-<n>': exit status 128`; post-fix
  15 consecutive runs complete both tasks and the event order proves the
  publication ran inside the second worker's attempt.
- `TestSnapshotSkipsIgnoredRuntimeTree` pins the check-ignore gate: an
  ignored runtime tree keeps the plain scan and the snapshot still succeeds
  and excludes the tree.

Verification: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks) passes. The race suite passed twice
uncached and `make race` passes; one first-attempt `make race` failed once
without a reproducible test name and did not recur in three later full runs
or in five focused race runs of the new tests, matching the known flake
class rather than this change. Git whitespace checks pass.

## Invalid startup plans rejected before work, 2026-11-04

T045. Live run at 5be18bd: in a temporary project, `looper --once --plan
missing-plan.md to-do.json` printed "cannot read plan ...: no such file or
directory" as a log line, then planned, executed, checked, and published T1
and T2, reported goal satisfaction, and exited 0. docs/UI-PLAN.md Part 7
requires rejecting unreadable input before starting work.

Cause confirmed in source. `startupImportPlans`
(internal/looper/requirements.go) logged the capture failure as an
`import-error` event and returned without setting the controller error, so
initialization completed and the run loop started normally.

Change, three boundaries:

- `Engine.initialize` validates every supplied plan file with
  `validatePlanFiles` before any state work, bootstrap, recovery, retained
  publication, or dispatch can run. A failure records one `import-error`
  event and fails the run with exit 1.
- `startupImportPlans` now sets the controller error when capture fails, so a
  file that vanishes between validation and capture also stops the controller
  instead of logging and continuing.
- `StartDetached` validates in the parent before spawning the daemon child.
  Without this, `looper start --plan missing.md` printed "Controller
  detached", reported exit 0, and the child then died at initialization.

Regression coverage, each failing before the change and passing after:

- `TestInitializeRejectsInvalidStartupPlans`, the initialization gate and its
  single `import-error` event.
- `TestStartupImportCaptureFailurePropagates`, the capture boundary in
  `startupImportPlans`.
- `TestStartupPlanValidationCoversEveryFile`, one invalid path rejecting the
  whole invocation, with no import queued and no artifacts captured.
- `TestRunRejectsInvalidStartupPlansBeforeWork`, a full `Engine.Run`: exit 1,
  no agent call, unchanged head, no task output, unchanged backlog, no start
  or finish events, error shutdown record.
- `TestBootstrapRejectsInvalidPlans`, the fresh-project path: no backlog is
  created from a rejected invocation.
- `TestStartDetachedRejectsInvalidPlans`, the parent gate: exit 1 with the
  rejection on stderr and no detached-controller output.
- Runtime fixture `test_missing_startup_plan_fails_before_work`: the evidence
  command through the real binary. Before the fix it printed the full run
  through "Project goal satisfied." and failed the exit-code assertion.

Live verification with the built binary in a temporary project: the missing
plan fails with exit 1 before any work; the same project with a valid plan
still executes and publishes both tasks and reports satisfaction;
`looper start --plan missing-plan.md` fails in the parent with exit 1.

Verification: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks) and `make race` pass. Backlog content,
task transitions, publication rules, and JSON output for valid runs are
unchanged.

## Dispatch guards for a nil plan, 2026-11-04

T050, defense in depth for the T049 crash class. `State.Plan` was
dereferenced without a nil check at three sites that run while work is
active: `compatible` (`Plan.Scope` on a value receiver), `launch`
(`clone(*e.State.Plan)`), and the speculative check spawn in `Run` (the same
clone). Every other reader already guards. Two self-run sessions
(`run-3a03e3601fdd1152`, `run-4b9d54b1726b438d`) ended with the nil-pointer
controller panic through this path.

Change, per the accepted contract:

- `compatible` reports a task not dispatchable when the plan is nil: without
  scopes there is nothing to gate concurrency against.
- `start` and `launch` return the new `errPlanMissing` before any attempt
  state exists or event fires; the dispatch loop treats that sentinel as a
  deferral, not an error. `repair` returns it before touching the attempt,
  and both of its call sites in `Run` requeue the attempt into `pending` so
  the work retries after the next planning pass.
- The check-spawn loop breaks for the iteration when the plan is nil, the
  same shape as the existing deferred-head break.
- Applied-context validation keeps its original precedence in `start` and
  `launch`; the missing-import error still surfaces first
  (TestMissingAppliedContextPreventsWorkAndCompletion pins it).
- While work is in flight against a nil plan, one `defer` event reports the
  wait, deduplicated across ticks.

Known property: the deferral waits for a planning pass, and planning runs
only at an idle boundary, so a nil plan that persists while work stays
active waits rather than progressing. After T049 no code path nils the plan
mid-run, so this is the unreachable tail of the guard; the alternative was
the panic. A restart resumes such state through the idle replan when no
attempt is pending.

Regression coverage, both failing before the change and passing after:

- `TestNilPlanDefersDispatchSites` drives `compatible`, `launch`, `start`,
  and `repair` with a nil plan: no panic, `errPlanMissing` from the launch
  sites, attempt state untouched, and unchanged gating with a live plan.
  Pre-fix it panicked inside `compatible` exactly at the `Plan.Scope` read.
- `TestRunWithNilPlanDefersWork` resumes the persisted state a crashed
  pre-T049 controller leaves (one ready attempt with its result commit, a
  ready todo task, no plan) and drives the live loop: pre-fix the run ends
  with `controller panic: runtime error: invalid memory address or nil
  pointer dereference`; post-fix the iterations complete, the deferral
  event is recorded exactly once, no agent runs, no check is spawned, the
  attempt stays ready, the ready task stays todo, and cancellation stops
  the controller cleanly.

Verification: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks), `make race` (race suite plus 57 race
fixtures), and the whitespace check pass.

## Bootstrap board clipped to short screens, 2026-11-04

T048. A 30x12 terminal with a bootstrapping snapshot rendered 13 lines with
animation (12 without), overflowing the screen; 30x14 was the smallest size
where both modes fit. Reproduced in this worktree with a scratch model before
the change.

Cause confirmed in `fitBoard`. It always emitted header lines, one body-line
window, the scroll-hint row, and the footer. `boardLines` floors the body
window at one line, so once header plus footer already filled the screen the
fixed extra rows pushed the total past the terminal height. The bootstrap
screen is the visible case because its header wraps to five to seven lines at
width 30 and the panel follows; the animated spinner frames carry a trailing
space (two cells versus the static marker's one), which wraps one line further
and overflows where the static mode still fits.

Change: `fitBoard` now reserves the footer's rows first. Board lines fill what
is left; the scroll-hint row is used only when one row remains for it. A short
screen gives that row to board lines and clips the board at the footer from
the bottom, so the header keeps its context and the controls never scroll off.
Screens that already fit render exactly as before, hint and blank separator
included.

Regression coverage, failing before the change and passing after:

- `TestBootstrapBoardFitsShortScreens` walks heights 8 through 16 at width 30
  in both animation modes asserting the view stays inside the screen, checks
  the reported 30x12 case keeps the BOOTSTRAPPING label, stream evidence, and
  controls in both modes, checks the scrolled view fits too, and pins that a
  roomier screen (30x14) keeps the `[j] More below` hint.
- The T040 static-marker pin in `TestNoAnimationKeepsControls` moves from the
  14-row workaround to 12 rows, where both modes now fit; its comment no
  longer claims the 12-row overflow.

Verification: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks) and `make race` (race suite plus 57
race fixtures) pass. `git diff --check` is clean.

### Repair round: orphaned calibration hammers stalled verification

The first combined verification of the T048 merge failed only in
`TestCorrectionRunsNewTaskWithoutRepeatingCompletedWork`
(inputwait_test.go:520): the first "Waiting for changed requirements" event
never arrived inside the 5 second `waitEvent` budget. `internal/ui` passed.
The failure repeated in one local full-package run and never in isolation
(`-count=3` passes), so it depended on load, not on the change: the engine
imports `internal/ui` for data types only, and `fitBoard` runs only in the
TUI model.

A live capture through sqlite3 on the fixture's running `state.db` showed the
healthy path reaches that event in about one second, leaving roughly 5x
headroom. The real stall was environmental: two orphaned
`/tmp/gt052/repro.sh` processes from the T052 calibration session (PIDs
1282166 and 1282168, started around 12:02, parented to init). Their hammer
subshells rename payload files in a loop that stops only when the parent
touches a stop file after 30 `git add -A` rounds. The scratch tree held 2.9
million files and 19 GB, so every round ran slower than the last and the
hammers never stopped. The rename and fsync storm (the engine store commits
with `synchronous=FULL`) pushed the fixture past its deadline and had filled
the root disk to 94 percent, 14 GB free.

Remediation: create the scripts' own stop files, terminate both parents and
their children, keep `repro.sh` and its logs under
`/tmp/repair-t048-gt052-keep/`, and remove the 19 GB tree. The root disk
returned to 84 percent used, 32 GB free. `make test` then passed
(`internal/looper` 174 s against 268 to 306 s under the storm), `make race`
passed, and `git diff --check` stayed clean. A scratch model on the merged
tree renders 12 lines at 30x12 in both animation modes and 14 lines at
30x14. The T052-era one-time race-suite blip in T054 plausibly shares this
cause; the evidence belongs there.


## Import analysis activity evidence (T051), 2026-11-04

A long import analysis showed the board's "Planning" status with no agent
evidence, unlike ordinary planning. Cause: analyzeImport called the review
agent directly, so no activity fields, stream path, or heartbeats existed
while it blocked the loop.

- runImportAnalysis now wraps the synchronous analysis with the same plumbing
  as runPlanner: planning activity state, agent identity, the
  import-analysis stream path, readable action detail through the shared
  planner activity reader, a per-second view refresh, and controller
  heartbeats (30-second production cadence). The invocation keeps the normal
  review contract: no planning JSON schema and no planning tool restriction.
- A retry writes events-01.jsonl; newestAgentLog follows the newest stream
  and resets the reader, so evidence survives transient-failure retries.
- plannerLog accepts import-analysis-* runtime directories, so the dashboard
  [l] shortcut opens the analysis stream; the imports/ capture directory
  stays rejected.
- Coverage: TestImportAnalysisPublishesActivityEvidence observes view state,
  agent, stream path, action detail, last-output age, and a heartbeat while
  a gated analysis agent is still running, then verifies cleared fields, the
  normal invocation contract, and journaled import-activity events. Both new
  behavioral tests fail on the pre-fix source and pass after it.

## Diagnosis consultation activity evidence (T055), 2026-11-04

Same class as T051: the repair diagnosis and the run-recovery consultation
called `op.agent.Run` directly on the owner goroutine, so while they ran the
loop published no worker activity and no heartbeats. A long consultation was
indistinguishable from a hang.

- `runConsultation` (internal/looper/consultation_activity.go) holds the shared
  plumbing that `runImportAnalysis` used to hold inline: activity fields on the
  published view, agent identity, the newest agent stream through
  `newestAgentLog` (a retry switches the reader to the fresh stream), readable
  action detail, per-second view refresh, and controller heartbeats at the
  30-second planner cadence. `runImportAnalysis` now delegates to it, so
  planning, import analysis, review, and both consultations share one
  presentation contract.
- The consultation blocks the loop, so its heartbeat tick also calls
  `pollWorkerActivity`: worker evidence for parallel attempts keeps publishing
  while a mid-repair diagnosis runs instead of going silent.
- Both call sites keep their normal agent contracts (`op.agent.Run`, progress
  nil): no planning schema, no tool restriction. The gated tests assert the
  invocation arguments carry no `--tools` or `--json-schema`.
- Event kinds: `diagnosis-activity` (start plus streamed actions),
  `diagnosis-heartbeat`, `run-recovery-activity`, `run-recovery-heartbeat`. The
  existing `diagnosis` event stays exactly one per successful consultation, so
  the runtime fixture's count assertion is unchanged. Opening and heartbeat
  events carry `session` and `log` in `data`.
- The published view state is `diagnosing` for a repair diagnosis and
  `recovering` for a run-recovery consultation. The dashboard maps them to a
  DIAGNOSING and a RUN RECOVERY operation label, a board note naming each
  consultation, and output age; the header and overview now report output age
  for every streaming state, not only planning, so review gains the same line.
- `plannerLog` opens a diagnosis stream inside its attempt directory
  (`task-<16 hex>/diagnose-*/events-*.jsonl`) and the run-repair stream at the
  runtime root. The attempt-name check keeps arbitrary nested paths rejected.
- The consultation republishes with `drainingNow()`, so a drain request that
  arrives before a repair stays visible instead of the view flipping back to
  RUNNING for the consultation's duration.
- Coverage: TestDiagnosePublishesActivityEvidence,
  TestDiagnoseKeepsPublishingWorkerEvidence (parallel worker stream journaled
  while the consultation is still gated), TestConsultRunRepairPublishes-
  ActivityEvidence, TestDashboardReadsConsultationLogs, and
  TestBoardNamesDiagnosisConsultation. All five fail on the pre-fix source and
  pass after it. The diagnosis fixture attempt now uses a production-shaped
  `task-<16 hex>` identifier so its records sit where the dashboard expects.

Validation: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks), `make race` (race suite plus 57 race
fixtures), focused `-race -count=2` runs of the new tests, and
`git diff --check` all pass. No installation or publication.

## Self-run completion 2026-11-04

Session run-1b3e9cd8d1600be9 ended `no_runnable_tasks` (exit 2) after the
final goal review found no new defects. Published tree bb33ed5 landed on
main as e31c13f; `git diff bb33ed5` is empty, so a future run start accepts
the branch. 38/55 tasks done, 17 blocked on owner or Stage 2 decisions.

Follow-ups outside the backlog:

- The nil-plan controller panics (sessions run-3a03, run-4b9d) are fixed
  in-tree by the run: guards at every `State.Plan` reader plus
  `nil_plan_test.go`. The interim binary fix I installed locally
  (`/tmp/looper-fix-build`) is superseded; the installed binary should be
  rebuilt from e31c13f before the next run.
- Two findings from operating the run are not yet tracked: installer test
  fixtures must not write to the real user prefix (a worker's install test
  silently replaced the binary with 0.8.3 mid-run), and an external
  to-do.json edit that arrives during a check kills the session where a
  pause-and-hold would retain it. Added as T056 and T057.
- T034 and T036 keep verified fixes stranded in retained worktrees behind
  NOTES.md merge conflicts; they gate T042 (Stage 2 scheduling).

## Add-plan spaces, 2026-11-04 (T034 redo)

The earlier T034 fix was stranded in a retained worktree behind a NOTES.md
merge conflict; this session reimplements it on the current baseline
(ab5cebc).

- Defect confirmed against the pinned Bubble Tea v1.1.0: `detectOneRune`
  in key.go retypes a single `' '` rune from `KeyRunes` to `KeySpace`, so
  the add-plan dialog's `msg.Type == tea.KeyRunes` branch dropped every
  space. The path arrived as `docs/roadmapv2.md` instead of
  `docs/road map v2.md`.
- Fix: a `tea.KeySpace` case in `dialogKeys` appends one space to
  `planPath`. It is the only free-text input in internal/ui, so no sibling
  site needed the same change.
- Submission still trims surrounding whitespace (`strings.TrimSpace`) and
  submits paths with interior spaces unchanged.
- Coverage: `TestAddPlanPathAcceptsSpaces` types a path with two spaces as
  the terminal delivers it (KeyRunes for letters, KeySpace for spaces) and
  asserts both the field value and the path handed to `Controls.AddPlan`.
  It fails on the pre-fix source and passes after it.

Validation: `make test` (Go suite, vet, installer, build stamp, 57 runtime
fixtures, package smoke, skill checks), `make race` (race suite plus 57 race
fixtures), and `git diff --check` pass. No installation or publication.

## T036 shell option and array guards, 2026-11-04

Two `set -u` defect classes from the e2e bug review are fixed in the
packaging shell scripts.

- `install.sh` and `uninstall.sh` read `$2` for `--prefix`, `--bin-dir`,
  `--skills-dir`, and `--codex-home` without an argument check. A value
  option placed last crashed with `$2: unbound variable` (reproduced on
  the local bash 5.2 before the fix). Both scripts now use a
  `require_value "$1" "${2:-}"` helper modeled on `release.sh`, printing
  the error and usage and exiting 1. An explicitly empty value
  (`--prefix ""`) is now also rejected instead of silently ignored.
- Empty-array expansions break under `set -u` before bash 4.4, including
  the stock macOS bash 3.2. `scripts/install-latest.sh` expanded
  `"${install_args[@]}"`, which is empty after `--with-skills` with no
  value option; `release.sh` expanded `"${VERSION_FILES[@]}"` in three
  places, empty without `--version-file`. All four sites now use the
  `${arr[@]+"${arr[@]}"}` guard. The two count-guarded sites keep their
  count checks for control flow; the guard makes old-bash safety
  independent of them.

Checks added:

- `scripts/package-smoke.sh` runs every value option of all four scripts
  without a value and requires a nonzero exit plus an error naming the
  option and its missing value. It also asserts by source check that no
  `install_args` or `VERSION_FILES` expansion lacks the empty-array
  guard. Both checks were verified to reject the pre-fix scripts.
- `scripts/install-latest-test.py` adds the previously uncovered
  `--with-skills`-only invocation, where the guarded expansion passes
  zero arguments, and a `--bin-dir` missing-value failure.

Verification beyond `make test` (which passes, 57 runtime fixtures):
three full `release.sh` runs in a scratch Git fixture with a local bare
origin exercised non-empty, empty, and space-containing `--version-file`
values through preflight, version update, commit, tag, and push. The
guarded expansion preserves element boundaries, including spaces and an
empty element. The empty skill-receipt path in install.sh was checked
for the same unbound-variable class; `read` assigns the empty string at
EOF, so it is not a defect. Scratch fixture cleanup is registered in the
operation cleanup file; no repo branches, tags, or pushes were made.

## Installer fixtures stay out of the real user prefix, 2026-11-04 (T056)

Incident: during the 2026-11-04 self-run (session run-1b3e9cd8), a
worker's installer check replaced `/home/user/.local/bin/looper` with a
0.8.3 build at 03:56Z. A bare `install-latest.sh` or `install.sh` run
with no location options installs into `~/.local/bin` and `~/.codex`,
and no test fixture bound those defaults away from the operator's home.

Change, two layers so either one alone contains an installer run:

- `install.sh` and `uninstall.sh` honor `LOOPER_USER_PREFIX` as the
  default prefix instead of `~/.local`. Precedence is unchanged in shape:
  an explicit `--prefix` wins, then `PREFIX`, then `LOOPER_USER_PREFIX`,
  then `~/.local`. A prefix that differs from `~/.local` selects prefix
  mode, so skills land under `$LOOPER_USER_PREFIX/share/looper/skills`
  and nothing derives from `$HOME` unless `--codex-home` says so.
  `scripts/install-latest.sh` documents the variable; its inner
  `install.sh` inherits the environment unchanged. README documents it.
- Every fixture that runs an installer now binds a sandbox: `HOME` and
  `LOOPER_USER_PREFIX` point into the fixture's temporary root, and
  inherited `PREFIX`/`CODEX_HOME` are dropped. `scripts/install-latest-test.py`,
  `scripts/skill-install-test.py`, and the runtime installed-binary
  fixture build that environment in one place and assert the sandbox
  `HOME` never grows `.local` or `.codex` after any invocation;
  `scripts/package-smoke.sh` exports the same binding for the whole
  script. The env builders assert the bound paths sit inside the
  sandbox, so a future edit cannot silently hand the operator's home
  back to a child installer.

New acceptance coverage, each verified to fail against the pre-fix
installer (mutation pass: reverting the one `PREFIX=` line made all
three fail, restoring it made them pass):

- `test_default_locations_stay_in_bound_prefix` (skill-install-test):
  a no-options `install.sh`/`uninstall.sh` run lands entirely inside the
  bound prefix and leaves the sandbox `HOME` empty.
- `test_real_installer_stays_in_bound_prefix` (install-latest-test): a
  release-shaped archive with the real `install.sh`, a stub binary, and
  the real skills installs only under the bound prefix through the full
  download-and-install path (fake curl, no network).
- `scripts/package-smoke.sh` runs the brew-layout installer with no
  options and asserts bin and skills appear under `LOOPER_USER_PREFIX`
  while `$HOME/.local` and `$HOME/.codex` stay absent, then removes
  them with a no-options uninstall. The mutated run showed the layered
  containment: without prefix support the install fell back to the
  sandbox `HOME`, still outside the operator's prefix.

Validation: bash syntax checks, `scripts/install-latest-test.py` and
`scripts/skill-install-test.py` (10 cases each), `scripts/package-smoke.sh`,
the installed-binary runtime fixture, the full `make test`, `make race`,
and `git diff --check` pass. Existing ignore rules cover `/build/` and
the fixtures' temporary directories; no new generated output.

## Held backlog import at check boundaries, 2026-11-04 (T057)

Incident: during the 2026-11-04 self-run, an external to-do.json edit (a T048
add) landed while T038's check was in flight. The publication guard ended the
session with "the backlog changed outside Looper before integration" and the
session had to be archived by hand.

Change: the controller now holds the run instead of exiting.

- The run loop compares the task-file digest with the accepted export hash at
  every boundary while work is in flight. A mismatch enters a backlog hold:
  one `waiting` event ("Dispatch is paused; the edit imports when active work
  reaches a boundary"), no new dispatch, and no new check preparation. This
  mirrors the input wait for invalid task files, which holds the loop for a
  corrected edit.
- Finished check results consumed during the hold requeue as ready attempts
  instead of publishing or repairing; finished worker reports are buffered
  rather than applied, because `applyResult` would export over the edit and
  hit the export guard. Already-running repairs and checks are not cancelled.
- At the first boundary with nothing in flight, `refreshHeld` imports the
  edit: new baseline commit, accepted backlog, export hash, and reviewed tip;
  project files, branch, and head must still match, or the existing
  "cannot change the project baseline" refusal applies. The seed commit
  descends from the current tip, not the project head, so retained result
  commits merge with the new baseline instead of dying on unrelated
  histories (a project without commits would otherwise grow a second root).
  The live plan is kept with a cleared signature, the T049/T050 convention,
  because queued work still reads it and planning passes only run at idle.
  Buffered worker reports then replay against the imported baseline and the
  requeued attempts re-prepare, re-verify, and publish.
- An invalid edit during the hold waits for correction through the existing
  input-wait plumbing (`waitForInput`, poll-gated, once-per-problem
  diagnostics); `--once` runs keep the finite-run policy and fail.
- `publish()` returns the same message as a typed sentinel, `errBacklogChanged`.
  The loop uses it as a backstop for an edit that lands inside one iteration,
  after the boundary check: the verified result requeues and the hold follows.
  Startup keeps its fatal behavior (the pre-publication digest check there
  fires first with its own message).
- Known limits, unchanged by design: an edit that changes a retained task's
  contract still fails at the existing `contract()` guard; an edit that also
  changes project files, the branch, or the head keeps the baseline refusal;
  a session cancelled mid-hold leaves the changed file beside the old export
  hash, so the next startup still asks for the saved contract until the
  recovery work (the T046/T047 family) lands.

Coverage, each behavioral test verified to fail on a mutated source with the
hold disabled:

- `TestBacklogEditDuringCheckHoldsAndImports`: the incident scenario. A
  gated verify command holds the check open while the test edits the task
  file; the run survives, reports the hold, imports the edit, re-verifies
  exactly twice, integrates T1, and preserves the added tasks in the export.
- `TestBacklogEditDuringWorkerBuffersResult`: an edit while only a worker
  runs; the report is buffered, replays once after the import, and the
  worker never repeats.
- `TestBacklogHoldWaitsForCorrectedEdit`: a malformed edit during the hold
  keeps the run alive on the input wait, then the corrected edit imports.
- `TestPublishReportsBacklogChangeSentinel`: the typed sentinel and its
  stable message.
- `TestRefreshHeldCarriesRetainedVerifiedWork`: the idle refresh still
  refuses retained work, the held refresh imports it, moves the baseline,
  keeps the live plan with a cleared signature, and refuses changed project
  files.

Validation: `go test ./...`, `make test` (57 runtime fixtures, package smoke,
skill checks), `make race` (race suite plus 57 race fixtures), a doubled
`-race -count=2` run of the new tests, and `git diff --check` all pass. No
installation or publication.


## Delta review assessment, 2026-11-04

Reviewed `/notes/looper-delta-review-pass2-2026-11-04.md` against commit
`3e52b5e` and the current working tree. The nil-plan stall is supported
by source inspection. Its proposed replanning guard still excludes drain
and pending review. The zero-value plan alternative can skip verification
when no explicit command is configured.

Two findings need contract evidence before backlog entry: receipt-less
skill preservation is documented and tested; import recovery rereads
sources only before acceptance. Accepted imports use captured artifacts.
The report lists nine distinct real findings but claims ten.

Six focused Go tests and ten installer ownership tests pass. No product
or backlog changes. Detailed evidence and open questions:
`/notes/looper-delta-review-pass2-assessment-2026-11-04.md`.


## Corrected delta fix plan, 2026-11-04

Updated `/notes/looper-delta-review-pass2-2026-11-04.md` after assessment.
The plan covers seven defect candidates. Import capture before acceptance
and legacy skill migration remain contract questions. The count now matches
the visible table; the original machine total still needs reconciliation.

Nil-plan recovery now specifies drain with retained results, due review
before planning, validated verification commands, and restart coverage.
The plan removes the zero-value plan workaround. Other steps cover result
parsing, shared agent defaults, synchronized stop ownership, merge errors,
shallow build stamps, and adapter documentation. Final implementation
checks are `make test`, `make race`, and `git diff --check`.
No product, backlog, runtime, or installation changes in this turn.


## Delta task batch prepared, 2026-11-04

Prepared seven self-contained tasks, T058 through T064, from the corrected
pass-2 report. The machine output has thirteen confirmed records: merging
the two duplicate pairs, excluding two existing working-tree fixes, and
separating two contract questions leaves seven defect tasks. Existing
completed tasks cover earlier fixes, not these follow-up regressions.

Batch: `/notes/looper-delta-review-pass2-tasks-2026-11-04.json`.
The requested `looper add-task <batch> --json` fails because no controller
owns the repository. T057 retains a verification/publication result.
The CLI requires an active controller and has no offline add path.
Asked whether to resume before submitting; resuming can publish retained
work and dispatch pending tasks. The backlog remains unchanged.


## Nil-plan retained-work recovery, P2-001, 2026-11-04

Source: delta review pass 2, finding 1 (`run.go` livelock). T050 stopped the
panics but a ready attempt with `State.Plan == nil` still wedged the loop
forever: `busy` counted `pending`, `e.plan()` only ran under `if !busy`, and
the drain exit sat behind the same guard, so `looper stop` was ignored too.

- The run loop now splits "live" work (running workers plus in-flight checks)
  from retained ready work. Live work with a nil plan still defers and reports
  once; recovery must not change shared state under a live worker or check.
- New recovery transition, run after live work finishes when retained ready
  work remains and the plan is nil. During drain it saves the unverified
  results and exits with a retained-work event that names their count and the
  runtime directory; the stop request is consumed only after the save
  succeeds (`drainExit`, shared with the idle drain). Outside drain it
  completes any review that `reviewDue()` reports — explicit `ReviewPending`
  or counter-overdue — and then rebuilds the plan before any retained result
  is checked or repaired.
- Planning and review failures return an actionable error naming the retained
  count and directory (`retainedRecoveryError`) instead of resuming the
  deferral loop. No zero-value plan is substituted: the existing
  `Plan.Validate` still rejects an empty verification command, and setup and
  verification keep the plan's values unless configuration supplies them.
- A held backlog edit still imports first; the recovery transition is
  skipped while the hold is set, so an external task-file edit keeps its
  existing boundary.

Tests. `TestRunWithNilPlanDefersWork` asserted the steady-state wedge (plan
stays nil, zero checks, statuses unchanged); it is replaced by recovery
coverage. New fixtures seed a real controller with one finished-but-unverified
attempt, a nil plan, and a successor task behind it:

- `TestNilPlanRetainedWorkRecovers`: the plan is rebuilt, the retained result
  is verified (`checks` records a pass for the attempt), the successor runs,
  and the project completes. Exactly one worker runs — the retained result is
  never reimplemented. The planner-selected verification command runs with no
  configuration override, proven by the command writing a marker no default
  would produce, and the rebuilt plan keeps that command.
- `TestNilPlanPlanningFailureRetainsWork`: an empty planned verification
  command fails the run with code 1 and an error naming the retained count,
  the runtime directory, and the validation cause; the result commit and
  `doing` status survive and no worker dispatches.
- `TestNilPlanRecoverySurvivesCancellationAndRestart`: cancelling inside the
  recovery planning pass exits 130 with the result retained; a restart then
  verifies it and completes without repeating implementation.
- `TestStartupDrainWithRetainedNilPlanWork`: a stop request that meets the
  retained state drains without planning, checking, or dispatching, names the
  retained work in its stop event, consumes the request after saving, and a
  resume verifies the retained result.
- `TestDrainDuringNilPlanRecovery`: a request written while the recovery
  planning agent runs is honored at the next boundary; the retained result
  still verifies, queued work does not dispatch, and the run drains.
- `TestNilPlanRecoveryRunsDueReviewBeforePlanning`: explicit pending review
  and counter-overdue review both precede the plan event; an undue review
  does not.
- `TestNilPlanReviewFailureRetainsWork`: an invalid review report fails the
  run with the same actionable retained-work error and no verification.

`TestNilPlanDefersDispatchSites` is unchanged and still pins the T050 guards
on `compatible`, `launch`, `start`, and `repair`.

Validation. Focused lifecycle, nil-plan, and review-recovery tests pass, the
full `internal/looper` suite passes, and `make test` passes with all 57
runtime fixtures, static analysis, installer checks, build stamp checks,
package smoke, and skill checks. `make race` passes with the full race suite
and all 57 race fixtures. `go test ./...`, `go vet ./...`, a focused
`-race` run of the new and neighbouring tests on the final tree, and
`git diff --check` all pass. Test runs used a private `TMPDIR` under
`/dev/shm`, which also keeps installer fixtures away from the real user
prefix. No installation, publication, backlog edit, or controller restart.


## Claude result envelopes, P2-002, 2026-11-04

Source: delta review pass 2, finding 2 (`agent.go` truncation marker). A
single Claude result line larger than the 64 MiB log limit is discarded by
tail retention in `readAgentLog`. The retained stream is then just the
`looper.log_truncated` marker, which is one valid JSON object. The Claude
fallback kept `raw` as the whole retained log when the wrapper scan found no
envelope, so `extractObject` unmarshalled the marker and `run()` returned it
as a successful result. Schema-less Claude consultations with a huge final
result event received the marker object as a fabricated success.

- The Claude branch now requires a complete envelope before extracting any
  payload. No line carrying `result` or `structured_output` survives, or the
  `result` value is not usable text, and the run returns `AgentError` kind
  `invalid_result`. The early return precedes `atomicWrite`, so no success
  `result.json` is written.
- Valid Claude text and structured results are preserved, including fenced
  JSON inside a prose result string. Codex keeps its independent
  `--output-last-message` result file and zcode keeps its `type:"result"`
  response contract; those branches are unchanged.
- Regression coverage: the oversized single result line (reproduced failing
  before the fix; asserts only the marker remains and no `result.json`
  exists), missing envelopes, null structured output, non-string and empty
  result values, an error envelope staying an execution failure, complete
  text and structured envelopes applying with their success artifact, and a
  small final envelope retained after 100 MiB of preceding log.

Validation. Focused agent tests pass before and after (`TestClaude*`,
`TestReadAgentLog`, `TestOversized*`, `TestCompletedCodex*`, zcode and
worker-stream tests). The new rejection tests fail against the previous
behavior and pass after the fix. `make test` passes with all 57 runtime
fixtures, static analysis, installer, build stamp, package smoke, and skill
checks. `make race` passes with the full race suite and all 57 race
fixtures. `git diff --check` passes. No installation, publication, backlog
edit, or controller restart.


## Shared agent default in settings paths, P2-003, 2026-11-04

Source: delta review pass 2, finding 3 (`settings.go:170,630`). Parse,
help, and the no-profile notice already used `defaultAgent` (claude), but
the settings form and live application still defaulted a missing agent to a
literal codex. A fresh `looper config` opened the editor prefilled codex,
so saving any change pinned `agent=codex` without an explicit choice, and
a live request clearing the agent reset the run to codex.

- `settingsFromProfile` uses `orDefault(p.Agent, defaultAgent)` for both
  the nil profile and the absent agent field. The offline editor, the
  online editor, and the dashboard settings form all prefill through this
  one path.
- `applyLiveSettings` resolves an empty saved agent with
  `orDefault(p.Agent, defaultAgent)`. Explicit saved agents, the
  `--interleave` codex review preset, and flag or environment authority are
  unchanged.
- Regression coverage: missing and partial profiles, every explicit agent
  selection, a fresh form that changes only parallel sessions (pins
  `defaultAgent`), profile save and reload, protocol reset returning to
  the default after restart, a live edit clearing the agent value
  (applies `defaultAgent`, keeps the profile field empty), and environment
  plus flag sources staying authoritative over both a concrete and a
  cleared value. All five new tests fail against the previous behavior.

Validation. Focused settings, profile, and parse tests pass. `make test`
passes with all 57 runtime fixtures, static analysis, installer, build
stamp, package smoke, and skill checks. `make race` passes with the full
race suite and all 57 race fixtures. `git diff --check` passes. No
installation, publication, backlog edit, or controller restart. T011 stays
blocked on its separate first-run form work.


## Alpha blocked-run diagnosis, 2026-11-04

Evidence: /notes/alpha-blocked-diagnosis-2026-11-04.md. Observed session
`run-0f73aedc7f17d956` at 22:33:54–22:34:14 UTC. Both matching views show
55/64 done, nine blocked, zero ready or active, cursor 501754. The installed
CLI is dev.12; the controller retains a modified dev.11 build.

The missing local context error at event 501722 recovers through a fresh
review, accepted at 501754. Its deletion cause remains unknown. No current
controller stall is established. T064 has no attempts and waits for the
same design review it is meant to run; propose an actionable prerequisite
and scope, preserving T063 human listening. Other holds require hardware,
owner choices, or publication access. T021 already records owner approval;
older blocker prose and T018's package hash need handoff reconciliation.
No project, runtime, code, installation, or backlog changes.


## ALPHA device feedback work, 2026-11-04

Owner requests sustained profiling plus shader options, customizable controls,
D-pad Up hard drop, and an immediate portrait change. Submitted approved scope
to the active ALPHA controller through add-plan, request
`import-7e6a683d757e4005`. The active run and unrelated dirty backlog remain.
Independent baseline work uses detached worktree
`/tmp/alpha-perf-20261104` at integrated tip `d7d2783`. Findings and raw
evidence paths: /notes/alpha-device-performance-2026-11-04.md.

Confirmed source paths: high scores call fsync synchronously for every record
increment; orientation is explicitly next-launch-only. Initial baseline
CTest suites pass. Repeated timing, simulated slow-save latency, bounded
CPU contention, and a sustained input session are in progress. Actual
device and firmware details are requested; no physical-device cause is claimed.


## ALPHA scope correction and reproduced save stalls, 2026-11-04

Owner confirms RG503, latest package, random slowdowns after smooth startup,
and withdraws shaders. Removed unstarted T069 and its incoming dependencies
from T018/T070; removed shader handoff text in T071. Preserved active T065
and all unrelated work. Schema and dependency graph validate; original
backlog retained in /tmp/alpha-diagnose-20261104/. The scope clarification
and evidence are queued through import-2df710b4468ab6ac.

Three 45-second injected slow-save runs show p99 60.105–61.261 ms, with
164–165 frames over 25 ms each and flat resident memory. Each highscore
fsync is delayed 25 ms. Six valid normal keyboard/controller samples stay
near p99 17.7 ms with no frames above 25 ms. Memcheck reports zero errors
and no lost bytes. Source supports a startup-smooth explanation: writes
begin only after beating the saved record. Physical RG503 cause remains
unverified. Existing-record control and ten-minute soak remain running.
Evidence: /notes/alpha-device-performance-2026-11-04.md.


## Looper retained-work diagnosis, 2026-11-05

Evidence: /notes/looper-retained-work-diagnosis-2026-11-05.md. Observations
at 00:56:04–00:56:25 UTC show no controller, 44/66 done, 16 blocked,
five todo, and P2-003 retained in verifying. Installed CLI: dev.12,
3e52b5e. Session run-d370e2ee3918c78e ended at event 2578 on November 4,
22:47:48 UTC. P2-003 passed its recorded check, but a local NOTES.md edit
prevented publication. Accepted tree: cfaa3ddfd78c8f4bbbe952d595384b4c8e50b6a8.
The verified candidate and publication journal survive. No worker stall or
new code defect is established. Preserve local edits, reconcile against the
accepted tree, then resume only when authorized. Git HEAD is older than
accepted work. No restart, backlog edit, code change, or installation.


## Retained P2-003 recovery, 2026-11-05

Owner authorized recovery. Saved all 21 modified or untracked files, the
Git index, the task file, and the original notes under
/home/user/looper-recovery-20261105-0059/. Restored only NOTES.md to the
accepted tree and resumed with a pending drain request. P2-003 integrates
without another worker or check; the publication journal clears and the
integration count advances from 17 to 18. The controller drains cleanly.
Merged both appended notes sections without dropping either. Normal
resumption follows after focused validation. Future observer notes belong
under /notes/ while the controller works, to avoid another project conflict.


## Held-backlog stop precedence, T066, 2026-11-05

Source: live reproduction at 3c2b00b in `/tmp/mr-live/projD` (scratch project,
stub agent, gated verify). An invalid to-do.json edit landed during a gated
check; `looper stop` answered "Stop requested. Active work will drain." After
the check and worker finished, the controller stayed alive in the "Task file
input needs correction" wait and never drained. Only SIGINT ended it, and
`runtime/stop` survived, which a later start would consume as a no-op drain
(the P2-004 class).

Cause: the hold branch in `Run` ran before both drain exits. `refreshHeld`
returned the invalid-input error, the branch entered `waitForInput`, and the
`!backlogHold` guard on the idle drain kept the drain exit unreachable while
the hold persisted. The idle input wait has the opposite order: its drain
check runs before `refreshIdle`, so a stop ends that wait.

Change (`internal/looper/run.go`): inside the hold branch, a drain request now
outranks the correction wait. When `refreshHeld` classifies the edit as
invalid input and the stop file exists, the loop calls `drainExit` at that
first boundary after active work finishes. The stop event names the retained
result count and the runtime directory; `drainExit` consumes the stop file
only after the state saves. Valid edits keep their existing behavior: they
import first, the requeued and buffered results continue, and the drain
completes when that work finishes. Work retention, the buffered results, and
the correction wait itself are unchanged.

Coverage (`internal/looper/backlog_hold_test.go`), both verified to fail on
the pre-fix source:

- `TestBacklogHoldStopDuringActiveWorkDrainsAtBoundary`: the reported ordering.
  The stop file lands while the gated check runs; after the gate releases, the
  run drains with code 0 instead of entering the correction wait.
- `TestBacklogHoldStopDuringCorrectionWaitDrains`: the stop lands after the
  correction diagnostic; the wait ends in a drain, mirroring the idle input
  wait.
- Shared assertions pin the unchanged parts: the stop file is consumed, one
  stop event names the retained work, the interrupted check stays a ready
  result with its commit, and the invalid bytes stay on disk.

Live verification with the built binary, same harness shape as the report:
the fixed controller drained immediately after the gate released, the stop
file was consumed, and the stop event named the retained result. The pre-fix
binary reproduced the defect in the same harness: it stayed alive for 105
seconds in the correction wait with the stop file present, and only SIGINT
ended it. Scratch projects, stub agent, and temporary binaries were removed
afterwards.

Validation: `go test ./...`, `go vet ./...`, `make test` (57 runtime
fixtures, installer, build stamp, package smoke, skill checks), `make race`
(full race suite plus 57 race fixtures), a doubled `-race -count=2` run of the
new tests, and `git diff --check` all pass. No installation or publication.

Known limit: a drain during the correction wait leaves the edited task file
beside the old export hash with retained work, so the next startup still asks
for the saved contract until T058's startup import lands. That is the same
family a cancelled mid-hold session already produces; the evidence is
recorded against T058.

## Scoped stop requests, P2-004, 2026-11-05

Source: delta review pass 2, finding 4 (`engine.go:129`). `looper stop`
wrote `runtime/stop` whenever `state.db` existed, without checking that a
controller owns the repository. The next start consumed that stale request
and exited as a no-op drain, so scripts pairing stop with start silently ran
no work.

Drain requests now bind to their owner, and publication synchronizes with
startup and shutdown through the repository lock:

- A request is JSON: `{"version":1,"session":...,"pid":...,"identity":...}`.
  `looper stop` probes the repository lock first. Without an owner it writes
  nothing, keeps any existing request untouched, reports that nothing was
  stopped, and exits 1. With an owner it scopes the request to the session in
  controller.json; if that controller exits while the request is written, the
  message says so instead of promising a drain.
- The SIGTERM handler scopes its request to the controller session once
  controller metadata names this process, or to the process identity (PID
  plus the /proc start field where available) while startup has not
  published a session yet. The T028 behavior is preserved: a request written
  before or during startup drains that controller at its first boundary.
- The run loop, `drainingNow`, and the dashboard drain buttons all evaluate
  the scoped request. A request for another session or process never drains
  this controller.
- At startup, under the lock, `sweepStopRequests` discards requests no live
  controller can answer, with a `recovery` event naming the discarded owner.
  At shutdown, still under the lock, `releaseStopRequests` removes requests
  that target the exiting controller; one arriving after the final boundary
  can no longer be honored and must not drain the next run.
- Compatibility for unscoped legacy files (including `drain\n`, empty files,
  and requests from older binaries): a controller honors one only when its
  modification time is at or after this process's start, stamped at package
  initialization. A request that predates the controller was left for a
  controller that is already gone. This keeps legitimate startup requests
  from old versions while a stale legacy file cannot drain a future run.

Coverage, each verified to fail on a mutated source: the no-owner gate
(mutations restoring the unconditional write), the startup sweep (sweep
disabled), the complete pre-fix behavior (a stop without an owner drains the
next run with reason `drained`), and the legacy age rule (unscoped requests
adopted regardless of age). New tests cover stop without an owner followed
by a normal start, stop bound to a live controller, stale session, process,
wrong-identity, and backdated legacy requests swept at startup, scoped
startup drains with resume, SIGTERM before engine creation, and shutdown
releasing its own pending requests. Existing startup-drain, retained-work,
nil-plan, backlog-hold, and cleanup-failure tests keep their coverage; the
legacy-format startup writes now exercise the age rule.

A new runtime fixture drives the real binary: after a finished `--once` run,
`looper stop` exits 1 with no request on disk, and a follow-up run with new
work completes instead of draining. A SIGTERM aimed at the short-lived
`looper start` parent no longer drains the detached daemon: the parent's
request is scoped to the parent process, which matches the documented design
that the daemon outlives its launcher. The daemon drains on SIGTERM it
receives itself.

Validation: `go test ./...`, `go vet ./...`, a doubled `-race -count=2` run
of the new and neighbouring tests, `make test`, and `make race` pass, each
with all 58 runtime fixtures in the fixture runs. `git diff --check` passes.
One `make race` attempt failed in `internal/ui` under load and did not
reproduce in three full reruns or `-count=5`; this change does not touch
that package, whose load-sensitivity is documented above. No installation,
publication, backlog edit, or controller restart.

## Merge failure classification, 2026-11-05 (P2-005)

Source: delta review pass 2, finding 6. Repair, reopen reattachment, and
prepare labeled every retained-work merge error a content conflict, so a
timeout kill, a disk failure, or a missing object produced a blocker that
sent the operator to resolve conflicts that did not exist.

- `Repository.Merge` now returns a `MergeError` that keeps the original
  error and records evidence read from the merge worktree: the paths its
  index still holds unmerged, and whether that query itself succeeded. Only
  unmerged index entries identify a content conflict. A failed evidence
  query leaves the conflict status unknown instead of asserting either way.
- `mergeFailureFeedback` renders the three outcomes. A verified conflict
  keeps the conflict wording and names its unmerged paths. A verified
  conflict-free failure names the merge operation, states that no unmerged
  paths exist, and says conflict resolution is not required. An unchecked
  failure says the repository could not be checked. All three keep the
  original Git error verbatim. The underlying error and the retained work
  stay preserved in every case.
- The three merge call sites (prepare, repair, reopen reattachment) share
  the classification. The run-loop defer event for a prepare failure that
  waits on the integrating chain no longer says the task "conflicts"; the
  message now names the wait, because a failed merge is not always a
  conflict.
- Coverage: repository-level classification over a real content conflict, a
  missing-object failure, and a killed invocation; retained repair and
  reopen paths under an injected non-conflict merge failure (a git PATH shim
  fails only the merge subcommand with a storage error); prepare feedback
  for a real conflict and a missing-object failure; and a full run whose
  reopened attempt hits the injected failure. The retained-path tests assert
  the held attempt keeps its result commit, worktree, base, and check
  feedback, saves the classified feedback, starts no worker, and emits no
  start event. Each new test was verified to fail on source mutated back to
  the single unconditional conflict label, while the pre-existing conflict
  tests keep passing under that mutation.

Validation: focused Git and retained-merge tests, `go test ./...`,
`go vet ./...`, `make test` (58 runtime fixtures), `make race` (58 runtime
fixtures), and `git diff --check` pass. No installation, publication,
backlog edit, or controller restart.

## Shallow-clone development stamps, 2026-11-05 (P2-006)

Source: delta review pass 2, finding 7. The development stamp treated the
last `VERSION` change as its release boundary. A depth-one clone grafts
HEAD as a root commit, so HEAD seems to add `VERSION` and the script
stamped a later development build with the plain release version.

- `build-ldflags.sh` now verifies the boundary before trusting it. A
  boundary commit counts only when its parent is present. In a shallow
  repository the grafted boundary has no parent, so every file it holds
  appears added and the boundary is unverifiable.
- With an established boundary the behavior is unchanged: the bump commit
  reports the plain version and later commits report
  `<next patch>-dev.<count>`. The count is exact whenever the boundary has
  its parent, because a shallow window holds a contiguous history.
- Without an established boundary in a shallow repository, the build
  stamps `<next patch>-dev.g<abbreviated HEAD>`. It identifies the
  revision and invents no commit distance. A depth-one checkout of the
  bump commit itself takes the same fallback: it cannot prove HEAD is the
  boundary. The format is documented in `docs/release.md`.
- Explicit version overrides, the revision and modified fields, and
  source archives (revision `unknown`, plain version) keep their existing
  behavior.

Coverage: a full clone and a depth-one clone of the same post-release
revision, where the shallow build must not claim the plain version; a
depth-one checkout of the bump commit; a depth-two window that still
grafts the bump beside a depth-three window that counts exactly; explicit
overrides in full and shallow clones; modified trees in both; and the
source archive. The new shallow assertions fail on the unfixed script with
the plain-version symptom.

Validation: `python3 scripts/build-test.py`, `make test` (58 runtime
fixtures), `make race` (58 runtime fixtures), and `git diff --check` pass.
No installation, publication, backlog edit, or controller restart.

## Dashboard control-character escaping, 2026-11-05

T067 closes the finding from the 9850bc2 milestone review: the dashboard's
log and diff views rendered terminal control characters unescaped, while
the CLI style layer and the log view's raw-bytes fallback already escaped
them.

- The diff view was the real gap. `attemptDiff` returned raw git patch
  bytes, and `internal/ui` stored and re-rendered them verbatim, including
  on resize. A worker controls that content: any file it writes can carry
  escape sequences into the viewport.
- The log view's readable actions were already neutralized at the source.
  `plannerActivity` passes every action through `sanitize` before
  truncation, so the review's evidence overstated that half of the gap. A
  regression test now pins the behavior at the `readDashboardLog`
  boundary, so a future edit to `plannerActivity` cannot silently reopen
  it.
- Fix, in two layers. `attemptDiff` now runs its patch through the same
  `sanitize` as `readDashboardLog`'s raw fallback, so the source returns
  human-view text for any consumer. `readableLog` and the diff assignment
  pass their text through the existing `plainText` one line at a time, so
  the viewport boundary stays safe regardless of which callback supplied
  the text. The retained worktree and the stored event stream keep their
  original bytes; only the rendered view changes.
- `plainText` maps newlines to spaces, so it cannot be applied to
  multiline text directly. Splitting on newlines first preserves the line
  structure while still consuming escape sequences whole, including OSC
  and DCS payloads.

Verification: the new log, diff, and source tests each fail with the
matching fix reverted and pass with it. `make test` (58 runtime fixtures),
`go test ./...`, `go vet ./...`, race runs on both changed packages, and
`git diff --check` pass. No installation, publication, or controller
change.

## Hold correction wait request spin, 2026-11-05

T068 closes the finding from the 9850bc2 milestone review: a queued
controller request turned the backlog-hold correction wait into a loop
without sleep.

- The hold branch in `internal/looper/run.go` continues back to itself,
  so its correction wait never reached the request processors at the loop
  boundary. `idleWait` returns at once whenever any envelope sits in
  `requests/`, so an invalid task-file edit plus one queued request meant
  a tight loop of failed parses and view republications. Measured before
  the fix: about 160 view publications in 800 ms, five milliseconds per
  pass, mostly fsync-bound, so the spin burned wall time and disk writes
  rather than CPU.
- Fix, both halves of the task's option pair. The branch now claims and
  answers queued requests once per pass through a shared
  `processControllerRequests` helper, the same sequence the loop boundary
  uses: settings apply, add-task and requeue answer with a conflict
  without touching the invalid file, and plan imports queue until the
  file is valid again. The wait itself moved from `idleWait` to a new
  `correctionWait`, which sleeps the poll interval without waking for
  request envelopes, so an envelope no processor claims (an unknown type;
  the T020 queue family) cannot make the wait sleepless either. Stop
  requests still end the wait at once through the existing drain check.
- The idle input wait keeps its own behavior: its continue reaches the
  request processors and the loop's closing sleep, so it neither spins on
  claimable requests nor loses them. The new comments tie the two waits
  together, matching the documented "queued requests are held" wording.

Verification: both new backlog-hold tests fail with the run-loop change
reverted (the settings request is never answered; the spin probe counts
about 160 publications against a limit of 90) and pass with it. The spin
probe counts view republications through the in-process notify channel,
one per pass; a CPU-time probe was tried first and rejected because the
fsync-bound spin stays well under a full core. `make test` and `make
race` (58 runtime fixtures each), `go vet`, darwin arm64 compilation of
the package and its tests, and `git diff --check` pass. No installation,
publication, backlog edit, or controller change.

## Measuretwice scripted test description, 2026-11-05

P2-007 closes finding 9 of the delta review pass 2: the adapter README
said four scripted tests while the suite defines five.

- `adapters/measuretwice/adapter.test.mjs` declares five tests: the
  fixture loop maps `supported`, `contradicted`, and `insufficient` to
  `pass`, `fail`, and `review`; one test keeps oversized evidence
  unassessed; one test compares a symlinked invocation with a direct
  one. The parity test was added by the symlink fix after the README
  text was written, which explains the miscount.
- The README now names the five tests and their coverage: three outcome
  mappings, one oversized-evidence case, and one direct versus symlinked
  invocation parity case. The neighboring sentences keep the scripted
  versus empirical distinction unchanged: an exploration profile cannot
  qualify the check for enforcement, and real cases with independent
  labels are required before semantic judgments act as gates.

Verification: the count was checked against the test declarations in
this tree; the review finding independently records `node --test`
reporting five passing. The suite itself needs the optional built
Measuretwice package, which this tree does not carry, so no live run
occurred. `git diff --check` passes, the edited lines stay within 80
columns, and no wording-assertion test was added. The root README states
no count and needs no change. The "four existing adapter tests" line
above stays as written; it describes the suite before its own
regression test existed.

## Import replay orphaned captures, 2026-11-05 (T069)

Digest-deduplicated plan-import replays left unreferenced captured
artifacts. `acceptPlanImport` called `capturePlans` before the
`appliedByDigest` check, so every replay of applied content persisted
`runtime/imports/<new-request>/plan-*.md` that no receipt referenced.
`startupImportPlans` had the same shape: it captured before its
`matchingImport` check and returned without a receipt on a match.

Fix: split `capturePlans` into `readPlans` (validate, read, digest; no
writes) and `persistPlans` (write the immutable copies). Both dedup
paths now decide from digests first and persist only when they queue a
receipt. The persisted bytes are the exact digested bytes, so no re-read
race is introduced. `bootstrapStartupPlans` keeps the combined capture
because its staging record always references the artifacts.

Verification:

- New regression `TestDigestReplayLeavesNoCapturedArtifacts` fails
  before the fix (request and startup replays each left a directory)
  and passes after.
- Live run with the fixed binary: first `add-plan` applied and added
  T002; a second `add-plan` of the same file replied with the recorded
  result and `runtime/imports/` held only the first request's
  directory, with one receipt referencing that capture.
- Control run with a pre-fix binary from `git archive HEAD` reproduced
  the orphan live: two import directories after the replay.
- `make test` and `make race` pass, `go vet` and `git diff --check`
  pass. Changes remain uncommitted.

## Agent-to-CLI interaction audit, 2026-11-05

Full report: `/notes/looper-cli-interaction-audit-2026-11-05.md`.
Method: deterministic extraction of 626 real `looper` invocations from
40 recent sessions (Claude and Codex transcripts), then a 103-agent
audit workflow with adversarial verification. 121 incidents raised,
79 verified (64 confirmed, 15 downgraded, 2 refuted).

Key results:

- Agents are fluent; misuse is rare. Verdicts: 22 mixed, 12 informed,
  1 confused. `status` plus `events` are 59 percent of traffic; the
  heaviest session polled them 125 of 133 calls without ever using
  `--after` or `--follow`.
- Verified friction caused about 100 extra looper calls (one in seven)
  plus detours into Go source and `sqlite3` on the private state
  database.
- Top CLI gaps: unbounded `status --json`, no liveness line in piped
  status, bare `events` re-rendering the whole journal, silent
  `add-plan --json` waits, guard errors without recovery detail, help
  that hides `--version` and per-subcommand contracts.
- Seven new papercuts logged; six existing cuts overlap
  (26V97MSP, 3YGJ2C18, GK2C3NVY, CTVW8SG7, ACHGQSNY, 8T1RHBJ0).

## Agent experience proposal, 2026-11-05

Read the full CLI interaction audit and checked the relevant current source.
Proposal: `/notes/looper-agent-experience-proposal-2026-11-05.md`.

Prioritize bounded observation, consistent cursors, and durable request
receipts. Then add structured recovery, finite waits, help, and schemas.
Use the same underlying contracts for plain output, JSON, and the dashboard.
Measure successful operating tasks, output size, and private-state detours.

Current source still embeds full State and dashboard view in status. Events
start at cursor zero by default. JSON submissions wait before printing.
Build metadata fallback and scoped stop requests already exist in the tree.
Detached startup already has a readiness pipe; reproduce the reported race
before changing startup ordering. Do not infer Looper's build revision from
the project repository at runtime.

This work adds proposal notes only. No product changes, installation,
controller restart, or live evaluation.

## Agent experience task submission, 2026-11-05

Implementation plan: `docs/AGENT-EXPERIENCE-PLAN.md`. It contains the full
requirements and 28 task contracts, AX-001 through AX-028. The candidate
combined backlog passes JSON Schema validation and dependency-cycle checks.
The batch is 33,847 bytes, within add-task's 48 KiB input limit.

Submitted with the installed Looper 0.9.1-dev.12 (3e52b5e), through
`looper add-task /tmp/looper-agent-experience-tasks-2026-11-05.json --json`.
Request: `settings-37e737b645de0dd1`, controller `run-ccfede3429145bb6`.
The command timed out after 30 seconds while the controller waited for its
review agent. Do not resubmit this batch while its outcome is unknown.
Application remains pending verification. No direct task-file edit occurred.

Existing blocked prerequisites remain unchanged: AX-009 depends on T020 and
T029, AX-017 on T058, and AX-027 on T044. Existing operator conditions remain
in force. No installation, restart, publication, or paid evaluation occurred.

## Agent experience contracts, 2026-11-05 (AX-001)

Implemented the AX-001 contract definition from
docs/AGENT-EXPERIENCE-PLAN.md. No controller behavior changed; every new file
is a contract artifact or a check.

Deliverables:

- docs/AGENT-CONTRACTS.md: shared query and operation contracts for the CLI,
  doctor, and dashboard; document rules (one JSON document per finite query,
  NDJSON only for explicit streaming); compact/full negotiation; cursor scope;
  request lifecycle; transport exit codes; the compatibility fixture policy;
  and the inventory of existing CLI consumers, on-disk schemas, and in-tree
  fixes this plan reuses (P2-004, P2-006, readiness pipe, T026, T028, T050,
  T052, T057, T066, T068, T069, T041, T051, T055).
- docs/AGENT-CONTRACT-MIGRATION.md: version selection (`--contract`,
  LOOPER_CONTRACT), the frozen legacy shapes, caller migration steps, the
  default-transition gates, and the change log. This resolves the UI-PLAN
  byte-compatibility constraint through explicit versioning; a note in
  docs/UI-PLAN.md points at it.
- docs/AGENT-EXPERIENCE-OWNERSHIP.md: ownership map covering AX-001 through
  AX-028 plus the overlapping tasks. T020 and T029 stay request prerequisites
  for AX-009 under their recorded gates; T044 owns the import dispatch pause;
  T058 owns the retained-backlog startup import that AX-017 reuses; T042,
  T043, and T053 stay operator-owned. No blocked status or gate changed.
- docs/contracts/: seven frozen legacy schemas (status, inspect, doctor,
  event line, settings ack, plan-import ack, version), six version 2 schemas
  (status-compact, events-page, request-receipt, request-record, error,
  capabilities), valid and invalid fixtures for each version 2 schema, the
  recorded legacy shape fixtures, and three registries: exit-codes.json,
  request-states.json, commands.json.
- internal/contractschema: a dependency-free JSON Schema subset validator and
  the structural shape fingerprint used for compatibility records. Its tests
  validate every version 2 fixture, reject every invalid fixture, and
  cross-check the exit-code registry, the request-state registry, and the two
  request schemas against each other.
- internal/looper/compatibility_test.go: produces today's documents through
  the production paths (inspect, doctorJSON, statusReport, add-task and
  add-plan acknowledgements, version) from one fixed scenario, validates them
  against the frozen legacy schemas, and compares their structure with the
  recorded fixtures. `TestCommandSurfaceMatchesContractRegistry` parses every
  invocation in commands.json through Parse and requires the parser's command
  list to match the registry.

Verified:

- The shape guard fires: removing one key from a recorded fixture fails the
  test, and restoring it passes.
- go vet ./... and go test ./... pass, including the full internal/looper
  suite. `make test` was run for the project checks.
- No file in internal/looper or internal/ui changed except the new test file;
  internal/looper/config.go and cli.go needed no change because the contract
  selection flag and exit-code separation belong to AX-004 and later tasks.
  The command registry test ties config.go's command list to commands.json.

Decisions worth keeping:

- Legacy schemas pin structure, not bytes. The byte-level promise from
  UI-PLAN holds because the guard fails on any structural difference, which
  forces a conscious fixture update plus a change-log entry; scalar formatting
  that keeps the same structure is out of scope for AX-001 and is covered by
  the deterministic byte-for-byte comparisons UI-PLAN already requires.
- The `view` field inside the legacy observation stays loosely typed in the
  schema and is pinned by the recorded shape fixture, because the presentation
  snapshot is not a public contract.
- Version 2 exit codes extend beyond today's 0, 1, 2; each registry entry
  records where that outcome lands today so the separation is auditable when
  AX-011, AX-013, AX-014, and AX-022 implement it.
- The fixture scenario populates the optional state fields (imports,
  publication, recoveries, recovered commands, export boundaries, review
  markers, attempt summary and verification records) so their shapes are
  pinned as well. Only the observation's presentation view and
  pending_run_repair stay loosely typed; both are controller-owned.

## Findings durability staging, 2026-11-05 (AX-002)

Source: CLI interaction audit, finding 12. The review emitted "T074 Added
follow-up" while the export guard dropped the unpersisted in-memory task;
the operator re-created it by hand. Traced to addFinding mutating state and
emitting its journal note before the saved state/export protocol ran.

- Findings now stage: a findingStage snapshots the backlog and the review
  markers, mutates through the same deduplication rules, and collects its
  journal notes. applyResult and the review application emit the notes only
  after export() commits; a failure before the commit rolls the mutations
  back, so no in-memory-only follow-up survives and no success event exists.
  Recovery replays the retained result or re-runs the pending review, and the
  follow-up arrives exactly once through a full commit. The direct
  single-finding entry point is gone; both production callers stage.
- The review tail moved into applyReview. The milestone check record and the
  review summary event now follow the export, so a review that never applied
  leaves neither a record nor an outcome. Store.Check moved after export for
  the same reason: the checks table must not report an unapplied review.
- Plan imports stage the same way: stagedImport snapshots the receipt and the
  backlog fields before applyProposal, and both a failed save and a failed
  export roll them back. The failure handler still marks the receipt failed;
  with the rollback it can no longer persist tasks the receipt disowns, so a
  resubmission of the same plans ends with exactly one added task. The
  applied event and ack were already post-export and stay.
- The audit's add-task path keeps its existing shape: its ack already reports
  errors on export failure.

Coverage, each verified to fail on the unfixed source: the export guard on a
pending journal (nothing durable, no note, full rollback); a dropped state
table with a live event journal (the exact false-success shape); a read-only
task-file directory after the journal save (state committed, recovery
finishes the pending export to exactly one task, still no invented event);
result replay after a commit (one task, one added outcome, evidence linked to
the existing task); the review guard failure and its committed retry; and
the import export failure with resubmission. The runtime fixture drives the
real binary: the stub review agent holds a gate, locks the project directory,
and returns a finding; the run exits 1 with no finding event, and the
recovery run commits the follow-up once and finishes. On the pre-fix binary
that fixture records "T002 Added follow-up" before the failed export.

Validation: go test ./..., go vet ./..., git diff --check, make test and
make race (59 runtime fixtures each), and darwin arm64 compilation pass. No
installation, publication, backlog edit, or controller restart.

## Capability advertisement, 2026-11-05 (AX-008)

The worktree carried an uncommitted partial AX-008 attempt (cli/config/
controller edits plus a new capabilities.go); this work completed, tested,
and documented it. No behavior shipped beyond the AX-008 contract.

- `runtime/controller.json` gains an optional `capabilities` record:
  contract versions, public request types, and the limits the controller
  enforces today (64 KiB envelopes, 100 pending). Older records parse
  unchanged; the read path never synthesizes the field for them.
- `looper version --contract v2 [--json]` (or `LOOPER_CONTRACT=v2`) serves
  the capabilities document for the executable and, when one claims the
  project, the live controller: session, build, contract versions, request
  types, limits. A pre-contract controller is reported with
  `absent_metadata: true` and the derived base set; missing metadata omits
  the section rather than inventing a controller. Plain output renders the
  same facts. The produced documents validate against
  docs/contracts/schemas/v2/capabilities.schema.json through the real
  production path, not just the stored fixtures.
- Contract selection: `--contract` beats `LOOPER_CONTRACT`; an unknown value
  is a usage error naming the range. Version 2 ships per command; today only
  `version` serves one, so selecting v2 elsewhere is a usage error (help
  stays exempt so a v2 session can still read help). Default stays legacy;
  the legacy version output is byte-identical to before.
- Publication gate: every request-envelope writer validates against live
  metadata before writing. A request type the controller does not advertise
  is refused locally with the session and the supported list; nothing is
  queued. Unknown envelope types (future cancel-task, amend-task) are
  refused the same way, including against absent-metadata controllers,
  because an older controller could only leave them as dead letters.
  Session-bound types (add-task, settings, requeue) are also refused when
  the recorded session no longer matches; plan imports are exempt because
  their receipts survive restarts and the next controller replays them.
- Claim-time validation: `claimNextRequest` answers an envelope of a type
  this controller never claims with an error acknowledgement naming the
  type, the supported list, and the policy document, then removes it. No
  dead letters from either side of the protocol.
- Stale-session races during a wait: the wait loop notices a changed
  controller session and reports which session the request targeted, which
  owns the repository now, and to resubmit - well before the timeout, and
  never contradicting an acknowledgement that landed in the same instant
  (the ack is re-checked before reporting the race).
- `looper stop` refuses before writing the stop file when the live
  controller advertises a set without stop. The stop transport itself is
  unchanged and stays tolerant for legacy writers.
- Help lists both version forms (`looper version` and `--version`) and the
  `--contract` flag; commands.json marks the version v2 document
  implemented. The migration guide gains the absent-metadata compatibility
  policy (base set: add-task, add-plan, settings, requeue, stop - scoped to
  the accepted baseline) and dated change-log entries for the entry point
  and the controller.json field.

Coverage, focused on the acceptance criteria: publication refusal with no
envelope and no acknowledgement against an older controller (add-task CLI
path and transport), unknown-type refusal, plan-import session exemption,
claim-time incompatibility acknowledgement with the envelope removed while
supported types survive, stale-session refusal before publication and the
race report during the wait (fast, actionable, ack-yielding), the happy
round trip against published capabilities, produced-document schema
validation across no-controller, live, and pre-contract cases, command-list
cross-check between the document, the parser, and commands.json, both help
version forms, and legacy version output frozen.

Validation: go test ./..., go vet ./..., git diff --check, runtime
fixtures (59), build stamp, installer, package smoke, skill checks, focused
race tests on the transport paths, full race suite, and darwin arm64
compilation pass. The real binary was exercised for help, legacy and v2
version output, environment selection, per-command gating, and the
pre-contract controller view. No installation, publication, backlog edit,
or controller restart.

## AX-003 consistent state and event cursors, 2026-11-05

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-003 and the cursor-scope
rules in docs/AGENT-CONTRACTS.md. The event cursor in status observations
came from the published view.json: a stopped run cleared the view and
reported 0, a fresh restart reported 0 until its first event, and a live
view could lag or lead the state in the same report, so a caller reading
events after the reported cursor could miss a committed transition.

Store layer (internal/looper/store.go):

- state.db gains a `store_meta` table (identity, epoch). OpenStore inserts a
  random identity for new and pre-existing stores; the epoch starts at 1.
  Nothing in-tree truncates the journal, so nothing bumps the epoch yet; the
  validation honors it for a future compaction task.
- `Store.Snapshot` reads the saved state, the committed high-water mark, and
  the store identity from one read transaction. Save-before-event ordering
  (the engine result path and AX-002 findings staging already commit this
  way) makes the pairing guarantee meaningful: the cursor may lag the state
  by one transition but can never lead it.
- `Store.EventsPage` serves exclusive-after pages with the high-water mark
  fixed at page start and reports `has_more`. `Store.ValidateCursor` refuses
  foreign identities, earlier epochs, positions beyond the retained store,
  and session positions whose controller ended, each with an actionable
  message (code `cursor_invalid`).
- `RecentEvents` validates explicit `--after` positions against the
  high-water mark, so a reset or replaced store returns an error instead of
  a silently empty page. A read-only attach to a store from before
  `store_meta` keeps an unknown identity and validates by high-water alone.
- The engine's presentation cursor starts at the retained high-water mark on
  restart, so the first published view points at a valid continuation.

Observation layer (observe.go, cli.go, dashboard.go): status and doctor take
one snapshot and report its high-water mark as `event_cursor`; view.json is
presentation only. The dashboard observer restarts from the newest tail when
its cursor dies from a store reset instead of freezing the journal.

Coverage: concurrent commits never separate the state from its cursor and
continuation pages have no gaps; stopped runs and stale views report the
store cursor; exclusive-after and reset detection through the CLI; replaced
databases and in-place epoch bumps refuse old cursors with evidence; store
cursors survive a controller restart while session cursors name both
sessions in the refusal; legacy stores without identity still page; the
engine view cursor starts retained.

Two writer paths committed their journal note before their state and now
commit the state first, matching the result and dispatch paths: the resume
transition in initializeState and the idle baseline refresh. This makes
every durable work transition pair correctly with a single-snapshot read.

A real-binary exercise (stub agent, temporary project, public CLI only)
confirmed the acceptance end to end: a completed `--once` run clears its
view and status/doctor still report the committed cursor; `--after` returns
exactly the remainder; a restarted controller session continues the old
cursor with no gap; deleting state.db reports "no saved run", and after a
fresh run recreates the store the old cursor fails with exit 1 and the
message "continuation cursor 47 is beyond this event store's committed
high-water mark 15: the event store was reset or replaced since the cursor
was taken; restart observation from the current store with: looper events".

Validation: make test passes (go test ./..., go vet, installer checks,
build stamps, 59 runtime fixtures, package smoke, skill checks); the cursor
suite also passes twice under -race, and the full Go suite and the looper
and ui packages re-ran on the final tree. No installation, publication,
backlog edit, or live controller change.

## AX-014 actionable structured errors, 2026-11-05

Implements docs/AGENT-EXPERIENCE-PLAN.md AX-014. The doctor finding
pattern now backs every public CLI failure; internal/looper/errors.go
holds the shared type.

- One PublicError carries the stable code, message, retry guidance
  (yes/no/after-change), affected paths, expected/observed values, evidence
  references, supported next actions, and unknown evidence. The same fields
  render the version 2 JSON document and the plain text, so a caller never
  parses prose. Collections and strings clamp to the schema bounds.
- Under `--contract v2` a JSON caller gets exactly one looper.error document
  on stdout with no human text beside it; plain v2 callers get the same
  fields as text on stderr. The legacy contract keeps today's stderr text
  and exit codes 0, 1, and 2 byte for byte.
- Selecting v2 now parses for every command instead of being a per-command
  usage error: the error document is universal, while a command whose v2
  success document has not shipped keeps its legacy success document. The
  transition is recorded in docs/AGENT-CONTRACT-MIGRATION.md; an unsupported
  `--contract` value stays a plain usage error because nothing negotiated.
- Transport exit codes under v2: 3 unavailable (run_not_found,
  state_unreadable, profile_unreadable, controller metadata or stale lock),
  4 incompatible (capability_unsupported, controller_session_stale),
  5 wait timeout (request_pending; the request keeps running), 1 refused or
  failed, 2 usage. Legacy equivalents stay 1 and 2.
- Covered classes with their codes: missing run (run_not_found), malformed
  input (unknown_option, option_value_invalid, option_needs_value,
  environment_invalid, usage_invalid, input_unreadable, input_malformed,
  agent_unsupported, contract_version_unsupported), unsupported capability
  (capability_unsupported from the AX-008 typed refusals), conflict
  (request_conflict, import_conflict, controller_session_stale), retention
  (backlog_contract_changed, branch_moved, task_contract_changed,
  project_tree_changed with saved/observed digests), and persistence
  (state_unreadable, profile_unreadable, persistence_failed,
  startup_failed with the daemon log as evidence). The AX-003
  cursor_invalid error now renders through the same document.
- Errors never echo caller file contents, arguments, or reasoning: input
  rejections name the path and the reason only, and a regression test
  plants a marker in rejected input and asserts it never appears.
- StartDetached and the attach/dashboard entry failures route through the
  same emitter; the daemon readiness failure reports the actual daemon.log
  path as evidence instead of a relative literal.

Coverage through the public CLI (internal/looper/errors_test.go): each
required class validates against docs/contracts/schemas/v2/error.schema.json
with the mapped exit code; stdout carries exactly one JSON document with
empty stderr; plain v2 renders code, retry, and next action; legacy
rendering and exit codes are pinned for status, stop, add-plan, and usage
errors; conflict and pending waits run against a real request-claiming
engine; the retention guard carries saved and observed digests with named
unknown evidence; bounds clamp rather than emit invalid JSON. New served
fixtures: run-not-found and capability-unsupported.

Live checks with the built binary: missing run, parse, cursor-class, stop,
add-task malformed input, capability refusal (exit 4), startup input
refusal (exit 2), and a startup failure with log evidence all render the
document and mapped exit codes; legacy calls are unchanged.

Validation: make test and make race both pass on the final tree (go test
./... and go vet, installer checks, build stamps, 59 runtime fixtures under
both builds, package smoke, skill checks). One caveat: TestParseJobs fails
under -race when the host is loaded because the test and Parse take two
separate availableMemory readings; a clean HEAD export reproduces the same
failure on this machine, so it is the known pre-existing flake, not this
change. No installation, publication, backlog edit, or live controller
change. AX-015 builds on the retention codes for the full changed-path
evidence and recovery preview; run/start/tui v2 success semantics stay
with AX-022.

## AX-006 bounded and filterable event queries, 2026-11-05

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-006 and the finite-page
rules in docs/AGENT-CONTRACTS.md. The events command drained the whole
journal from `--after` (default zero) as NDJSON with no filters, so every
observation paid for all history (the audit's repeated-dump cost).

Store layer (internal/looper/store.go): `Store.EventPage(EventQuery)` is
the one bounded read. It fixes the high-water mark at page start (AX-003
rule: concurrent writers cannot keep a page open), applies the task and
kind predicates inside SQLite, and serves three shapes: a newest-tail read
(newest `limit` matches, oldest first), an exclusive-after forward page,
and an unbounded full-history export. Task filters read the structured
`task_id` in the recorded payload through `json_extract` with an
expression index `(json_extract(data,'$.task_id'),id)`; message text never
decides a match. Continuation: the cursor is the last returned identifier
while a one-row probe shows another match below the mark, and the mark
itself once none does, so a filtered walk never rescans and an empty
filtered page still advances. `EventsPage` from AX-003 delegates to the
same reader; its tests pass unchanged.

Command layer (internal/looper/eventsquery.go, config.go, cli.go): under
`--contract v2` a finite `looper events` returns one `looper.events.page`
document (items with surfaced payload identity, page metadata, filters,
continuation cursor with store scope, and the exact next command). The
bare query takes the newest 50; `--limit` (1 to 500), `--task`, `--kind`,
and `--full` are validated as usage failures on contradictory
combinations and on commands that do not read the journal. NDJSON stays
for `--follow` under both versions and for the whole legacy drain; the new
flags bound or filter the legacy lines only when passed, so no existing
caller's bytes change. Plain `looper tail` now reads the newest 50 and
prints the route to older history instead of dumping the journal.

Boundary kept: AX-007 owns writing structured identities (attempt, session,
phase, request) onto lifecycle events. Today only events that already carry
a payload `task_id` (worker_activity, some check records) match a task
filter; historical records without one stay readable without the filter.
The read side surfaces every identity field the payload carries.

Verification: focused tests in internal/looper/events_page_test.go cover
each acceptance item (bounded tail, chronological order, exclusive after,
no-gap filtered continuation across empty pages, pages completing under a
concurrent writer, schema-valid documents, legacy line shape, tail
routing, flag validation, main entry point, and a read-only attach to a
pre-index store). go test ./... passes; the live binary was driven on a
120-event store for tail, limit, filters, continuation walking, full
export, legacy NDJSON, follow, usage errors, and the cursor error.

## AX-015 explain retained-work guards, 2026-11-05

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-015. Every retained-work
guard now reports the concrete difference that made it refuse, in the
version 2 error document and in plain text from the same fields. The new
evidence builders live in internal/looper/retention.go; the guards keep
their codes, refusal points, and retained results.

- What every guard carries now: the resolved project root beside the task
  file and runtime paths; the retained task identities
  (`observed.retained_tasks`, bounded at 16 with a count) with
  `looper inspect <id> --json` as the read-only route into one attempt;
  and bounded changed-path listings (first 20) with the complete count and
  a read-only `git diff --name-only <from> <to>` detail route as evidence.
  A comparison that cannot run is `unknown` plus the reason in
  `unknown_evidence`, never an empty listing.
- Backlog guards (startup and export) add the parsed comparison: task IDs
  whose contract changed, additions, removals, and whether non-task
  content differs. A formatting-only edit reports `parsed_backlog` as
  identical to the saved backlog while the digest still differs, so the
  fixture is distinguishable from an actual contract change without
  weakening the guard; AX-018 owns accepting such edits.
- Branch guards handle unborn HEAD explicitly: HeadDetail (git.go) proves
  the symbolic branch resolves while neither HEAD nor the branch ref
  does, and then the guard reports `head: "unborn"` with
  `unborn_head: true` and the committed-diff evidence kept unknown,
  instead of presenting an empty revision as movement. Startup recovery
  (branch_recovery.go) names the check that failed: detached HEAD,
  unresolvable HEAD, different branch, non-ancestor, staged files (with
  the staged listing), tree mismatch (with changed paths per candidate
  tree, or the ignored/untracked reason when the name diff is empty), and
  a ref that moved during the comparison. The first message sentence and
  exit code stay byte-identical for the non-unborn refusals.
- The publication collision (integration.go publicationConflict) keeps
  its long guidance message and code `project_tree_changed` and now also
  reports both expected trees (`accepted_tree`, `verified_tree`), the
  changed paths against each with counts and detail routes, the retained
  identities, and which process-change evidence is unknown.
- looper doctor's `branch_moved` finding names the saved and observed
  revisions, states an unborn HEAD as unborn, and points at the
  `git diff --name-only` route.

Tests: internal/looper/retention_test.go covers the five acceptance
fixtures (formatting-only, actual contract, unrelated project edit,
collision, unborn HEAD), each asserting the guard still refuses, the
retained result stays intact, the document validates against the
published error schema, and the legacy rendering keeps its text; a
distinctness test compares the five evidence signatures pairwise.
TestResumeRejectsChangedContentAndBranch gains a detached-HEAD case.
Two pre-existing suite problems were repaired to make validation real:
errorSchema now anchors the schema path at the test file (fixtures chdir,
so the previous relative path made schema validation silently SKIP in
most orderings — logged as papercut pc_01M6PEN9VF8DXSY6XFWB3GJB27), and
the follow-stream test polls through a locked builder (a real data race
in the test itself, the known `make race` failure at this tree).
TestParseJobs pins the memory bound before asserting auto jobs (the T054
flake class: the host's free memory decided the expected value).

Live checks through the built binary (scripts/runtime-test.py
test_guard_documents_report_concrete_differences): a hard-killed run
leaves retained work, then three `looper run --contract v2 --json`
refusals (actual contract change, formatting-only rewrite, deleted
branch) each return one looper.error document with the expected distinct
evidence and the retained head unchanged, and `looper doctor --json`
reports the unborn HEAD in its branch_moved finding. The document is the
last JSON value on stdout because a restarted run journals one recovery
line first; AX-022 owns run streaming under version 2.

Validation: make test (60 runtime fixtures) and make race pass on the
final tree, git diff --check clean. No installation, publication,
backlog edit, or live controller change. AX-016 owns the recovery
preview; AX-018 owns semantic acceptance of formatting-only edits.

### Repair round 1, 2026-11-05

Combined verification failed `make test` on
TestRunResumesSecondAttemptAfterFirstCompletes ("want first done and
second running; got running and resume"): the test gave the run loop a
fixed 3 s wall-clock budget for the whole chain (finish first worker,
publish it, dispatch the second), and a loaded suite machine overran it.
The guard work is not on that path; the test passed five times in
isolation and failed only under full-suite load.

- internal/looper/resume_test.go: the second worker's wrapper now
  touches a signal file when it starts, and the test cancels the run
  when that file appears. The 30 s timeout stays as the failure bound,
  so a real dispatch regression still fails instead of hanging. The
  success path finishes in about 0.7 s (was 3.17 s) and passed five runs
  under eight CPU hogs. Logged as papercut
  pc_01M6PK1PH47NBGACCAKAPWCX1B.
- docs/contracts/fixtures/v2/error/valid/retained-work-guard.json: dropped
  `expected.task_contract_changes` (a comma string of every saved task).
  The emitter never writes that key — expected values are the saved
  digest — and the saved identities already appear in
  `observed.retained_tasks`, so the example now matches real documents.

Re-validated on the repaired tree: the guard fixture tests and the
resume tests pass, and the full `make test` plus `make race` battery
was rerun end to end.

### Repair round 2, 2026-11-05

Combined verification failed `make test` on
TestEventsPageCompletesUnderConcurrentWriters ("finite pages did not
complete under concurrent writers"): the test's break condition waited
for a writer goroutine to finish 500 separate `synchronous=FULL`
commits inside a fixed 20 s budget, so success raced the writer's disk
throughput instead of the page contract. Measured on this machine under
load: 500 commits cost 14.7 s (29.5 ms each) with the test running
alone; the full suite pushed it past 20 s. The page walk itself was
healthy the whole time — every loop iteration completed a page — so
this is the same wall-clock-coupling class as round 1, not a guard or
store defect. The AX-015 guard work is untouched.

- internal/looper/events_page_test.go: restructured to the round-1
  signal pattern. The writer commits until the walk signals (500 stays
  as a backstop cap). Phase one walks while the writer commits and
  requires the fixed mark to advance past the forty seeded events
  (commits really landed mid-walk) plus two completed non-empty pages;
  every page still asserts its limit and that no item is beyond the
  fixed mark. Phase two stops the writer and drains to the final mark,
  which is a bounded page count once no new commits arrive. The 30 s
  deadlines are failure bounds against a page that never completes,
  not budgets the healthy path must outrun; a writer error now fails
  the test with its cause instead of silently closing the channel.
  Assertions preserved and two strengthened: the race proof now counts
  non-empty pages and requires the mark to advance, and the walk must
  end beyond the seeded events. Success path ~0.2 s (was up to 20.8 s);
  passed five runs under eight CPU hogs on top of a load-20 machine.
  Logged as papercut pc_01M6PMVYQQTDNVJ5QYH380FFA4.

## AX-004 bounded status and piped liveness, 2026-11-05

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-004, the compact status
schema at docs/contracts/schemas/v2/status-compact.schema.json, and the
shared summary model in docs/AGENT-CONTRACTS.md. `status --json` embedded
the complete state plus timing and statistics (13.5 MB on a 3 000-task
run), and a piped plain status printed counts, every blocked task, and a
timing summary while omitting the controller state, active work, and the
reason for waiting (the audit's repeated-dump and piped-liveness costs).

Summary model (internal/looper/status_compact.go): one document,
`looper.status.compact`, is the model for both renderings — the version 2
JSON document and the piped plain text render the same structure, so they
cannot disagree. Its inputs are one `Store.Snapshot` (state, high-water
mark, store identity — AX-003), the shared `observe()` (client build,
controller metadata, published view, worker output evidence), one indexed
`Store.LastTransition()` row (the newest event excluding chatty kinds:
progress, worker_activity, planner/review activity and heartbeats, waiting,
config, session), the public request directories, the task-file digest, and
the stop request. It never calls `Store.Timing` or `Store.Statistics`.

Fields: project and run identity (run id from the saved ref, else the
controller session, else `unknown`), client and controller builds with an
explaining note on a difference, controller state and its evidence
(`lock`, `metadata`, `none`) with ownership and view ages, work counts
(done, todo including in-progress, blocked, ready excluding claimed work,
in flight, integrated) with a bounded active list and the controller's
synchronous phases, a machine-stable waiting reason, pending request
counts, bounded severity-ordered findings, the last durable transition, and
the store cursor with detail routes that name commands that exist today
(`requests` is deliberately absent until AX-010).

Case distinctions, in the order the run loop applies them: stopped
(`controller_stopped`), bootstrap (store with no state row while a
controller owns: `starting` + `bootstrap` phase), draining (a stop request
targeting the live session, or the view reporting one), input correction
(view state `waiting`), backlog hold (task-file digest differs from the
saved export), missing plan with work waiting, review pending, active work,
no ready task, and scheduling. Stale evidence is distinct from stopped:
leftover metadata from a dead controller reports `ownership_evidence:
"metadata"`, and a published view from another session reports
`view_matches: false`. Unknown progress is distinct from output activity:
an attempt with no worker output reports `progress: "unknown"` with no age,
recent output `advancing`, and output older than the doctor's five-minute
threshold `quiet` with its age and byte count.

Bounds: strings clamp first, then bounded collections shrink, through
`statusFits`; `limits` reports the bounds that applied and `omitted` counts
the active work and findings left out, so truncation is stated, never
silent, and the emitted document is always valid JSON at or below 8 192
bytes. Plain piped status renders from the same fitted document, so it is
bounded too; an interactive terminal keeps the status board with timing.

Command surface: `status --contract v2 [--json]` serves the compact
document; `--full` now parses for status and keeps the complete document,
byte-identical to the legacy one (verified by test). A store with no saved
state answers the compact contract while a live controller bootstraps;
without a controller it keeps the `run_not_found` error. Plain status is
not versioned: the piped rendering changed for both contracts and is
recorded in the migration change log; it no longer prints the timing
summary or the unbounded blocked-task list (findings carry the bounded
blocked-task report with the inspect route).

Verification: internal/looper/status_compact_test.go covers the schema and
budget on a 3 000-task backlog with 4 000-character strings and 40 attempts
(counts stay exact, omissions counted), every controller case above, the
held-backlog and pending-request obstructions, `--full` equivalence, plain
piped liveness and its bound, a store whose process-history tables are
dropped (proving the compact read never builds timing or statistics), and
flag scope. scripts/runtime-test.py
test_compact_status_observes_a_live_run drives the built binary through a
real continuous run: controlling with an in-flight worker, a drain request,
plain piped output, and a killed controller's stale metadata. Live checks
on a 3 001-task project with stub agents measured 1 440 bytes compact
against 13 548 522 bytes full, with controlling/draining/stopped and the
stop-request age all observable through the public CLI.

### Repair round 1, 2026-11-05

`make race` failed TestCorrectionRunsNewTaskWithoutRepeatingCompletedWork
("timed out waiting for 1 waiting events containing 'Waiting for changed
requirements'"). The failure reproduces on the pristine HEAD tree with no
AX-004 change present, and it is the same class the AX-015 rounds documented:
waitEvent gave the first phase of the run (one worker, check, publication,
review, idle wait) a fixed 5 s wall-clock budget, and under the race detector
that phase measures about 4.9 s on this machine, so any load bumps it over.
No product code is on that path.

- internal/looper/inputwait_test.go: the waitEvent deadline is now a 30 s
  failure bound, the convention the resume and events-page suites already
  use, instead of a budget the healthy path must outrun. The poll interval
  and the failure message are unchanged.

## AX-007 structured identities on lifecycle events, 2026-11-05

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-007, plus the AX-006 review
repair recorded in the backlog: lifecycle events carried task identity only
in message text, so `--task` matched worker activity alone.

Write side (internal/looper/engine.go): one `eventIdentity` type carries the
structured identity of an event — `session`, `task_id`, `attempt_id`,
`phase`, `request_id`, each written only when it applies. `eventIdentity.
merge` folds the identity into an existing payload map and keeps a nil
payload nil for a wholly empty identity, so writers without a controller
record no empty object. Engine helpers write the three identity shapes:
`event` stamps the controller session on every controller-owned event,
`taskEvent`/`taskIDEvent` add the task, attempt, and phase recorded when the
event was written, and `requestEvent` adds the request identifier. The keys
match what `worker_activity` already wrote and what the read side
(eventsquery.go item surfacing, the `events_task` expression index) already
surfaces, so the read side needed no change.

Coverage by event class:

- Attempt lifecycle: `start`, `check`, `repair`, `result`, `blocker`,
  `defer`, `scope`, `assessment`, `hook-error`, `diagnosis`, and the
  `diagnosis-error` variants carry task, attempt, phase, and session
  (engine.go, run.go, integration.go). The phase is the attempt's phase at
  the moment of the event: `running` for start and repair, `verifying` for
  check and assessment, `done` or `blocked` for result and blocker.
- Request outcomes correlate with their receipts: `import` and
  `import-error` events name their import request identifier through the
  whole queued, waiting, analyzing, applied, and failed path, `add-task`
  and `settings` name their request, and `requeue` names both the request
  and the requeued task (imports.go, requirements.go, add_task.go,
  settings.go, dashboard_data.go). An import or add-task that mutates
  several tasks lists them as a `tasks` array in the payload instead of
  naming one task identity.
- Findings are task mutations: the staged finding notes now carry the task
  they added or updated; a rejected report carries the session only
  (findings.go).
- Consultation activity (diagnosis and import analysis) carries the
  identity of its cause: the `consultation` struct holds an `eventIdentity`
  that the diagnosis fills with task and attempt and the import analysis
  fills with its request identifier (consultation_activity.go,
  integration.go, requirements.go).
- Recovery notes (`run-recovery-*`) name the recovered task. The `resume`
  and startup `recovery` events keep their previous-exit payload and gain
  the current session beside it.

Compatibility: message text is unchanged everywhere — the tests pin the
start, check, result, and repair messages byte for byte. The legacy NDJSON
line keeps its shape; its `data` payload gains the identity fields, which
the frozen legacy schema already anticipated ("the optional structured
identity fields arrive with AX-007"). Historical records without a payload
stay readable, surface no identity, and do not match a task filter — an
explicitly incomplete record, not a wrong one. docs/AGENT-CONTRACTS.md
gains an "Event identity" section and docs/AGENT-CONTRACT-MIGRATION.md a
change-log row.

Verification: internal/looper/event_identity_test.go covers each
acceptance item — the full-pipeline run retrieves start, check, and finish
events for the filtered task with task, attempt, phase, and session
identities and excludes the session-level banner and finish events; the
repair path adds diagnosis, blocked result, and blocker identities; the
request outcomes correlate with add-task, requeue, settings, and import
receipts, with the applied import listing its added tasks; findings carry
the mutated task; historical records without identity stay readable and out
of the filter; and the produced page document validates against
docs/contracts/schemas/v2/events-page.schema.json. make test and make race
pass on the final tree.

Live checks with the built binary on a fixture project driven by the test
stub agent: `looper events --contract v2 --json --task T001` returned
exactly the start, check, and result events (ids 5, 7, 9) with full
identities where the AX-006 drive saw only worker activity; the full
journal showed every event carrying its controller session; a startup plan
import produced queued, analyzing, and applied import events all naming
the request identifier, the applied one listing `tasks=["T002"]`, and the
imported task then ran its own start/check/result chain with identities.
Two rows planted the way a pre-AX-007 controller wrote them (data
'null') stayed readable in the full export, surfaced no identity fields,
matched no task filter, and drained unchanged through legacy NDJSON.

## AX-016 read-only recovery preview, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-016. `looper recovery
--preview` is the public read-only preview AX-015's guards point at. The
implementation lives in internal/looper/recovery_preview.go (document,
evidence collection, guards, choices, token, plain rendering) and
internal/looper/branch_recovery.go (compareBranchRecovery, the read-only
form of the startup branch check).

- Read-only by construction, not by convention. The store opens through
  OpenStoreReadonly (mode=ro). Every git query goes through gitRead, which
  sets GIT_OPTIONAL_LOCKS=0 so `git diff`/`git status` cannot refresh the
  index. Ownership probing uses repositoryOwnedNoCreate because the shared
  repositoryOwned opens the lock file with O_CREATE — that would be a write;
  ownsRepositoryNoCreate stats first and flocks an existing lock only.
  OpenRepository runs with GitInit off so a preview never initializes a
  repository. TestRecoveryPreviewChangesNothing pins all of it: the state
  row, the newest event, the .git/index digest, for-each-ref, the
  porcelain status, the task-file digest, the runtime directory listing,
  and every file under .git (name, size, mtime) are identical after both
  renderings — run against a fixture that still holds the lock and a staged
  local edit.
- The comparisons mirror what the startup path actually checks, in order:
  task file (missing, unreadable, invalid, changed; the AX-015 parsed
  comparison distinguishes a formatting-only edit), branch
  (compareBranchRecovery: match, recoverable, moved, unborn, detached,
  unreadable, unknown), working tree, retained publication, and each
  retained attempt's task contract. The branch check is the read-only twin
  of recoverCommittedHead: an unborn HEAD on both sides matches, because
  the engine itself accepts an unborn baseline against an unborn HEAD, and
  the preview states that instead of hiding it.
- The working-tree comparison is honest about its basis: it lists tracked,
  staged, and untracked non-ignored paths (git diff <tree> plus ls-files
  --others --exclude-standard, filtered by the engine's exclusions) and
  says the startup guard additionally hashes ignored content. Verified
  against git behavior: an ignored file tracked in the index shows in the
  diff, an ignored-untracked one shows nowhere in either method, so an
  empty listing implies a matching snapshot. The one divergence found (an
  ignored file recorded in the published tree but removed from the index
  and modified on disk) makes the preview report `changed` where the
  engine's force-add would match — conservative in the refusing direction,
  never the other way.
- Guard ordering mirrors initializeState: the publication applies before
  the tree check, so a pending publication that applies makes the tree
  guard compare against the verified tree (what the check will see after
  publishing), and a collision makes the tree guard `unknown` with "startup
  stops at the publication step first" — never a silent pass. The
  publication outcome mirrors publish(): base mismatch, already applied,
  applies at resume, or collision with the local-edit listing.
- Choices are only what is supported today: resume (the startup recovery
  path, `looper`), publish-retained (applies automatically at resume),
  restore-task-file (operator action; the engine never overwrites an
  external edit, and the checked application operation is AX-017's, named
  as not implemented), and discard-retained, enumerated as `unsupported`
  with apply mode `none` so the force question is answered by refusal. A
  restore whose discard cannot be evaluated (the edit no longer parses) is
  `unsafe` with the missing evidence named; resume is blocked while a
  controller owns the repository.
- The token binds the preview to what it observed: store identity and
  epoch, run identity (ref, export digest, head, branch, tip, published
  tree, retained publication), the retained attempt contracts, the
  observed task-file digest, head, branch, and a digest of the working-tree
  listings. TestRecoveryPreviewTokenBindsObservations pins stability across
  repeated previews and invalidation on a working-tree or task-file change.
  AX-017 re-derives it at application time.
- The document is bounded like the compact status: fits shrink strings
  first, then collections, against an 8 KiB budget, with limits and omitted
  counts stated. Detail routes name `git diff --name-only`, `git ls-files
  --others --exclude-standard`, `looper inspect <id> --json`, and the full
  status and events documents.
- Contracts: schemas/v2/recovery-preview.schema.json with valid fixtures
  (retained-backlog-edit, publication-collision) and invalid ones (verdict
  not in enum, missing token); commands.json and clientCommands list
  `recovery`; the command-map row and a "Recovery preview" section in
  docs/AGENT-CONTRACTS.md plus a change-log row in
  docs/AGENT-CONTRACT-MIGRATION.md record the surface. Plain output renders
  the same document as text under both contract versions; `--json` requires
  `--contract v2` (a structured contract_version_required error under v2,
  plain text naming the versioned invocation under legacy); `looper
  recovery` without `--preview` is a usage error because applying is not
  implemented; no saved run returns run_not_found.

Verification: internal/looper/recovery_preview_test.go covers each
acceptance clause — the no-mutation proof, the choice enumeration with
publication evidence, the two backlog-edit fixtures, unborn HEAD / invalid
/ missing task file with their missing evidence, the changed-path bound
(30 paths, 20 shown, complete count, detail route, byte budget), token
stability and staleness, and the command contract (bare command, misplaced
--preview, legacy --json, run_not_found, plain under legacy, held lock).
make test passes (Go packages, runtime-test.py, package smoke, skill
regression) and the focused race run passes.

Live check with the built binary: on a scratch project with no run,
`looper recovery --preview` refused with the run_not_found text; after the
fixture saved a run with a formatting-only task-file edit, an unrelated
untracked edit, and a retained publication, the preview reported the
backlog guard fail with both digests and "parsed backlog: identical", the
publication applying at resume with its one changed path, the tree guard
failing on the unrelated edit against the verified tree (matching what
startup would do: publish, then refuse on notes.md), resume blocked by
both guards, restore-task-file available as an operator action, and
discard-retained refused — 5.9 KiB of JSON, well inside the budget.

Two corrections from the live exercise on /tmp/rp2 (a real binary run whose
stub planner failed, leaving a saved run with no retained work):

- The branch and tree guards must not refuse when nothing is retained:
  initializeState archives such a run and starts a new baseline, so a
  preview reporting "project files changed" as blocking would misstate what
  `looper` does next. Both guards now pass with "no retained work; the next
  run archives the saved state and starts a new baseline from the current
  task file and tree", the resume choice states the archive instead of
  claiming retained work is preserved, and the retained-work choices stay
  absent. TestRecoveryPreviewWithoutRetainedWorkStartsFresh pins it.
- On a repository with an empty index (unborn HEAD, nothing staged), git
  diff against a tree already lists untracked paths, so the changed and
  untracked listings overlap. The comparison carries `changed_total`, the
  union of both listings, and the tree guard cites that count instead of
  summing the two.

Closing the loop with AX-015: every retained-work guard error document now
carries `looper recovery --preview --contract v2 --json` as its first next
action, so a caller that meets a guard learns the supported recovery
operation from the refusal itself (TestGuardErrorsRouteToThePreview pins
it; legacy stderr text and exit codes stay unchanged).

Final verification on the finished tree: make test passes end to end
(Go packages, build and installer tests, runtime-test.py 61/61, package
smoke, skill regression; exit 0), go test -race -count=1 on
internal/looper passes, and make race passes on a quiet machine. Two
intermediate observations, both load-shaped and already tracked by T054:
the first make race attempt ran while a second full suite executed
concurrently and timed out waiting for T2.txt in
test_continuous_run_imports_work_and_stops (the clean rerun passes), and
one uncached race run of the untouched internal/ui package failed once
with a rendered TUI line in the output, passing on three subsequent runs
(the failing test name was not captured).

## AX-005 bounded task inspection and paged history, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-005, the compact inspection
schema at docs/contracts/schemas/v2/inspect-compact.schema.json, and the
shared summary model in docs/AGENT-CONTRACTS.md. Legacy `inspect --json`
returned the task, every attempt, every check row, and every log path in one
unpaged document — a task with many repairs and large feedback grows that
without bound (the audit's huge-response cost).

Document (internal/looper/inspect_compact.go): one bounded document,
`looper.inspect.compact`, is the model for both renderings — the version 2
JSON document and the version 2 plain text render the same structure. Its
inputs are one `Store.Snapshot` (AX-003), the shared compact-status evidence
(`collectStatusEvidence`: ownership, controller state via the same
`controllerState`, worker output evidence, the published view), the task's
attempts from the saved state, one bounded `Store.ChecksPage` read, and the
per-task timing report for provenance. It never serializes an attempt's full
feedback, full details, or complete log listing.

Fields: project and run identity, the controller ownership answer, the task
contract — including `contract_digest`, the engine's own `Task.Contract()`
hash, so a caller distinguishes a reopened task from a changed requirement —
bounded blockers, steps, dependencies, write paths, and a stated details
excerpt; `attempts.current` (always the newest attempt, whatever page the
caller reads) with phase, agent, repair and repeat counts, result commit,
verification verdict, a stated feedback excerpt, and live output evidence
(progress unknown/advancing/quiet, the same distinction the status document
makes); a paged window of attempt entries whose log paths are relative to
the named attempt directory with `logs_total`; a paged newest window of
check records; the timing provenance (availability, recorded versus saved
attempts, unknown process ends); up to four evidence references (live
output, result commit, newest verification artifact, and the task's journal
query); and `limits`/`detail` routes.

Budget: 8 192 bytes, the same engineering budget the compact status uses.
`inspectFits` shrinks strings first, then excerpts, then bounded collections
(a tail keeps its newest entries; a forward page keeps its oldest, so the
continuation stays correct at every fit); `limits` reports the bounds that
applied with `omitted` counts for attempts, checks, logs, blockers, steps,
dependencies, files, and tags. Truncation is stated, never silent: every
excerpt carries the complete byte count and a truncated flag.

Paging without duplication or gaps: attempts page by one-based ordinal
through exclusive `--after` — attempts only ever append, and a forward read
after 0 covers every record — and the bare query reads the newest tail and
routes into that forward read (the events pattern). Checks page
independently by their checks-table row identifier through `--checks-after`,
queried inside SQLite (`Store.ChecksPage`, bounded with a fixed total and a
probe for has_more), because a heavily repaired attempt accumulates many
check rows that attempt paging alone cannot reach. `--limit` bounds a page
(default 10, at most 100); the byte budget may still return fewer, which the
page reports, and the continuation advances past exactly what was returned.

Active versus retained work stays explicit: an active attempt a controller
owns reports `active: true, retained: false`; the same attempt without a
controller reports `retained: true`; finished attempts are historical. The
ownership answer comes from the same evidence the compact status uses.

Command surface: `inspect <id> --contract v2 [--json] [--after N]
[--checks-after id] [--limit N]` serves the compact document; `--full` now
parses for inspect and serves the complete unpaged document, byte-identical
in shape to the legacy one (pinned by comparing recorded shapes). The
default contract keeps the legacy document and rendering. Parse-level flag
scope, recorded in the migration change log: `--after` also applies to
inspect (attempt number) and is refused on commands that do not read
history; `--checks-after` is inspect-only; `--limit` also applies to inspect
(capped at 100 there); `--full` conflicts with the position flags.

Verification: internal/looper/inspect_compact_test.go covers the schema and
budget on a 25-attempt task with 90 KB feedback, 28 KB details, 125 check
rows, and 15 write sessions in the current attempt (totals stay exact,
omissions counted, excerpts stated with byte counts), an adversarial
400-character task identifier whose routes are dropped instead of truncated
into wrong commands, the attempt and check walks that follow the returned
continuations and collect every ordinal and every check row exactly once —
on a fixture heavy enough that the byte budget drops records from fetched
windows, proving the fit ladder keeps paging gapless; the
active/retained/historical distinction under a live controller, without
one, and after a blocked exit; `--full` shape equivalence; the
task_not_found and run_not_found error documents; flag scope; and the
bounded plain rendering. scripts/runtime-test.py
test_compact_inspect_reports_retained_work drives the built binary through
a real run: the in-flight attempt under a live controller, the retained
attempt after a hard kill, and the complete document through --full.

Suite results on the finished tree, run serially on a machine whose load
average ranged from 11 to 19 from other projects: go test -count=1 ./...
passes (630 s; 308 s on an earlier quieter pass of the same tree), go vet
passes, runtime-test.py passes 62/62 (577 s), and install-latest,
skill-install, build-test, package-smoke, and skill-regression all pass.
Two load-shaped failures were diagnosed and pass in isolation, the same
fixed-budget-versus-load class AX-015 and T054 already record: a first
`make test` attempt failed in runtime-test.py (6 failures, 26 errors,
1 715 s) while a second full Go suite ran concurrently against the same
disk — the standalone rerun with the rebuilt binary passes everything —
and a concurrent race run failed TestReviewHeartbeatAndCancellation and
TestOverdueReviewSurvivesCancellationAndRestart, which pass under race in
isolation and share no code path with the inspection. No inspect-related
assertion failed in any run.

## AX-018: semantic backlog comparison, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-018. Formatting-only task-file
edits (whitespace, key order, escaping) must not trigger a contract refusal;
changed task or dependency data must; invalid input must stay rejected; exact
byte digests stay for immutable artifacts and byte contracts; original bytes
and evidence stay available for recovery.

Design decisions:

- Equivalence means one thing: the strictly parsed, fully validated observed
  document has the same semantic fingerprint as the accepted export. The
  fingerprint hashes typed content (version, sources, goal, canonicalized
  raw project, full task records), so any data difference — status, files,
  blockers, dependency edges, task order — breaks equivalence. Formatting
  differences never do.
- Strict parse rejects duplicate object keys anywhere, unknown fields, and
  trailing values, before any comparison. Ambiguous input is rejected, never
  normalized by last-key-wins.
- `State.ExportSemantics` persists the accepted content's fingerprint beside
  `ExportHash`. It is the only source that can classify an edit while an
  export is pending, because the in-memory backlog already carries the
  pending mutation then. Old states without it fall back to the saved
  backlog's fingerprint when no export is pending, and stay undecided
  (conservative refusal) mid-pending.
- Accepting an equivalent edit adopts the observed bytes: `ExportHash` moves
  to the observed digest, the file is never rewritten by the adoption itself,
  and one `backlog-format` event records both digests. The next ordinary
  export writes the canonical projection, as after any import.
- Paths converted to semantic comparison: startup with retained work
  (adopts), export guard, publication guard (no hold for equivalent bytes),
  run-loop boundary check (adopts instead of holding dispatch), idle and
  held refresh (adopts without moving the baseline or replanning), recovery
  consultation guard (no stale-proposal rejection), add-task and requeue
  request guards (no conflict ack), import-analysis guard (no resubmit).
  Byte-digest paths that must not change — import plan digests, receipts,
  task `Contract()` hashes, recovery preview token — are untouched.
- `compareBacklog` evidence gains `task_data_changes`: tasks whose typed
  content differs while the contract hash matches (status, files, blockers,
  timestamps, finding tags). Its `Equal` now means full semantic equality;
  the previous contract-only equality mislabeled status-only edits as
  "identical, only the bytes changed".

### AX-018 implementation record

New file `internal/looper/backlog_equivalence.go`: strict parse
(`parseBacklogStrict`/`decodeBacklogStrict`, duplicate keys and trailing
values rejected at any depth), the semantic fingerprint over typed content
with the raw project object canonicalized, `State.acceptedSemantics` (the
persisted `export_semantics` beside `export_hash`, with a saved-backlog
fallback when no export is pending), `classifyBacklog`/`classifyBacklogFile`
(one decision for every guard), and `adoptBacklogBytes` (digest moves to the
observed bytes, file untouched, one `backlog-format` event with both digests).

Guards converted to the decision: startup with retained work (adopts and
resumes), the export guard (proceeds and writes the canonical projection),
the publication guard (no hold sentinel for equivalent bytes), the run-loop
boundary check (adopts instead of pausing dispatch), idle and held refresh
(adopts without moving the baseline or invalidating the plan or review
pointers), the run-recovery consultation guard (keeps the proposal), add-task
and requeue acknowledgements (no conflict), and import analysis (no forced
resubmission). Byte contracts are untouched: import digests, receipts, task
`Contract()` hashes, the recovery preview token, and `export_hash` itself.

Evidence changes: `compareBacklog.Equal` now means full semantic equality
(the old contract-only equality mislabeled status-only edits as identical)
and gains `Data`, reported as `task_data_changes` in the version 2 guard
document and the recovery preview (schema and fixture updated). A
formatting-only edit in the preview now passes the `backlog_contract_changed`
guard with an adoption detail and leaves resume available; the restore choice
stays available and states restoring is optional.

Repairs found while implementing, all pre-existing and masked before:

- The recovery-preview schema check in the test read `docs/...` relative to
  the working directory while every fixture chdirs into a temporary project,
  so every `runPreviewCLI` test silently skipped its schema validation. The
  helper now anchors at the test file like `errorSchema` does.
- Unmasking that exposed three real defects, now fixed: the preview counted a
  retained publication's own verified paths as working-tree conflicts, so the
  flagship "publication applies at resume" case failed its tree guard (the
  comparison now uses the local edits against the accepted tree); clamped
  strings could exceed their own bound in bytes because the ellipsis was
  appended past the cut (`clampString` now cuts inside the bound on a rune
  boundary); and the preview fixtures never produced the real baselines their
  guards describe (a seed commit in `retainedRunFixture`, a staged listing in
  the bounds test, a receipt in the publication fixture).

Verification, 2026-11-06:

- go test ./... passes (431 s serial pass under machine load).
- make test passes end to end: build, go test ./..., go vet,
  install-latest-test, skill-install-test, build-test, runtime-test.py
  (63 tests, including the new live adoption fixture and the updated guard
  fixtures), package-smoke, and skill-regression.
- A focused `go test -race` over the AX-018 and recovery-preview tests
  passes.
- Live-binary evidence: runtime test
  test_formatting_only_edit_resumes_through_adoption kills a controller with
  retained work, rewrites the task file compactly, and observes the resumed
  run adopting the bytes (one backlog-format event naming both digests) and
  finishing; test_guard_documents_report_concrete_differences now proves a
  task-data-only edit still refuses with `task_data_changes` naming the task.

No acceptance criterion was weakened: every guard that refuses on changed
data keeps refusing with the same or richer evidence, and the two fixtures
that pinned refusal for formatting-only edits were updated to the behavior
AX-018 specifies (adoption), not removed.

## AX-021: failure summaries with bounded public evidence, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-021. Worker, verification,
launcher, and resource-cleanup failures must summarize with operation,
tool/agent identity, exit status when available, bounded safe context, and
Looper-owned evidence references; one bounded retrieval path replaces private
session files; the reported cleanup wrapper failure is audited with a stub
and only reproduced behavior is fixed.

The reported failure (papercut pc_01M6NHRQK570WVPEYAE366ES3W): worker failure
events repeated "Tool reported an error" with no exit code, command, or
stderr, so an operator opened a 25 MB raw worker session JSONL to judge
severity, and cleanup errors showed only "cleanup.sh: exit status 1" for
hours. Hypothesis in the report: the generated cleanup wrapper's `set -e`
makes the `[ -d ] && rm` idiom fail on clean paths.

Audit with stubs (internal/looper/failure_test.go
TestCleanupWrapperAuditGuardIdiom drives the exact wrapper cleanResourceLease
generates — `set -e; source "$LOOPER_RESOURCE_CLEANUP_FILE"` — and plain bash
beside it):

- The documented check-before-remove idiom `[ -d path ] && rm -rf path` on an
  absent path does NOT abort mid-script: bash exempts every part of an AND
  list except the command after the final `&&` from `set -e`. The hypothesis
  is not reproduced for the idiom itself.
- The same idiom as the script's FINAL command exits 1 with nothing to remove
  — and plain bash without the wrapper exits 1 identically. The status is the
  script's own, not a wrapper artifact, so no wrapper change fixes it.
- A plain `rm` on an absent path aborts mid-script only under the wrapper's
  `set -e`; plain bash continues and a later success can mask it. Keeping
  `set -e` surfaces failed removals, which is the safer failure.

Conclusion: the wrapper keeps `set -e` and production semantics are unchanged
(same discipline as the 2026-11-04 fixture-tear repair round). What the stubs
did reproduce is the reporting gap: a cleanup retry that can never succeed
reports only "exit status 1", with no exit status as a value, no cause
excerpt, and no evidence route — for hours, because cleanup retries at every
completion and restart. That gap is fixed by the summaries below, and a
cleanup that failed only on already-absent paths now reports the distinct
outcome `cleanup_already_absent` (absent-path errors observed and no other
error class in the bounded excerpt), so it never reads as an exit failure of
the cleanup logic. The lease still stays `cleanup_pending` and keeps
retrying: an absent-path outcome reports what the errors show, never a proof
that every removal happened (a script aborted by `set -e` may have had more
work after the failing line).

Design decisions:

- One lifecycle kind, `failure`, carries every class, so one focused query
  retrieves them all: `looper events --contract v2 --json --kind failure`
  (add `--task <id>` to narrow; the AX-007 task filter matches the identity).
  The payload nests the summary under `failure` beside the identity keys, so
  identity and evidence cannot collide.
- FailureSummary (internal/looper/failure.go) carries operation (worker,
  planning, review, import, bootstrap, consultation — the prompt-budget role
  for agent operations — launch, setup, verify, resource-cleanup), tool (agent
  kind plus resolved binary, or script name; arguments never enter), exit
  status when a process ran, signal when killed, a stable outcome, one cause
  line, and evidence references that stay inside the runtime directory. Every
  field is clamped: context at 2 048 bytes keeping the tail, at most 24 lines,
  evidence at 6 entries.
- Bounds and privacy: the context excerpt is the failing tool's own output,
  sanitized of control sequences and scrubbed of credential shapes (headers,
  bearer and assignment forms, URL user information, sk-/ghp_/AKIA/xox key
  shapes, private key blocks). Agent session streams are referenced as
  evidence and never excerpted, so private reasoning cannot enter a summary;
  tool inputs stay out (the existing worker-activity privacy rule). A 1 MB
  verify log produces the same bounded summary as a small one.
- Writers: agent failures attach their summary to AgentError (Error() text
  unchanged); LaunchError is a carrier for the launch stage. The check
  goroutine cannot journal, so verify() retains the summary as
  checks/<commit>/failure.json beside its logs and the owner journals it when
  consuming the failed result — the record survives even when the journal is
  unread. Worker holds journal at applyFinishedWorker with the attempt
  identity; run-ending failures journal once at the Run boundary unless
  already journaled with their task identity where they happened
  (Engine.journaledFailure). Cleanup failures keep their unchanged
  resource-cleanup-error notice and add the summary beside it.
- CLI mapping (AX-014): a run-ending failure that carries a summary renders
  as agent_failed / launch_failed / verification_failed / cleanup_failed with
  the exit status and outcome in observed, the evidence references, the
  focused query as evidence and a next action, and retry guidance from the
  agent classification. The message keeps the error's own text, so the legacy
  stderr rendering stays byte-identical.
- Live severity (observe.go): "Tool reported an error" gains one bounded,
  scrubbed first line of the tool's own error output (160 characters), so an
  operator reads severity from the journal without the raw session log.

Files: internal/looper/failure.go (new), failure_test.go (new), agent.go,
run.go, integration.go, resources.go, observe.go, errors.go, engine.go;
docs/AGENT-CONTRACTS.md (Failure summaries section), AGENT-CONTRACT-MIGRATION
change log, README (events and cleanup paragraphs), one events-page valid
fixture pinning the failure payload shape, and one end-to-end runtime-test.py
case. cli.go needed no change: the retrieval path is the existing
`events --kind` filter and the v2 error document.

Tests: TestCleanupWrapperAuditGuardIdiom (the stub audit),
TestCleanupFailuresDistinguishAbsentPathsFromExitFailures (outcome 1 vs
permission-exit 4, unchanged notice, leases stay pending),
TestFailureContextBoundsAndScrubs, TestAgentFailureSummaryCarriesExitAndEvidence
(real stub agent exit 1; session stream with a secret stays out),
TestWorkerHoldJournalsFailureSummary, TestVerificationFailuresJournal-
BoundedSummaries (full pipeline: two bounded summaries with identity, exit 1,
scrubbed tail, retained failure.json, one-query page validating against the
published schema), TestLauncherFailureJournalsSummaryAndMapsToErrorDoc
(planning launch: exit status explicitly absent, error document maps the
class and the query), TestWorkerLaunchFailureCarriesTaskIdentity (journaled
once, with attempt identity), TestWorkerActivityToolErrorExcerpt, and the
runtime-test.py end-to-end case. Known fixture variance: two failed checks of
identical candidate commits share one check directory and one failure.json.

## AX-023: execution preflight and the launch description, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-023. `looper preflight` is the
read-only dry run that resolves the execution configuration before agents
launch, and a foreground `looper` run prints one concise launch line before
any controller exists. The implementation lives in
internal/looper/preflight.go; the document is `looper.preflight`
(docs/contracts/schemas/v2/preflight.schema.json, version 2 only for --json,
plain text under both contracts, 8 192-byte budget with a shrink-refit like
the other bounded documents).

Read-only by construction, mirroring the AX-016 discipline: Parse resolves
the settings layers without writing, the saved run opens through
OpenStoreReadonly only when state.db exists, ownership probes the lock
through repositoryOwnedNoCreate (no O_CREATE, no git side effects beyond
rev-parse with optional locks disabled), and executable resolution is
exec.LookPath, which resolves without executing. Nothing spawns an agent, so
no controller, billing usage, or runtime record can appear;
TestPreflightChangesNothing pins the base directory and .git trees byte for
byte across both renderings and asserts the runtime directory, state.db,
controller record, and profile are never created.

Provenance decisions:

- Sources name the layer that won — flag, environment, profile, default —
  and two derivations are explicit instead of guessed: a review agent with
  no value reports `derived` from the coding agent, and an unset model or
  effort reports resolution `provider_default` (the agent binary decides at
  launch; Looper does not resolve the provider default) while a model for an
  agent kind that is not configured reports `not_applicable`. The provider
  default and agent authentication always land in `unchecked`, so an unknown
  default reads as unchecked, never as verified.
- Verification and setup resolve through the precedence the engine applies
  (Engine.capture and execute): explicit configuration, the recovered
  command while the configuration still matches the value it recovered from,
  the saved plan's command, and finally the planner at first run. A detected
  verify candidate (DetectVerifyCommand) rides along as a hint only. Live
  review against Engine.capture found one corner the first cut missed:
  capture replaces a configured value that still equals the recovered-from
  value even when that value is not empty (`c.Verify == r.BeforeVerify` ->
  `c.Verify = r.Verify`), and a recovery that cleared the value hands the
  command back to the plan. The first implementation applied the recovered
  command only when both values were empty. effectiveCommand now mirrors
  capture exactly, and TestPreflightSavedRunCommands pins the matching
  non-empty replacement and the cleared-recovery fallback to the plan.
- Command executables resolve by first word through PATH; shell builtins and
  compound commands stay `builtin`/`unchecked` instead of pretending PATH
  decided them. Missing agent binaries and core tools (git, bash) are error
  findings that exit 1 like doctor; missing command executables, unreadable
  saved state, unreadable startup plans, and a repository a controller owns
  are warnings that exit 0.
- Secrets stay out: command text is scrubbed with the AX-021 credential
  scrubber, the environment section lists recognized names and presence only
  (values never ride along, because an environment value can carry a
  credential), and the sandbox posture is a named mode, never the raw agent
  argument list. TestPreflightOmitsSecrets pins a bearer token redacted and
  the raw-argument vocabulary absent from the document. Live verification
  found one leak the space-separated fixtures missed: in
  `API_TOKEN=Bearer%20sk-...`, the assignment scrubber redacted only the
  `Bearer` value and the `%20` glued a word character in front of `sk-`, so
  no word boundary fired and the raw token entered the document. The bearer
  scrubber now accepts `\s+`, `%20`, and `+` as separators (the token is
  consumed with the scheme word either way); failure_test.go pins the encoded
  shapes and TestPreflightOmitsSecrets pins the encoded form at the preflight
  acceptance level. Two more live probes found argument carriers the
  assignment and header patterns missed: `curl -u deploy:hunter2-secret`
  (a user flag, not an assignment) and `-H "X-Api-Key: abcdef123456789"`
  (the keyword class stopped at hyphens). The keyword class now allows
  hyphens (`API[-_]?KEY` and `[A-Z0-9_-]*` surrounds), and a user-flag
  scrubber redacts `-u`/`--user`/`--username` values that carry a colon while
  leaving colonless values (`git push -u origin main`) and following URLs
  alone; failure_test.go pins both carriers and both non-credentials, and
  TestPreflightOmitsSecrets pins both carriers at the preflight acceptance
  level.

The launch description: `looper run` prints one line (agents with resolved
binaries, model/effort, jobs, checks, verify and setup with sources, once,
mode) after the first-run form and before NewEngine, so it precedes every
controller, bootstrap, and agent. Version 2 JSON gets the same facts as one
leading NDJSON `launch` event; the legacy --json stream is untouched for
byte compatibility. TestRunEmitsLaunchDescriptionBeforeExecution drives Main
against a held lock: the launch event is the first stdout line and the
structured error document the last.

Contracts: schemas/v2/preflight.schema.json with two valid and two invalid
fixtures; commands.json and clientCommands list `preflight`; the command-map
row and a "Preflight" section in docs/AGENT-CONTRACTS.md; a change-log row
in docs/AGENT-CONTRACT-MIGRATION.md; README documents the command. Parse
gains the command name, usesProfile includes preflight (a corrupt profile
fails the preview exactly as it fails the start it previews), and
commandFromArgs names it in error documents.

Tests: preflight_test.go covers the no-mutation proof, provenance layers
(profile below environment below flag; derived review agent), missing tools
(error finding, exit 1, request and source named), provider defaults
(unset -> provider_default + unchecked; explicit -> configured; unused ->
not_applicable), secret omission, saved-plan and recovered-command command
provenance, command-executable states, the command contract (legacy --json
refusal names the versioned document; plain under both contracts), the
ownership and unreadable-state warnings, and the launch description in all
three output modes.

## AX-024: executable identity accurate during installs, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-024. Keep executable
identity accurate when installers build and replace binaries: reuse the
existing stamp and Go VCS machinery, keep unknown identity for stripped
sources, never borrow a revision from the repository the executable runs
against, display client/controller differences, and warn when an installer
replaces a binary in live use. No restart and no install happened as part
of this task; every fixture installs into a sandboxed prefix.

What existed and what the task added:

- Identity precedence was already correct in currentBuild (build.go):
  explicit ldflags stamps win, Go VCS metadata is the fallback for direct
  builds, and the revision defaults to unknown. Two properties were
  unpinned and are now guarded by unit tests: an explicit `unknown` stamp
  is a statement that wins over any embedded VCS revision (an archive
  extracted inside an unrelated repository still reports unknown — a live
  probe confirmed Go would otherwise embed the enclosing repository's
  revision and modified flag), and BuildRevision/BuildModified as package
  variables allow the override rules to be exercised in-process
  (TestExplicitStampsWinOverEmbeddedMetadata).
- Client/controller differences were already rendered in compact status
  (builds, match, and the keeps-its-build note). `looper version --contract
  v2` (plain) now states the difference too: after the controller line it
  prints "Builds differ: the running controller keeps its original build
  until it restarts." when the recorded build differs from the client. A
  controller record without a build cannot prove a difference and stays
  silent (unknownControllerBuild). The version 2 capabilities document is
  unchanged; it already carries both builds for comparison
  (TestVersionSummaryNotesControllerBuildDifference).
- install.sh gained warn_live_destination: before replacing
  $BIN_DIR/looper it resolves the destination's physical path, scans
  /proc/<pid>/exe (stripping the "(deleted)" suffix a previous replacement
  leaves), and warns with the live process ids plus the statement that
  running controllers keep their original build until they restart. The
  warning is read-only, so --dry-run shows it too. The scan only names
  processes whose executable is the destination; the installer cannot see
  project runtime directories, so any process running that binary is the
  honest signal. scripts/install-latest.sh documents the identity behavior
  in its help (archive builds report revision unknown; the installer warns
  for live destination use).

Fixtures:

- scripts/build-test.py gained an end-to-end identity phase: it clones the
  repository at committed HEAD, builds the real command in five states
  (stamped repository build, direct go build on VCS fallback, shallow
  clone with the dev.g stamp, dirty tree with modified=true, and a
  metadata-free source copy placed inside an unrelated repository), runs
  every binary from inside that unrelated repository with a minimal
  environment, and asserts each reports exactly its build-time identity —
  including revision != the unrelated repository's HEAD. The version 2
  capabilities document is checked for the same client build. The phase
  builds committed HEAD on purpose: identity comes from Git state, which
  the candidate changes never alter.
- scripts/install-bin-test.py (new, added to make test) drives the real
  install.sh from a Homebrew-shaped package with a stub binary: replacing
  a live destination warns, names the pid, still installs, and the live
  process survives on its original build; --dry-run warns without touching
  the file; an unused or missing destination installs without the warning;
  HOME and LOOPER_USER_PREFIX stay sandboxed (the T056 pattern).
- scripts/install-latest-test.py gained the release-path case: the
  downloaded archive's inner install.sh warns for a live destination, the
  running process keeps running, and the stub replaces it.

docs/release.md gained an "Executable identity" section recording the
precedence rules, the unknown stamp as a statement, the shallow dev.g
behavior at the binary level, the run-time rule (identity never comes from
the project repository the executable operates on), and the installer
warning.

Verification, 2026-11-06: go test ./... passed (528 s under load); the
four installer/build python suites passed; make test passed end to end
including runtime-test.py, package-smoke, and skill-regression.

## AX-025: saved-run discovery and searched-path reporting, 2026-11-06

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-025. Add bounded run listing
within the resolved configured base directory, with project roots, retained
sessions, last known outcomes, ownership freshness, build evidence, and
explicit selection hints. No-run errors name the resolved project root, task
path, and searched base/runtime location. Never scan private agent session
directories. Acceptance: multiple roots/base overrides, missing state,
unreadable records, stale metadata, and large run counts produce bounded
actionable results without starting, stopping, or mutating runs.

What shipped:

- New command `looper runs [--limit N] [--json]` in internal/looper/runs.go,
  served like preflight and the recovery preview: plain text renders under
  both contracts, `--json` selects the version 2 `looper.runs` document,
  and legacy `--json` refuses with the versioned invocation. `--limit`
  bounds the page (default 20, at most 100; usage error above that with a
  run-listing action — there is no `--full` export for a bounded listing).
- The scan reads only the resolved base directory (LOOPER_BASE_DIR, default
  ~/.looper) and only directories named `<project>-<hash8>` that
  projectPaths could derive from a root and that hold a `runtime/` child.
  Everything else under the base is counted as skipped and never opened;
  private agent session directories live outside the base and are never
  touched. The scan itself is bounded (runsScanMax 4096 entries) and states
  truncation in `searched.scan_note`.
- Each entry: project root and task path from the saved state with
  root-existence, head/branch, retained work (bounded task ids plus the
  complete count), backlog counts, session count, last known outcome
  exactly as recorded (sessions table row plus the matching shutdown event
  with reason and exit code), ownership freshness, build evidence, and the
  exact `cd <root> && looper ...` selection command (plus the recovery
  preview for retained runs). A root that cannot be read stays absent
  rather than guessed; a root that no longer exists says so.
- Ownership freshness is controller metadata plus process liveness:
  owning / stale / stopped / unknown. A clean shutdown removes its own
  controller.json, so stopped is the normal end state; stale names a
  controller whose process is gone. Build evidence survives the
  controller's own record through the newest `session` event, which
  beginSession writes with the controller identity.
- Ordering is newest activity first (state.db mtime, else controller.json
  mtime, else runtime mtime; name breaks ties), the page is bounded, the
  8 192-byte budget may shrink it further, and `limits` states the bound
  that applied with `omitted.runs` counting the rest. An empty base is a
  bounded result with a start hint (exit 0); an unreadable base is
  `base_unreadable` (exit 3). Missing state, unreadable state, and
  unreadable metadata stay entries with their reasons.
- No-run errors across the CLI now name the searched locations (AX-025):
  runNotFoundForRun (errors.go) enriches run_not_found with the runtime
  state.db path, the base directory, the project root, and the task file,
  plus `looper runs --contract v2 --json` as a discovery next action.
  Wired into status, stop, inspect (legacy and compact), and the recovery
  preview. attach/add-task/add-plan keep their deliberate no-path
  "no active run" errors. Legacy stderr text and exit codes are unchanged.

Read-only proof beyond tests: `collectRunsEvidence` only Stats, ReadDirs,
and opens stores through read-only connections. One real defect surfaced
while pinning this: a plain `mode=ro` SQLite attach to a cleanly closed WAL
database materializes `state.db-wal` and `state.db-shm` beside it, so the
first listing of a stopped run created two files in that run's runtime
directory (the probe is recorded in runs_test.go's mutation snapshot).
Discovery now opens runs without a live controller through
OpenStoreImmutable (`mode=ro&immutable=1`, added beside OpenStoreReadonly in
view.go): a fully checkpointed database reads identically and creates
nothing. A live controller, or a leftover write-ahead log a crashed
controller left, still uses the through-WAL read because those sidecars
belong to that run's own recovery. Verified live against the operator's
real base directory: seven runs listed, two live controllers reported
owning, and `find ~/.looper -type f | md5sum` identical before and after.
Pre-existing commands (status/inspect on a stopped run) still take the
sidecar-creating path; that is older behavior outside this task's surface
and worth its own finding if it matters.

Contracts: schemas/v2/runs.schema.json with two valid and two invalid
fixtures; commands.json and clientCommands list `runs`; the command-map row
and a "Run discovery" section in docs/AGENT-CONTRACTS.md; a change-log row
in docs/AGENT-CONTRACT-MIGRATION.md; README documents the command; help
lists it and extends the --limit description.

Tests: runs_test.go covers multiple roots sharing one base with a
no-mutation snapshot (file hash before/after), current-project marking,
retained work and last-outcome evidence, stale/owning/unknown controller
records, missing and unreadable state with skipped-entry accounting, the
private-directory scan note, bounded pages with honest omission counts and
newest-first order under distinct activity stamps, --limit bounds and
refusals, the command contract (legacy --json refusal, plain under both
contracts, invalid profile never blocks, no runtime directory created),
no-run errors naming all four locations for status/stop/recovery/inspect
with the legacy stop text pinned, and the unreadable-base error.
Test-hygiene note: an early revision of runs_test.go parsed two fixtures
without sandboxing LOOPER_BASE_DIR and wrote one profile under the
operator's real base; the stray directory (~/.looper/001-c947b817,
containing only runtime/profile.json with "{invalid") was removed and every
test now sets a sandboxed base before parsing.

Verification, 2026-11-06: `make test` passed end to end (go test ./..., go
vet, the four installer/build python suites, runtime-test.py 64/64,
package-smoke, skill-regression) and a focused `go test -race` over the
runs, no-run-error, and recovery-preview mutation tests passed. One earlier
full `go test ./...` run failed TestOverdueReviewSurvivesCancellationAndRestart
(review_recovery_test.go:173, final 5-second engine budget); it failed
identically on a clean baseline worktree at 579f228 and passed inside the
later make-test run, so it is a load-dependent budget flake that predates
this task. Reported as a follow-up rather than patched out of scope.

## T100: legacy status document regains its frozen shape, 2026-11-06

Diagnosis. AX-018 added `State.ExportSemantics`
(`json:"export_semantics,omitempty"`, types.go) and the engine sets it on
every export, bootstrap, refresh, and legacy import. The legacy status
document embeds `*State` inline (statusReport, observe.go), so `looper
status --json` — and `status --contract v2 --full --json`, which serves the
same complete document — emitted the fingerprint while
docs/contracts/schemas/legacy/status.schema.json sets
`additionalProperties: false` without that key: the live document failed
its own recorded schema and the goal's byte-compatible `--json` promise.
The frozen-shape guard could not catch the leak because contractScenario
saved a state without the fingerprint, so `omitempty` hid it.

Decision. Omit the field from the projection rather than bless it in the
schema. The guide (AGENT-CONTRACT-MIGRATION.md, "Changing a contract
shape") permits a legacy-shape addition only for a controller feature that
cannot wait; the fingerprint is internal equivalence machinery, so the
document keeps its frozen shape. statusReport now reports a shallow copy of
the state with the fingerprint cleared; `omitempty` then leaves the key
out, and every other key keeps its bytes and order. A `json:"-"` shadow
field was tried first and does not work: encoding/json drops the dash-tagged
field from candidacy, so the promoted field still wins.

Guard. contractScenario now saves a live-like state with
`ExportSemantics: "semantics-fingerprint"` (every engine-exported state
carries one since AX-018), and TestLegacyStatusOmitsExportSemantics pins
the omission by name. With the fix reverted the guard fails with
`$.export_semantics: is not an allowed property` on both status documents,
which proves the strengthened guard catches the original defect.

Change log. The AX-018 row's claim "Adoption changes no operator-visible
document" was false for status --json as shipped; it now says so and points
at the new `status` (legacy complete document) row, which records the
breach, the repair, and the caller impact.

Verification, 2026-11-06: every step of `make test` passed with the change —
`go test ./...`, `go vet ./...`, the four installer/build python suites, and
`scripts/runtime-test.py` 64/64 standalone on both this tree and a clean
HEAD extract — but no single `make test` invocation completed green: three
runs each flaked one different runtime-test.py timing test (a 40-second
subprocess timeout at load average 5.9 while cargo and go builds ran, then
`test_interrupt_during_input_wait_returns_130`, then
`test_lock_and_interrupt_resume`). Each flaky test passes in isolation, and
the suite passes standalone on a clean HEAD extract too, so this is the
same load-dependent e2e flake family AX-025 recorded, not an effect of this
change: the diff touches one JSON projection function no worker, guard, or
signal path calls.

Live comparison of three builds against one seeded saved run (state carrying
fingerprint 71368699…, scratch dirs under the run resource prefix): the HEAD
build emits `export_semantics` and the repo validator rejects the document
with `$.export_semantics: is not an allowed property`; the fixed build and a
pre-AX-018 build (75154dd~1) both validate and differ only in
`observation.observed_at`, the per-call clock — same key set, same values.
The v2 compact status route is unaffected. Scratch seeders were temporary
test files and are removed; cleanup for the scratch directories is
registered in the run's cleanup file.

### Repair round, 2026-11-06

The first verification failed on
`TestRunsOrderSurvivesEqualActivity` (runs_test.go), not on the T100 diff.
That AX-025 test claims to "hand-build the runtime directories with equal
stamps", but three `MkdirAll` calls carry three separate nanosecond mtimes;
the listing stamps a run without state or controller metadata from its
runtime directory's mtime (runs.go `collectRunRecord`), so when the stamps
differ the newest-first sort wins before the name tie-break runs and the
creation order (mid after alpha, newest first) fails the assertion. The
flake reproduced 5 times in 100 isolated runs at HEAD. The test now pins
one shared mtime with `os.Chtimes` before listing, so the equal-activity
premise holds by construction; 300 isolated runs pass. Nothing the test
observes changes: the stamp feeds only the ordering, and the ownership
freshness reads a controller file the scenario never writes.

This round re-verified the T100 fix live with the built binary against a
seeded saved run whose state carries a fingerprint: legacy `status --json`
emits no `export_semantics` and validates against the frozen legacy schema,
`status --contract v2 --full --json` and the compact v2 document omit the
key too, and the saved state keeps it. One full `make test` invocation
completed green (Go suites, vet, the four python suites, the 64-test e2e
suite at 343 s, package smoke, skill regression); the probe test was
temporary and is removed, with the durable guards in compatibility_test.go.

## T098: byte-level fixtures for the legacy JSON commands, 2026-11-06

Diagnosis. The UI plan requires comparing deterministic legacy `--json`
fixtures byte for byte with fixed times and identifiers (docs/UI-PLAN.md,
"Interface and compatibility"). AX-001's guard compares structure only
through docs/contracts/fixtures/legacy/*.shape.json, so a scalar whose
textual form changes (a timestamp format, a float layout) keeps its shape
and passes. No test in internal/looper or internal/ui compared JSON output
bytes.

Design. Four full example documents are recorded and compared byte for
byte: status, inspect, doctor, and the legacy NDJSON event stream, as
docs/contracts/fixtures/legacy/{status,inspect,doctor}.bytes.json and
events-ndjson.bytes.jsonl. Determinism needs three injections, each a
package variable with production behavior unchanged: `wallClock`
(internal/looper/clock.go) replaces time.Now at the eight sites the
documents read — store open (recorded_since), event and check inserts,
observed_at, worker output age, and the timing/statistics reads in cli.go
and observe.go; `currentBuild` becomes a variable so the observation's
executable identity is fixed; and the scenario enters its temporary
directory so every path a document names is a short relative identifier
(the store lives under a relative base directory and its absolute path
never enters a document). GIT_CEILING_DIRECTORIES stops doctor's
headDetail git probe from discovering a repository around TMPDIR, and the
process sidecar pins a dead PID whose identity can never match, so
`running: false` holds on any machine. The scenario observation instant is
half a second past the minute, so the two timestamp formats in the
documents (RFC 3339Nano and RFC 3339) both show distinguishing text.

Guard. TestLegacyContractBytesAreFrozen produces each document through the
production path, validates it against the frozen legacy schema, validates
the recorded file too, then compares bytes.Equal; a failure names the
offset and a bounded window of the first difference.
TestLegacyByteFixturesStayDeterministic builds the scenario twice and
requires identical bytes, so a machine-dependent leak fails at record time
instead of for the next runner. The existing -update-contract-fixtures
flag re-records the byte fixtures beside the shapes. .gitignore's global
`*.jsonl` needed one negation so the NDJSON fixture is a tracked artifact.

Live acceptance, 2026-11-06. Two formatting-only mutations were applied
and reverted: observed_at switching RFC3339Nano to RFC3339 (scalar format,
structure unchanged) and the status encoder gaining SetIndent. Each failed
TestLegacyContractBytesAreFrozen at the exact offset while
TestLegacyContractShapesAreFrozen still passed, which is the gap this task
closes. The recorded documents validate against
docs/contracts/schemas/legacy/ on every run of the guard (output and
recorded file both).

Verification, 2026-11-06. One full `make test` invocation completed green
with the change: `go test ./...`, `go vet ./...`, the four installer/build
python suites, `scripts/runtime-test.py` 64/64 at 207 s, package smoke, and
skill regression. The byte guard also passed eight isolated runs and three
in-package repetitions. An earlier `go test ./...` invocation failed
`TestImportAtCompletedCheckBoundary/drain` once ("no event containing
'Checking T001'", import_boundary_test.go:80); it passed isolated in the
candidate tree and in three baseline runs on a pristine HEAD extract, and
the full internal/looper suite passed on the next invocation, so it is the
same load-dependent budget family T104 records, not an effect of this
diff, which touches no engine path (wallClock defaults to time.Now and
currentBuild's body is unchanged). Reported as a follow-up.

## T099: the interrupted suite must not orphan the import-crash helper, 2026-11-06

Diagnosis. TestPlanImportCrashHelper ends in an endless sleep because the
parent kills the process at the durable crash boundary
(import_recovery_test.go). When a runner kills the suite binary instead
(race timeouts, host load kills — both in this project's history), neither
the parent's deferred Process.Kill nor its CommandContext cancellation
runs, and the helper sleeps forever holding its flock, its store, and its
log descriptors; the recorded incident survived two hours as a reparented
PID-1 child. A first design that watched `os.Getppid()` captured at the
start of the wait failed the live acceptance and exposed the real race: a
suite killed while the helper is still setting up leaves the helper
already reparented, so the wait captures parent 1 and then watches init
for as long as the machine lives.

Design. Both signals come from the spawner through the environment, which
survives any timing: `LOOPER_IMPORT_CRASH_PARENT_PID` names the process to
watch (withEnvParent replaces an inherited name so a helper chain never
watches a grandparent), and `LOOPER_IMPORT_CRASH_DEADLINE` caps the wait
at five minutes no matter what the watch sees. crashHelperHalt then polls
every 250 ms and ends on either signal: Getppid is a live syscall on
Linux, so a parent that dies leaves the helper reparented and the
comparison fires within one poll, whatever later happens to the parent's
pid; the kill(pid, 0) probe only ends the wait early on a clean miss,
because a reused or zombie parent pid still reads as alive. The fallback
without an env parent (current ppid) keeps manual invocation working; a
parent that died before entry degrades that case to the deadline, which
both spawn sites prevent by naming themselves.

Guard. TestPlanImportCrashHelperEndsWithItsDeadSuite kills the direct
parent without killing this test binary: it starts
TestPlanImportCrashParentShim, which spawns the real helper the same way
the recovery test does and reports its pid, then waits through the same
bounded halt so the shim itself cannot be orphaned. The test kills the
shim, requires the helper to end within fifteen seconds, and then reopens
the engine to prove the self-exit lost nothing a kill would have lost:
the held import still applies with one receipt and T002.

Live acceptance, 2026-11-06. Red: on a pristine HEAD extract with only the
new test added, the helper stayed past its fifteen-second window (the test
failed naming pid 1907348) and the orphan matched the incident signature
exactly — PPid 1, state S, the deleted-boundary hold — until killed by
hand. Green with the fix: the orphan test passes in 0.65 s. Four
interrupted suite runs (kill -9 of go test and the suite binary while the
helper was mid-flight) each left the helper ending itself within 0.3 s of
the suite's death and no looper.test processes behind; a -race run of the
import family was clean too.

Verification, 2026-11-06. One full `make test` invocation completed green
with the change.

Repair, 2026-11-06. The combined verification then failed `make test`:
the internal/looper package panicked at go test's default ten-minute
budget (600.050 s) with TestVerboseEmitsExactlyOneConfigEvent mid-fsync
in OpenStore, tests still advancing — the suite is fsync-bound and runs
492-536 s clean here, so a loaded host (load average 7-8 of 8 during the
check) stretches it past the default and aborts the whole verification.
The recipe carried no explicit -timeout, the same defect class T007
fixed for git operations with LOOPER_GIT_TIMEOUT_SECONDS. The Makefile
now sets the panic budget explicitly (GO_TEST_TIMEOUT ?= 30m) for both
`make test` and `make race`; a suite that stops making progress still
fails at the bound. This also removes one of the recorded triggers of
the interruption this task fixes: a race-suite timeout kill is exactly
what used to orphan the crash helper, and the 10 m default produced
those kills on load. The T104/T106 in-test budget flakes are a different
failure mode and stay tracked where they are.

## T101: the compact inspection keeps its published byte budget, 2026-11-06

Requirements: the AX-005 promise in docs/AGENT-CONTRACT-MIGRATION.md
(inspect-compact row) — "the emitted document is always valid JSON at or
under the budget" with the budget documented as 8 192 bytes — and the
limits block's own statement, which must never report a bytes_budget the
returned document exceeds.

Diagnosis. The fit ladder clamped raw string bytes while the CLI encodes
with json.Encoder's default HTML escaping, where `&`, `<`, and `>` each
become six bytes (`&`, `<`, `>`), control characters and
invalid UTF-8 escape too, and fitInspectDocument returned the last fit's
document unconditionally when nothing fit. Reproduced in this worktree
with a saved state whose task title, details, unblock_when, eight-entry
tags/files/dependencies lists, blockers, and two attempts' feedback are
all ampersands: the per-fit sizes ran 23 519 / 22 092 / 19 150 / 15 794 /
13 477 / 11 954 / 8 999 bytes, so no fit landed under 8 192 and the CLI
emitted 8 999 bytes while limits reported bytes_budget 8192. A second,
smaller inaccuracy lived in the same document: on `--checks-after` pages
the evidence entry for the newest verification artifact named the newest
row of the fetched page, which a forward page can leave far below the
task's newest row.

Design. Every bound the compact inspection applies now counts emitted
bytes, not raw bytes.

- internal/looper/errors.go gains the shared model: jsonEscapedLen
  measures a string exactly as encoding/json emits it (HTML escapes,
  quote, backslash, the two-byte `\b`/`\f`/`\n`/`\r`/`\t` forms, the
  six-byte `\u00XX` forms, the JavaScript line separators, and one
  `�` per invalid UTF-8 byte), jsonPrefixLen and jsonSuffixStart
  walk rune-aligned cuts, and clampJSONString bounds a string so the
  encoder writes at most the bound for it. clampJSONString is a drop-in
  for clampString — the escaped length never falls below the raw length,
  so the published string_max remains a true raw bound as well — and it
  never empties a non-empty string, so the schema's minLength 1 fields
  stay valid. A differential test compares the model against
  json.Marshal over every byte value, multibyte text, the line
  separators, and invalid UTF-8.
- The inspect fit ladder clamps with clampJSONString, and excerptOf
  bounds the emitted size of its head-marker-tail text while still
  reporting the complete recorded byte count and the truncated flag.
- Two strings the ladder never bounded before are bounded now: the
  attempt phase, and the timing report's task identifier (clamped at
  render time with the fit that applied, instead of a fixed 256-byte
  clamp applied before the fit was known).
- The ladder gained a terminal fit (stringMax 8, excerptMax 16, one
  attempt, one check, one log, no lines). At that fit every string is a
  single rune at worst, so the document is structure alone: its size is
  fixed by the contract's fields, not by the recorded content.
  TestInspectTerminalFitBoundsAnyContent renders the escape-heavy
  fixture at that fit across 2/25/100 attempts and three page sizes and
  keeps it under the budget, which is the guarantee for any content,
  because no recorded byte can reach past a bound of one rune.
- Route commands bound the identifier they embed by emitted bytes too
  (inspectRouteIDOk), so a 64-ampersand identifier cannot turn five
  route commands into two and a half kilobytes; the 400-character
  adversarial identifier still drops its routes as before.
- The newest verification artifact comes from the task's newest check
  row: a forward page takes its own one-row tail read, and a tail page
  reuses its last row (ChecksPage sorts merged chunks, so a tail's last
  row is the task's newest).

Effect on ordinary documents: none measurable. Escaping never shrinks a
string, so plain-ASCII content clamps exactly where it did before; only
escape-heavy text is cut harder, which is the point. The AX-005 fixture
suite (25 attempts, 90 KB feedback, 125 checks) still passes unchanged.

Out of scope, recorded for follow-up: preflight's budget overflow is
already tracked as T102 (unclamped binary fields plus the same escape
expansion). The other bounded documents — status-compact, runs, and the
recovery preview — still clamp raw bytes; a probe with escape-heavy
content shows the status ladder absorbing it (per-fit 22 302 / 16 918 /
9 404 / 4 518 / 2 663 / 1 405 bytes against its 8 192 budget, because
its terminal fit drops collections entirely), but none of them has the
one-rune terminal guarantee the compact inspection now has. The shared
clampJSONString exists for that audit.

Verification, 2026-11-06. New tests: TestInspectCompactBoundsEscape
ExpandedContent (the CLI returns one schema-valid document under budget
with every field escape-heavy and every list full, its limits budget a
true statement about the emitted bytes, and the plain rendering stays
readable and bounded), TestInspectTerminalFitBoundsAnyContent (the
terminal fit and the chosen document stay under budget for the
escape-heavy fixture at three history sizes and three page limits),
TestInspectEvidenceNamesNewestVerificationArtifact (a `--checks-after 0
--limit 1` page still names the task's newest artifact, and the bare tail
agrees), TestClampJSONStringMatchesEncoder and
TestExcerptOfBoundsEscapedLength (the length model and the excerpt bound,
checked against the encoder itself over every byte value, multibyte text,
the line separators, and invalid UTF-8 — this is what caught go1.22's
two-byte `\b` and `\f` escapes). The existing inspect family passes
unchanged, including the paging walk and the adversarial-identifier case.

Live before/after, 2026-11-06, with the built binary against one real
saved run (a stub-agent once-run whose saved state was then rewritten
with ampersand-heavy content: 8 000-byte details and feedback, nine-entry
lists, two heavy attempts). The unmodified HEAD binary emitted 9 916
bytes while its limits reported bytes_budget 8192, and on a
`--checks-after 0 --limit 1` page its evidence named
`checks/check-00/verify.log`, the fetched page's row. The fixed binary
emitted 7 559 bytes with a true budget, and the same page's evidence
named `checks/check-01/verify.log`, the task's newest artifact.

Suites, 2026-11-06. One full `make test` completed green: go test
./... with the 30-minute budget the Makefile now sets (the internal
package ran 549 s; an earlier direct `go test` invocation without it
panicked at go1.22's default 600 s under a load average of 8, the same
fixed-budget-versus-load class T099 records), go vet, the three installer
suites, build-test, package-smoke, skill-regression, and runtime-test.py
64/64. A full `go test -race` of internal/looper (691 s) reported no data
race and failed only TestImportAtCompletedCheckBoundary/drain ("no event
containing 'Checking T001'"), which passes isolated under race and is the
load-dependent family NOTES already records for that test and T104; this
diff touches no engine path.

## T102: preflight budget holds for any configuration, 2026-11-06

Requirements: backlog T102 (`looper:finding:preflight-budget-unclamped-binary-fields`).
AX-023 publishes the preflight document with an 8 192-byte budget, so every
string in it must be bounded and `limits.bytes_budget` must be a true
statement. The finding named three defects in internal/looper/preflight.go:
the binary probes built their fields outside the render clamp, the fit ladder
ended after two fits and returned the last one regardless, and readSavedRun
treated every os.Stat error as an absent store.

What the fix changed, mirroring the T101 inspection discipline:

- probeBinary and probeCommand take the render clamp. Requested, Resolved,
  and Tool are content a caller or the filesystem supplied — a 9 000-character
  CLAUDE_BIN value, a resolved path beyond the bound, a command's first word —
  so all three clamp; the PATH resolution itself still sees the true value,
  because LookPath resolves the request, not the report. The git and bash
  probes in findings clamp through the same closure.
- The render clamp is now emitted-byte based: `preflightClampOf(fit)` wraps
  the shared clampJSONString plus the AX-021 scrubber, replacing the raw-byte
  clampString the closure, modelSetting, and preflightCommandOf used (the
  latter two also carried a hard 256 that ignored the active fit, eroding the
  terminal bound). Escape-heavy values — `&` costs six emitted bytes — now
  shrink with the ladder instead of expanding past it.
- The ladder gained preflightTerminalFit {stringMax 8, findingsMax 8}: every
  content-derived string is one rune at worst, so the document is structure
  alone. The strings the schema pins (agent names, sandbox modes, sources,
  states, severities, codes) are fixed literals that never pass through the
  clamp — clamping "approvals-and-sandbox-bypassed" at the terminal fit would
  have broken the schema enum — so every fit renders a schema-valid document.
- readSavedRun distinguishes absence from unreadability: only os.IsNotExist
  means no saved run. Any other stat failure (an unreadable runtime directory,
  a symlink loop) keeps its error, which surfaces as the existing
  state_unreadable warning while the recovered-command and saved-plan layers
  report the planner, instead of the silent drop the finding described. The
  warning message clamps with everything else, so a long error path cannot
  overflow through the finding.

Live before/after, 2026-11-06, both binaries built from this tree (the
baseline from HEAD via git archive) against one scratch git project:

- CLAUDE_BIN set to 9 000 characters: the baseline returned a 23 419-byte
  document (the finding measured 23 436 at 579f228) whose
  agents.coding.binary.requested carried all 9 000 characters while limits
  reported bytes_budget 8192 and string_max 96 — the ladder had already
  shrunk twice and returned the last fit anyway. The fixed binary returned
  6 263 bytes at the first fit, requested clamped to 254 characters.
- Escape-heavy values everywhere (CLAUDE_BIN, verify, and setup built from
  `amp&<>\x01` cycles): the baseline returned 40 374 bytes with requested at
  7 200 emitted bytes; the fixed binary returned 7 191 bytes with every
  content-derived field inside its stated bound. The plain rendering stayed
  readable at 2 418 bytes.

Tests, 2026-11-06. New in preflight_test.go: TestPreflightBoundsBinaryFields
(the oversized, escape-heavy, long-resolved-path, and command-word cases
through the CLI, each schema-valid and at or under the budget the helper
asserts), TestPreflightBoundsEscapeExpandedContent (the whole document
escape-heavy — binaries, models, commands, nine startup plans — with
`limits.bytes_budget` checked as a true statement and the plain rendering
bounded and readable), TestPreflightTerminalFitBoundsAnyContent (the terminal
fit rendered directly against an adversarial configuration with a saved run
carrying escape-heavy plan and recovered commands stays under budget and
schema-valid, and the ladder's chosen document fits), and
TestPreflightUnreadableStatePath (an absent store stays a clean no-saved-run
answer; a state path whose stat fails for another reason — a symlink loop, so
the behavior is user-independent — keeps the state_unreadable warning and the
commands report planner). The existing preflight family passes unchanged,
with probeCommand's direct-probe call sites gaining the clamp argument.

Out of scope, already tracked: the launch line's command provenance is T103,
and the remaining bounded documents (status-compact, runs, recovery preview)
are T109; the launch line embeds an unclamped resolved binary path and joins
that audit's vocabulary.

Suites, 2026-11-06. One full `make test` completed green (exit 0) with the
candidate changes: go test ./... under the 30-minute Makefile budget, go vet,
install-latest-test, skill-install-test, install-bin-test, build-test,
runtime-test.py 64/64, package-smoke, and skill-regression — on a host also
carrying another session's cargo test, so the load-dependent families held. A
targeted `go test -race` over the preflight, clamp, and inspect-bound families
passed with no data race.

## T103: the launch line reports resume command provenance, 2026-11-06

Requirements: backlog T103
(`looper:finding:launch-line-command-provenance`). AX-023 states the launch
facts printed before foreground execution are the same facts preflight
publishes, and the contracts doc names the layers that can supply verify and
setup: flag, environment, profile, the saved plan, a recovered command, or
the planner at first run. The line resolved both commands from the
configuration alone — effectiveCommand received before='', recovered='',
planValue='' — so a resume run reported "verify planner-chosen [planner]"
and "setup none [none]" while Engine.capture applied a recovered command to
every check and the saved plan supplied the rest. Preflight on the same
state reported the truth, because runPreflight reads the saved run
read-only before building the document; the launch line prints before
NewEngine and never performed that read.

What the fix changed, in internal/looper/preflight.go:

- savedCommandLayers(s *State, verify) extracts the three saved-run layers
  of one project command — the value a recovery overrode from, the
  recovered command, and the saved plan's value. preflightCommandOf now
  calls it instead of inlining the same reads, so the document and the
  launch line share one copy of the precedence inputs.
- launchDescription reads the saved run through readSavedRun(dir) — the
  same read-only open preflight performs; a missing store is not an error,
  and no runtime directory or state record is created — and passes both
  commands' layers to effectiveCommand. The plain line, the version 2
  launch event's data (verify, verify_source, setup, setup_source), and the
  preflight document now name the same layer for the same state. A saved
  run that cannot be read supplies no layer, matching the preflight
  fallback that reports the planner with its state_unreadable warning; the
  run the line describes then fails at NewEngine's own store open, so the
  momentary planner wording is followed by the real error document.

Live before/after, 2026-11-06, both binaries built from this tree (the
baseline from HEAD via git archive) against one scratch git project whose
saved run carries RecoveredCommands{Verify: 'make recovered-verify', Setup:
'make recovered-setup'} and a saved plan {Setup: 'make plan-setup', Verify:
'make plan-verify'}, with the repository lock held so the run stops after
startup:

- Baseline: preflight printed "Verify: make recovered-verify [recovered]"
  while the launch line printed "verify planner-chosen [planner] | setup
  none [none]" — the finding, reproduced verbatim.
- Fixed: the launch line printed "verify make recovered-verify [recovered]
  | setup make recovered-setup [recovered]", and the version 2 launch
  event's data carried the same values and sources. An explicit
  LOOPER_VERIFY_COMMAND outranked both saved layers ([environment]), and a
  fresh project with no saved run kept the "verify planner-chosen
  [planner] | setup none [none]" wording byte for byte.

Tests, 2026-11-06. New in preflight_test.go:
TestForegroundLaunchDescriptionCommands pins the whole ladder through the
public helpers — no saved run keeps the planner wording and creates no
runtime directory, the saved plan alone supplies both commands [plan], a
recovered command applies [recovered] and the line agrees with the preflight
document on the same state, the version 2 launch event data carries the
same facts, an explicit environment value wins [environment], a recovery
that replaced exactly the configured value reports the recovered command,
and a recovery that cleared it hands the command back to the plan. Copied
onto the unfixed baseline source, the test fails on its first plan-layer
assertion with the finding's exact line, so it guards the regression.

Docs, 2026-11-06. docs/AGENT-CONTRACTS.md's preflight launch-line bullet now
states the read and the precedence it resolves; docs/AGENT-CONTRACT-
MIGRATION.md gains the dated behavior-change row; README.md's preflight
paragraph notes the resume behavior. No schema changed — the launch event
rides the generic NDJSON stream and its data keys are unchanged; only their
values on resume runs became correct.

Out of scope, already tracked: the launch line still embeds an unclamped
resolved binary path and unclamped command text; that bound belongs to the
T109 emitted-byte audit of the remaining documents.

Suites, 2026-11-06. The first `make test` attempt failed
TestOverdueReviewSurvivesCancellationAndRestart
(review_recovery_test.go:173, the final 5-second engine budget) at load
average 10-15 while another session's cargo test ran; it failed identically
on a clean HEAD baseline archive under the same load and is the
fixed-budget-versus-load flake AX-018 and T100 already record. After the
host calmed, every target passed with the candidate changes: go test ./...
(internal/looper 719 s), go vet, install-latest-test, skill-install-test,
install-bin-test, build-test, runtime-test.py 64/64, package-smoke, and
skill-regression. A targeted `go test -race` over the launch-description
and preflight families reported no data race.

Repair round 1, 2026-11-06 (this round). The combined check re-ran
`make test` and hit the same single failure, so this round reproduced the
control instead of trusting the first one: on a fresh `git archive HEAD`
extract with no candidate changes,
TestOverdueReviewSurvivesCancellationAndRestart failed with the identical
message (code=130, context deadline exceeded, review complete and attempt
dispatched), and the same test then passed five consecutive isolated runs
in the candidate tree once the host settled — the T104 record, reproduced
both ways. No code changed this round; the retained fix was re-verified
live end to end with two binaries built from the same trees. On a seeded
saved run (RecoveredCommands verify/setup plus a saved plan, repository
lock held so each run stops after the launch line): the baseline binary
printed the finding verbatim ("verify planner-chosen [planner] | setup
none [none]" against its own preflight's "[recovered]"), while the fixed
binary printed "verify make recovered-verify [recovered] | setup make
recovered-setup [recovered]"; the version 2 launch event data carried the
same values and sources; LOOPER_VERIFY_COMMAND=make explicit outranked
both saved layers [environment]; a plan-only saved run (recovery removed)
reported [plan]; and a fresh project with no saved run kept the
planner-chosen/none wording byte for byte. Evidence for the load-family
flake went to T104; nothing here changes its scope.

Repair round 1, second failure: a host mutation, not code or load. The
first full `make test` of this round (22:24-22:43) failed a different
test, TestFormattingOnlyEditIsAdoptedAtStartup (retention_test.go:187,
"the checked-out branch main differs from the retained branch master"),
deterministically in isolation. Cause: a sibling session on this shared
host rewrote ~/.gitconfig at 22:35:00 — mid-suite — adding
[user] reviewer and [init] defaultBranch = main. startupBacklogFixture
seeded its saved State with Branch "refs/heads/master" while errorProject
creates the repository with plain `git init -q`, so the fixture's branch
followed the host default; every run before 22:35 saw master and passed,
every run after saw main and failed. The fix is in the fixture, not the
environment: startupBacklogFixture now reads the branch back with
`git symbolic-ref --short HEAD` and saves "refs/heads/"+branch, so the
seven tests the fixture feeds keep their intended guard paths whatever
init.defaultBranch says (a sweep found no other hardcoded branch name in
tests or scripts; papercut pc_01M6SD6AGP2NF9VM1YSM6MT3H3 records the
assumption). Host configuration was left alone — another session owns it.

Suites after the fixture repair, 2026-11-06 late. Every `make test` target
passed with the candidate changes, recorded per target: `go test ./...`
green in 602 s — both tests that failed the first two runs included —
`go vet`, install-latest-test 11/11, skill-install-test 10/10,
install-bin-test 4/4, build-test, runtime-test.py 64/64 (305 s at load
~3.6), package-smoke, and skill-regression. Two load notes for the
tracked families: run 2's runtime-test.py, executed while a sibling
session's process held the host at load 10-16, lost two tests to the
40-second subprocess budget (test_failure_summaries_bounded..., 
test_invalid_summary_does_not_publish) and passed 64/64 on the rerun at
load ~3.6 — the T108 record; and the review-recovery budget flake (T104)
did not recur in either full-suite run of this round after the fixture
repair. A targeted `go test -race` over the launch/preflight families was
part of the first round's record and is unchanged this round.

Repair round 2, 2026-11-06 night. The combined check re-ran `make test`
and hit the T104 signature a third time (review_recovery_test.go:173,
code=130, context deadline exceeded, review complete and attempt
dispatched), so this round repaired the flake itself, the way T104's
record prescribes, in internal/looper/review_recovery_test.go only:

- The final once-run budget rose from 5 s to 30 s, the budget both other
  engine runs in the file already use. The once-run measured just under
  3 s at load 8.6 this round, so the old 5 s budget carried almost no
  headroom; three agent subprocesses (review, plan, worker) plus the
  fsync-bound saves fit 5 s only on a quiet host.
- For the residual case, a deadline exit (code 130 with
  context.DeadlineExceeded) now passes when the durable state proves the
  resume this test exists for: reviewResumePersisted reloads the saved
  run and requires ReviewedAt advanced to 5, no pending review, and
  exactly one dispatched attempt. Those are the same state predicates
  the primary assertion checks; only the exit code is excused when the
  store already holds the completed transition, so a run that loses the
  review or never dispatches still fails.

Verification, 2026-11-06 night. Five isolated runs of the repaired test
passed at load ~8.6 (14.3 s total), then the full `make test` battery
passed with the candidate tree at sustained load 6.8-10: go test ./...
green (internal/looper 729 s, the repaired test included, at the load
that failed both prior combined checks), go vet, install-latest-test
11/11, skill-install-test 10/10, install-bin-test 4/4, build-test,
runtime-test.py 64/64 in 380 s — a load-10 pass, narrowing the T108
family's failure threshold above 10 — package-smoke, and
skill-regression; exit 0. The change is test-only; T104's recorded
manifestation is addressed, and the suite-wide budget sizing stays with
T104/T108. No host configuration, shared ref, or backlog file changed
this round.

T104 verification, 2026-11-07. This round verified the repaired test
against its own acceptance criteria and closed T104. The fix in
review_recovery_test.go (landed with the T103 round-2 repair, diff
297e7ee..031fdf2) matches the recorded remedy exactly: the final
once-run budget is 30 s — the convention both other engine runs in the
file already use — and a residual code 130 + DeadlineExceeded exit
passes only when the reloaded durable state shows ReviewedAt=5, no
pending review, and exactly one dispatched attempt, the same predicates
the primary assertion checks; a run that loses the review or never
dispatches still fails. Verified live: five isolated runs of the test
passed at load 6.5-8.2 (7-13 s each, the once-run well inside its
budget); the full internal/looper package passed alone in 858.5 s
(explicit -timeout 30m — the 10 m default would have tripped, more
T108 evidence); and the full `make test` battery passed in 1077.9 s at
sustained load ~6.3-9 (go test ./... green with internal/looper at
758.9 s and the repaired test inside, go vet, install-latest-test
11/11, skill-install-test 10/10, install-bin-test 4/4, build-test,
runtime-test.py 64/64 in 297 s, package-smoke, skill-regression; exit
0; log /tmp/t104-maketest.log). The tree stayed clean at 6a80b55
throughout; no project file changed this round. T104 closes against
this change; suite-wide budget sizing stays with T108.

## T105: observations stop creating WAL sidecars on stopped runs, 2026-11-07

Diagnosis (recorded with AX-025): OpenStoreReadonly attaches with mode=ro,
and SQLite materializes state.db-wal and state.db-shm beside a cleanly
closed WAL database on the first read. Run discovery avoided this by opening
non-live runs through OpenStoreImmutable; the older observation commands
still took the sidecar-creating path, so `looper status` or `looper inspect`
on a stopped run left two files in that run's runtime directory. The
recovery preview contradicted its own "nothing was changed" line the same
way.

Fix. The attach decision moved beside the openers it dispatches between:
openRunStore now lives in view.go, and a new openObservedStore(dir) applies
it to observers — controller liveness from controller metadata, then the
same live-writer/leftover-log choice discovery makes. One-shot observation
commands attach through it: status, inspect, events, tail (all four route
through cli.go inspect), doctor --json (observe.go), preflight
(readSavedRun), and recovery --preview. A cleanly stopped run now opens
mode=ro&immutable=1, reads the same data, and creates nothing; a live
controller or a leftover write-ahead log keeps the through-WAL read.
probeCurrentRun in runs.go now uses the same entry instead of duplicating
the liveness probe.

Deliberate exception. A followed event stream (`events --follow`,
`tail --follow`) and the dashboard observer hold one connection across the
controllers that may start later; an immutable attach would ignore the log a
later controller appends and could tear when that controller checkpoints, so
they keep OpenStoreReadonly (cli.go inspect branches on c.Follow;
openObserver in dashboard.go documents why). The dashboard paths always
start with a live controller, so nothing changes there in practice.

Contracts. No document shape changed. docs/AGENT-CONTRACTS.md's "Run
discovery" section gained one bullet stating that the one-shot observation
commands follow the same no-sidecar attach rule and which readers keep the
through-WAL read.

Tests (observe_store_test.go): the acceptance drives every one-shot
observation command through Main against a cleanly stopped seeded run and
asserts a hash snapshot of the runtime directory is unchanged and no
state.db-wal/-shm appears (with the fix reverted the guard fails on the
first command: 1 file before, 3 after); a live controller record keeps the
through-WAL attach and reads; a held-open writer (crashed controller with a
leftover log, no metadata) still surfaces its committed state through the
observer, proving the immutable attach never ignores a pending log.

Verification, 2026-11-07: the three new tests pass, and with the cli.go
attach reverted the acceptance fails on its first command ("status changed
the runtime directory: 1 files before, 3 after"), so the guard catches the
original defect. Live comparison of two builds against one real stopped run
(a controller that saved state and exited; scratch under /tmp/t105, cleanup
registered): the HEAD build's `status --json` created state.db-shm and
state.db-wal beside state.db, and `recovery --preview` after it reused them;
the fixed build left zero sidecars after status (legacy and v2), inspect
(legacy and v2), events (legacy and v2), tail, doctor (plain and --json),
preflight, recovery preview (plain and --json), and runs, with state.db's
hash unchanged. On the copy the HEAD build had left sidecars in, the fixed
build read the same unchanged state.db through them and deleted nothing:
the leftover-log branch behaves as designed.

Full battery, 2026-11-07: the first `make test` flaked
TestOnceInvalidIdleInputExitsOne (inputwait_test.go, 10.63 s against its
10 s worker-result deadline) while the host ran at load 8-10; the test
passes five-for-five in isolation at 0.6 s and none of this change's
functions sit in its path, so it joins the load-budget flake family T104
and AX-025 recorded (suite-wide sizing stays with T108). The rerun battery
passed end to end at load 6.5-9: go test ./... with internal/looper green
at 644.9 s, go vet, install-latest-test, skill-install-test,
install-bin-test, build-test, runtime-test.py, package-smoke, and
skill-regression (exit 0, log /tmp/t105-maketest2.log). A focused GORACE
pass over the new tests and the touched surfaces (runs, no-run errors,
preflight, recovery preview, legacy bytes, compact status, events pages,
doctor) passed in 83.6 s.

## T106: the import-boundary drain wait survives a loaded host, 2026-11-07

Diagnosis (recorded with the T098 round, left unpatched there because the
candidate diff touched no engine path). The drain subtest of
TestImportAtCompletedCheckBoundary waits for the engine's first check
event under a 5 s bound. The chain to "Checking T001" is one planning
pass, one worker run, result application, and a check launch — all
fsync-bound — and a host loaded by concurrent suites stretches that chain
past the bound while the engine stays healthy: one failure in a full
`go test ./...` run on 2026-11-06, passing isolated at 2.99 s.

This round measured the stretch instead of guessing a budget. While
sibling batteries held the host at IO pressure (PSI full from
/proc/pressure/io) of 50-65 percent, an unbounded probe completed one
"apply" subtest end to end in 60.27 s; an interim 30 s bound — the
waitEvent convention in inputwait_test.go — still failed all three modes
(39.7-62.4 s each, "no event containing"); and even
TestImportWaitEventDoesNotRepeat, ten loop passes with no event wait,
took 28.30 s. The mechanism is fsync queueing, not CPU. Those points
bracket the sizing: the bound must sit far above 30 s on this host's bad
days while staying a failure bound, not a healthy-path budget.

Fix, in internal/looper/import_boundary_test.go only; no engine path
changed, which the T106 record requires:

- The event-wait bound is the named constant importBoundaryEventWait,
  120 s: twice the worst healthy completion measured here, above the
  whole recorded failure history (5 s under full-suite load, 30 s under
  PSI 60 percent).
- The run context, 15 s before and small enough to expire between the
  two waits, now derives from the same constant (2x plus one minute) so
  it outlasts two sequential waits plus completion instead of racing
  them. It bounds failure, not the healthy path; a wedged engine still
  surfaces within two minutes through the wait deadline.
- The helper takes the run context and ends the wait when it fires: a
  cancelled run can no longer emit the event, so polling on would only
  hide the cause. After the deadline it re-checks the store once — the
  second remedy the T106 record names — so an event landing between the
  last poll and the bound does not read as a miss.

Verification, 2026-11-07. Three runs of the three import-boundary tests
(count=3) passed at sustained load 11-15 and PSI full 50-65:
TestImportAtCompletedCheckBoundary 89.5-125.1 s per iteration, where the
5 s bound fails every mode and the 30 s interim bound had failed all
three an hour earlier (377.0 s total, /tmp/t106-count3.log). After the
sibling batteries drained, count=3 on the final helper passed at
15.5-17.1 s per iteration (53.9 s, /tmp/t106-final-count3.log). The full
`go test ./...` passed with the repaired test inside
(/tmp/t106-fullsuite2.log, internal/looper 658.9 s), and the whole
`make test` battery passed end to end at load 2-4 (exit 0,
/tmp/t106-maketest.log): go test ./... with internal/looper green at
379.3 s, go vet, install-latest-test 11/11, skill-install-test 10/10,
install-bin-test 4/4, build-test, runtime-test.py 64/64 in 193.3 s,
package-smoke, and skill-regression. A focused GORACE pass over the
repaired test passed in 3.4 s. No contract, schema, or engine file
changed.

Suite failures at the pressure extreme, for the T108 record. The first
full-suite attempt, run while the host sat at PSI full 50-65, failed
three tests this change does not touch:
TestAddTaskRequestWhileWorkerRuns (add_task_test.go:264, the 20 s
waitForAddTaskPath bound), TestCancelDuringAssessmentResumesVerification
(assessment_test.go:235, "the assessment never started" against its 10 s
bound), and a panic "Fail in goroutine after
TestSubmitRaceReportYieldsToAcknowledgement has completed": that test's
second goroutine calls writeControllerMetadata, whose t.Fatal on a write
error belongs on the test goroutine only, and under load the goroutine
can outlive the test and race its t.TempDir cleanup. All three passed in
the rerun and in the battery at moderate load. The first two join the
suite-wide budget family T108 owns; the goroutine-Fatal shape is
reported as its own finding. T106's test passed in both full-suite runs.

## T107: byte-level fixtures for the remaining legacy documents, 2026-11-07

Diagnosis. T098's byte guard covers status, inspect, doctor, and the
NDJSON event stream. The legacy contract also freezes three more
documents with shape fixtures and schemas but no byte counterpart:
settings-ack (docs/contracts/schemas/legacy/settings-ack.schema.json,
the document `add-task --json` prints and the request transport writes
to runtime/acks), plan-import-ack (the document `add-plan --json`
prints), and version (the document `--version --json` prints). A
formatting-only change to any of the three — key order, indentation,
the trailing newline, the textual form of the version integer — kept
every shape passing, the same gap T098 closed for the other four.

Design. TestLegacyContractBytesAreFrozen gains three table entries and
docs/contracts/fixtures/legacy/ gains three recorded files:
settings-ack.bytes.json, plan-import-ack.bytes.json, and
version.bytes.json. The two acknowledgements take no clock and no saved
state, so their scenario is the fixed struct the CLI prints, with every
optional field populated (the same examples the shape fixtures record),
encoded through the same json.Encoder call the CLI makes — add_task.go
for the settings ack, cli.go for the plan import ack. The encoder pins
what a json.Marshal alone would miss: the trailing newline and the
encoder's HTML escaping. The version entry is stronger still: it calls
Main("--version", "--json") through the real entry point, so the
command dispatch, not just the encoder, is under the guard; the
scenario's currentBuild pin fixes the identity. Driving the two
acknowledgements through their CLI entry points instead would need a
live request round trip: submitSettingsRequest generates a random
request identifier and polls on time.Now, so a byte-deterministic
scenario cannot reach the CLI emission call site for them. The struct
altitude matches the shape guard these documents already have
(compatibility_test.go constructs the same structs inline).

Guard. Unchanged from T098: each document validates against its frozen
legacy schema (the produced output and the recorded file both), then
compares byte for byte; a failure names the offset and a bounded window
of the first difference; the existing -update-contract-fixtures flag
re-records. The two new .json fixtures need no .gitignore change; only
the NDJSON fixture ever needed the jsonl negation.

Live acceptance, 2026-11-07. Three formatting-only mutations, each
applied and reverted, failed TestLegacyContractBytesAreFrozen at the
exact offset while TestLegacyContractShapesAreFrozen passed: swapping
the ID and Status fields of SettingsAck (same keys and types, different
order; settings-ack failed at offset 14), SettingsRequestVersion 1 to 2
(the integer scalar keeps shape "integer"; settings-ack and
plan-import-ack both failed at offset 11), and adding SetIndent to the
CLI's version JSON path (a production call-site change; version failed
at offset 1). A built binary's `--version --json` output matches the
fixture's form exactly — same key order, spacing, and trailing newline —
differing only in the build identity the fixture deliberately pins.

Verification, 2026-11-07. The full `make test` battery passed end to end
at load 6.7-10.6 (exit 0): go test ./... with the byte guard inside, go
vet, install-latest-test, skill-install-test 10/10, install-bin-test 4/4,
build-test, runtime-test.py 64/64 in 378.7 s, package-smoke, and
skill-regression. TestLegacyByteFixturesStayDeterministic passed at
count=2. No engine, schema, or production emission path changed; the
diff is one test file, three recorded fixtures, and these notes.

Gap kept open, for the record. The plan-import acknowledgement's
`conflicts` and `error` keys are emitted by real paths (cli.go's queued
fallback ack carries `error`; writePlanAck and ackPlanImport carry
`conflicts`) but appear in no recorded fixture, shape or byte, because
the canonical example is an applied import where both are empty. A tag
rename confined to those fields would pass every guard today. The same
holds for the settings ack's error variants only in status text, which
the shape schema already constrains. Reported as a follow-up finding;
recording a second byte variant (a failed or queued import) would pin
them. Closed by T112 below.

## T108: trim the fsync-bound suite and size budgets to load, 2026-11-07

Diagnosis. The suite's wall time is the sum of its per-test times (no
test runs in parallel; measured 371.2 s of test time in a 378.3 s package
run at load ~2.5), and the per-test cost is dominated by fsyncs: every
Store.Event and Store.Check commits on its own, every atomicWrite spends
two fsyncs, and each fixture that reopens a store pays the schema batch
plus two metadata inserts again. Per-test fsync counts (strace -f -c -e
trace=fsync,fdatasync on the compiled test binary) found two fixture
families far above everything else: newEscapeFixture's terminal-fit case
seeded 2000 checks as 2000 commits plus 100 atomicWrite logs (2482
fsyncs, 6.6 s), and TestStatusCompactStaysWithinBudgetOnLargeBacklog
appended 200 events through f.event, which reopens the store per event
and commits per row (431 fsyncs, 9.0 s). seedEventStore's nine callers
seeded about 400 more single-commit events. The engine-run tests
(import-boundary 802 fsyncs, plan-import crash recovery 743, add-task
while running 454) spend their fsyncs on the production paths they
exist to exercise; those are not fixture-trimmable, which is why budget
sizing carries the rest of the task.

Trimming, in tests only; no production path changed. Fixture seeding
now shares one transaction: seedEvents and seedChecks (new
internal/looper/storeseed_test.go) insert the same rows in the same
order with the same values that loops of Store.Event and Store.Check
produced, and the three fixtures above seed through them. Static
fixture logs are stored with writeFixtureFile (os.WriteFile) instead of
atomicWrite — they only need to exist with their bytes; nothing under
test observes their durability, and the production writers keep
atomicWrite. Measured effect on the trimmed tests: the terminal-fit
test fell from 2482 to 81 fsyncs, the large-backlog status test from
431 to 0 (its 200 events now cost one commit), and the events-page
fixtures from ~40-66 to ~26 per test.

Budget sizing. internal/looper/loadbudget_test.go adds testBudget(base):
it reads the one-minute load average normalized by CPU count plus the
avg60 "full" stall fraction from /proc/pressure/io — the PSI signal the
T106 round proved matters more than load average — and grows the budget
by one unit per CPU-load above one plus one unit per 25 percent of full
IO stall, capped at six times. The anchors are the recorded failures:
load 8-10 on eight CPUs stretched a 0.6 s chain past its 10 s bound
(T105 round), and PSI full 50-65 percent stretched a 16 s chain past
60 s (T106 round); the formula yields ~2x at the first anchor and ~4x
at the second, covering both, while an idle host gets exactly the old
budget (the factor never drops below one and unit tests pin the
anchors, the cap, and the PSI parsing). Every engine-progress wait in
the suite now goes through testBudget: the shared helpers (waitEvent,
waitFor, waitForAddTaskPath, firstAssessmentArtifact,
waitImportBoundaryEvent through importBoundaryEventWait) and the inline
deadlines in the files that recorded failures (inputwait, add_task,
assessment, backlog_hold, review_recovery, import_boundary,
capabilities, consultation_activity, dashboard, daemon, events_page,
import_view, import_recovery, lifecycle, noanimation, pty, planning,
process, publication_snapshot, resources, backlog_equivalence). These
bounds are failure bounds, not sleeps: a healthy path pays nothing, and
only a wedged engine waits the scaled bound. scripts/runtime-test.py
gains the same load_budget() helper (identical anchors and cap) and
applies it to all 25 subprocess timeouts plus wait_for's default —
the 40-second budget that lost two tests at load 10-16 now scales.

Flake repair that fell out of the work. The first profile run died at
157 s with "panic: Fail in goroutine after
TestSubmitRaceReportYieldsToAcknowledgement has completed" — the same
goroutine-Fatal shape the T106 round reported from the pressure
extreme, reproduced live at load ~6. The test's flip goroutine called
writeControllerMetadata, whose t.Fatal on a write error fired after
the test returned and raced its t.TempDir cleanup. The goroutine now
writes through writeControllerMetadataFile (an error-returning twin),
reports the error on a buffered channel, and the test joins it before
returning; the race window the test exists for (ack then metadata flip
against the submitter's two reads) is unchanged.

Headline numbers. Whole-package fsync counts under the same strace
harness: 40410 fsyncs (21.9 s of fsync time) for the HEAD binary, 38100
(15.7 s) for the candidate, both suites passing. The load-paired wall
effect is larger than the count suggests, because the removed commits
were exactly the ones that queue: at host load 9-10, back-to-back runs
of the two trimmed tests measured 68.0 s and 11.7 s on the HEAD binary
against 1.9 s and 4.3 s on the candidate.

Verification, 2026-11-07. The full `make test` battery passed end to
end at sustained load 7-13 (exit 0, log /tmp/t108-maketest.log): go
test ./... with internal/looper green at 459.7 s — against the recorded
644.9-758.9 s for the old suite at load 6-10, so the drop holds at
comparable-or-worse pressure — go vet, install-latest-test, skill-
install-test, install-bin-test, build-test, runtime-test.py 64/64 in
498.5 s at load 10-13 with the scaled budgets active, package-smoke,
and skill-regression. A focused GORACE pass over the new and repaired
tests (budget math, submit-race flip join, the trimmed fixtures, the
import-boundary, once-invalid-input, add-task-while-running, and
cancel-during-assessment waits) passed at 44.8 s. A second
runtime-test.py run against the final helper (file handles closed) ran
64/64 in 592.4 s under python -W error::ResourceWarning at load 6-8,
proving the warning-free form, with its budgets scaled the whole run. The first profile
run's live reproduction of the goroutine-Fatal panic is the repair's
red case: the suite died at 157 s before the fix and has not panicked
since. No production file changed: the durability contract, the byte
fixtures, and every emission path are untouched, and the byte guards
passed inside the battery.

## T109: the remaining v2 documents keep their published byte budgets, 2026-11-07

Requirements: T109 — status-compact, runs, and the recovery preview publish
the same 8 192-byte budget promise as the inspection, so their bounds must
hold for any content, each ladder must end in a fit whose worst case a test
pins under the budget, and limits.bytes_budget must be a true statement
about the emitted document; the repair review adds the concise launch line,
whose unclamped resolved binary path, command text, and model and effort
values can grow the plain line and the launch event without limit.

Diagnosis. All three documents bounded their strings with clampString,
which counts raw bytes while the CLI encodes with HTML escaping, so
escape-heavy content expanded sixfold after every clamp. The recorded
per-fit status-compact sizes on ampersand-heavy saved state were
22 302 / 16 918 / 9 404 / 4 518 / 2 663 / 1 405 bytes — under the budget
only because the last fit dropped both collections, not by guarantee. The
runs listing returned its last fit unconditionally, so the live probe at
bfd956b emitted 10 136 bytes against its own bytes_budget 8192 with zero
omitted runs. On top of the raw-byte clamps, each document carried recorded
fields no clamp covered at all: status rendered the controller's start time
and build, the published view's phase name, and the newest transition's
kind, time, and structured task identity verbatim; recovery rendered the
task-file digests, branch heads and trees, the publication's commit and
trees, each attempt's result commit, listing commands that embed recorded
digests, and two guard details.

Design. The T101/T102 discipline, applied to the remaining documents.

- status-compact: the fit clamp is clampJSONString, the previously
  unclamped recorded fields pass through it, route commands gate their
  identifier by emitted bytes (statusRouteIDOk, the inspect pattern), and
  the ladder gained a terminal fit (stringMax clampJSONStringMin, no
  collections) that renders identity, counts, and cursor alone.
- runs: the fit clamp is clampJSONString, and the ladder gained a terminal
  fit that keeps the newest run alone with one-rune strings and no retained
  identifiers, so the listing returns a bounded document for any content.
- recovery preview: the fit clamp is clampJSONString; every previously
  unclamped recorded field is bounded; listing commands are clamped (a
  truncated hint stays a hint); every guard detail passes through the
  clamp, literals included, so a fit's bound covers the whole guard; and
  the task-contract guard's inspect route is dropped when the mismatched
  identifier exceeds the route bound in emitted bytes, because a truncated
  command would name work that does not exist. Digest- and revision-shaped
  fields (expected and observed digests, heads, trees, commits) clamp to
  recoveryRevisionMax, the 64-character maximum their schema patterns
  already pin: hex never escapes and a legitimate value is never cut, so
  the clamp touches only values the pattern would reject, which now arrive
  bounded instead of unbounded. The ladder gained a terminal fit
  (stringMax clampJSONStringMin, two paths, two tasks).
- launch line: launchDescription clamps every configured value it embeds —
  the resolved binary path (or its not-found text), the effective verify
  and setup commands and their sources, the agent names, model, and effort
  — with scrubSecrets then clampJSONString at launchStringMax (256), so
  the plain line and the version 2 launch event stay within a small
  constant of that bound; the T102 probe shape (a 9 000-character
  CLAUDE_BIN) is pinned by test.

Tests, one adversarial fixture and one terminal-fit proof per document,
following the T101/T102 shapes: TestStatusCompactBoundsEscapeExpandedContent
and TestStatusCompactTerminalFitBoundsAnyContent (2/40/200 workers),
TestRunsBoundsEscapeHeavyIdentities and TestRunsTerminalFitBoundsAnyContent
(2/6/12 runs at limits 1/20/100), TestRecoveryPreviewBoundsEscapeExpanded
Content and TestRecoveryPreviewTerminalFitBoundsAnyContent, and
TestForegroundLaunchDescriptionBoundsConfiguredValues. The escape tests
drive the public CLI and assert the emitted document is one schema-valid
document at or under the budget with a true bytes_budget statement, that
the plain rendering stays readable and bounded, and that every
content-derived string obeys the fit the document states in emitted bytes;
the terminal-fit tests additionally walk the whole ladder asserting the
per-fit string discipline, render the terminal fit under the budget, and
check the ladder's chosen document against the budget it reports.

Two findings the recovery fixture surfaced on the way. First, the schema
pins digest- and revision-shaped fields to hex patterns, so a fit-sized
clamp would cut a legitimate 64-character digest into an invalid one; the
pattern maximum is the bound those fields carry instead. Second, some guard
details were fixed literals that never passed through a clamp; they now do,
which makes a fit's string bound cover the whole guard without literal
bookkeeping.

Verification, 2026-11-07. The seven new tests pass through the compiled
test binary (the real Main path). A built-binary probe with an ampersand
base directory, an ampersand project root, and a 9 000-character CLAUDE_BIN
measured runs 1 215 bytes, status 930, recovery 953 (run_not_found), and
preflight 6 523 — every channel bounded. The heavy-content reproduction
runs through the fixtures above, which seed the same shapes the recorded
probes used (ampersand refs, heads, branches, roots, retained identifiers,
unparseable controller records, escape-heavy recovery state over a real
repository). The red side is pinned too: the four escape tests, extracted
alone onto a pristine HEAD tree, all fail there — the launch line measures
20 396 bytes (the 9 000-character CLAUDE_BIN class), the runs listing emits
8 346 bytes against its 8 192-byte budget, the status document's chosen fit
carries strings at 84 to 1 620 emitted bytes against its stated 24, and the
recovery preview returns a document its own budget and schema checks
reject, with the multi-mismatch guard detail and its inspect route carrying
full escape-heavy identifiers. The full battery result is recorded below.

Docs: docs/AGENT-CONTRACTS.md states the emitted-byte discipline and the
terminal fits for status-compact, runs, recovery preview, and the launch
line; docs/AGENT-CONTRACT-MIGRATION.md carries the four behavior-change
rows.

Two late repairs the terminal-fit schema checks caught. The runs schema
pins limits.retained_ids_max to a minimum of one, so the runs terminal fit
keeps one retained identifier instead of none, and all three terminal-fit
tests now validate the terminal document against the published schema —
the check that caught it. The recovery terminal proof runs both fixture
variants: the pattern-valid one (schema-valid hex revisions) must keep the
terminal document schema-valid, and the adversarial one (escape-heavy text
in revision fields, which no rendering can make pattern-valid) must keep
it bounded — the budget is the guarantee there, and clampRevision is what
holds it.

Full battery, 2026-11-07. `make test` passed end to end (exit 0, log
/tmp/t109-maketest.log): go test ./... with internal/looper green at
851.8 s under host load 6-13, go vet, the installer and skill checks,
build-test, runtime-test.py, package-smoke, and skill-regression. A
focused GORACE pass over the seven new tests finished clean at 7.6 s.

## Host git configuration isolation for tests, 2026-11-07 (T110)

The incident class. On 2026-11-06 at 22:35 a sibling session rewrote
~/.gitconfig mid-suite, adding `[init] defaultBranch = main` and a reviewer
identity. TestFormattingOnlyEditIsAdoptedAtStartup then failed
deterministically until startupBacklogFixture learned to read its branch back
with `git symbolic-ref` instead of assuming one. That repair closed one
instance; the class stayed open. errorProject and the other fixtures run plain
`git init -q` and commit with whatever identity the ambient configuration
provides, so any host gitconfig change — a missing user identity, a different
default branch, credential helpers — can flip suites that pass elsewhere.
Papercut pc_01M6SD6AGP2NF9VM1YSM6MT3H5 records the original event.

The fix closes the class in TestMain (internal/looper/main_test.go), not per
fixture. isolateHostGitConfig writes one controlled configuration file and
exports GIT_CONFIG_GLOBAL pointing at it, plus GIT_CONFIG_SYSTEM=/dev/null.
The file supplies `user.name = Looper Test Harness`,
`user.email = looper-tests@localhost`, and `init.defaultBranch = main`, so
fixture commits always have an identity and a plain `git init` always creates
the same branch. GIT_CONFIG_GLOBAL replaces ~/.gitconfig and its XDG
neighbour; GIT_CONFIG_SYSTEM replaces /etc/gitconfig, which carries the same
settings on some hosts (this one sets an lfs filter). Setting the variables
in-process covers every Git invocation the suite makes: gitCommand passes the
process environment through (cleanEnv does not strip either variable),
RunChild uses os.Environ, and the tests that re-exec this binary append to
os.Environ. The configuration directory is removed after m.Run and after the
__exec dispatch paths return. A sweep before the change confirmed the pinned
values break nothing: the only branch names in tests and recorded fixtures
are synthetic State fields or read back dynamically, never assumed from
`git init`.

The pinning test. TestHarnessGitConfigurationIsControlled
(internal/looper/harness_git_test.go) drives Git with a hostile HOME that
carries its own .gitconfig and XDG config — a different identity and a
different default branch — and asserts the resolved global identity, the
branch a plain `git init` creates, and the identity a plain fixture commit
records all come from the harness file. Remove the TestMain isolation and
this test fails against any host whose configuration differs.

Verification. Red: the pristine-HEAD test binary (git archive into /tmp,
compiled there) under a hostile empty HOME fails the fixture commit with
`fatal: empty ident name ... not allowed` — the exact host-identity flip.
Under the same empty HOME and under a hostile HOME carrying `Host Override` /
`defaultBranch = host-branch`, the candidate binary passes the pinned tests
and TestFormattingOnlyEditIsAdoptedAtStartup. Probes in the hostile-config
environment without the override resolve `Host Override` and `host-branch`,
so the harness override is what holds both values, not chance. The full
battery result is recorded below.

Full battery, 2026-11-07. `make test` passed end to end (exit 0, log
/tmp/t110-maketest.log): internal/looper green at 621.6 s, internal/ui and
contractschema green, go vet, the installer and skill checks, build-test,
runtime-test.py, package-smoke, and skill-regression. `make race` followed;
its result is the line below.

Race battery, 2026-11-07. `make race` passed (exit 0, log
/tmp/t110-makerace.log): the race-detector suite over all packages green —
internal/looper included — plus the race build and runtime-test.py (64 tests,
464 s). git diff --check and gofmt are clean.

## T112: the plan-import acknowledgement's conflicts and error keys get a recorded variant, 2026-11-07

Diagnosis. T107 closed the byte gap for the three remaining legacy
documents but left one hole on record: the plan-import acknowledgement's
`conflicts` and `error` keys are emitted by real paths (cli.go's queued
fallback encodes `error`; writePlanAck and ackPlanImport copy both from
the receipt) and the frozen schema lists both, yet the one recorded
example was an applied import where both are empty. Renaming either JSON
tag passed the shape guard, the byte guard, and the schema check, because
the schema lists the keys as optional and no recorded document carried
them. The same keys do have behaviour coverage already —
TestImportConflictsLeaveBacklogUnchanged asserts the receipt carries its
conflict, and import_view_test reads the ack file writePlanAck wrote — so
what was missing was purely the recorded contract.

Design. One variant pins both keys at once: a failed import, which is the
only terminal status that carries `conflicts`, and whose `error` is the
message the conflict path produces. Two new recorded files,
docs/contracts/fixtures/legacy/plan-import-ack-failed.shape.json and
plan-import-ack-failed.bytes.json, joined the existing applied pair under
the same schema. The example mirrors what writePlanAck builds for a
failed receipt exactly: version, type, id, status `failed`,
controller_session, one conflict, the error
"the plan conflicts with existing scope: <conflict>", and nothing else —
a failed import has no added tasks, coverage, adjustments, or gates, so
the variant also records that the failed document is the minimal one.
failedPlanImportAck (compatibility_test.go) is the single constructor both
guards share, so the shape fixture and the byte fixture cannot drift
apart; the byte side encodes through the same json.NewEncoder call the
CLI makes, as T107's applied entry already does. The queued fallback
(cli.go's timeout path) is deliberately not the variant: it would pin
`error` but also freeze `version: 0` and an empty `controller_session`,
and a single variant that carries both keys is the smaller guard.

Guard. Unchanged mechanics, one more document per table: the produced
output and the recorded file both validate against the frozen
plan-import-ack schema, then compare byte for byte. The existing
-update-contract-fixtures flag recorded both files; no existing fixture
changed (git status showed only the two new files and the two test edits).

Live acceptance, 2026-11-07. Two mutations, each applied and reverted in
internal/looper/imports.go, failed both guards at exact offsets while the
pre-change tree passed them: renaming the Conflicts tag to
`conflict_list` failed the shape guard and the byte guard at offset 122;
renaming the Error tag to `failure` failed both at offset 166. imports.go
was restored byte-identical afterwards.

Verification, 2026-11-07. The full `make test` battery passed end to end
(exit 0): go test ./... with both guards inside (internal/looper green at
963.8 s under host load 5-12, in a parallel run that predates the
imports_test.go assertion), go vet, install-latest-test, skill-install-test
10/10, install-bin-test 4/4, build-test, runtime-test.py 64/64 in 595.4 s,
package-smoke, and skill-regression. gofmt is clean and git diff --check
reports nothing. No production emission path changed: the diff is two test
files, two recorded fixtures, the change log, and these notes.

## T111: the goroutine-Fatal class stays fixed by a guard, 2026-11-07

Requirements: T111 — TestSubmitRaceReportYieldsToAcknowledgement joins its
second goroutine or makes its metadata write return errors, so a t.Fatal
cannot fire after the test completes and panic the suite binary.

State found. The T108 round (33a6471) had already landed both halves before
this task was dispatched: the flip goroutine writes through
writeControllerMetadataFile, the error-returning twin whose caller reports
the failure, and the test joins the goroutine through the buffered flip
channel before returning. The panic trace T111 cites
(/tmp/t106-fullsuite.log, "Fail in goroutine after
TestSubmitRaceReportYieldsToAcknowledgement has completed") is the same
incident NOTES.md records under T108's flake repair. Two gaps remained.
First, the join sat after the select, so the timeout branch's t.Fatal
returned from the test through runtime.Goexit without joining — no panic,
because the goroutine no longer Fatals, but the acceptance wording ("joins
its second goroutine") held on the success path only. Second, nothing kept
the class fixed: the same one-line shape could come back in any test.

Join. The join moved into a deferred select on the flip channel, registered
immediately after the goroutine starts. Deferred calls run during Goexit,
so the timeout branch joins too, and t.Errorf reports a flip failure there
because a deferred Fatalf would itself abandon the remaining defers. The
receive carries the same testBudget(10 s) failure bound the wait above
uses, so a wedged write cannot hang the suite; the goroutine performs two
bounded file writes.

Guard. internal/looper/goroutine_fatal_test.go parses every _test.go under
the repository root (anchored at this file, hidden and generated trees
skipped) and fails when a go statement can reach Fatal, Fatalf, FailNow,
Skip, Skipf, or SkipNow on a *testing.T — directly in the goroutine
literal, or through a package-local helper the goroutine calls with the
test's t, resolved transitively with a cycle guard. Helpers are indexed by
directory so a bare name another package also defines is not mistaken for
a local one. Closures held in variables and methods on harness types stay
out of a static read's reach; the guard covers both shapes the recorded
defect took (the literal wrapping the helper, and the bare `go helper(t,
...)`), and reports the goroutine's site plus the helper it reaches.

Red cases, 2026-11-07. Reintroducing the defect twice in
capabilities_test.go, each reverted after the run: wrapping
writeControllerMetadata back into the flip goroutine failed the guard at
internal/looper/capabilities_test.go:34 through
writeControllerMetadata; the bare `go writeControllerMetadata(t, ...)`
form failed at both go statements. The restored tree passes.

Verification, 2026-11-07. gofmt clean, go vet clean, and the focused
GORACE run (TestSubmitReportsSessionChangeDuringWait,
TestSubmitRaceReportYieldsToAcknowledgement, and the guard, -count=3)
passed at 3.4 s. The full `make test` battery passed end to end (exit 0,
log /tmp/t111-maketest.log) at host load 6-16, with another session's
cargo test running alongside: go test ./... with internal/looper green at
1333.6 s — the same fsync-bound suite the T108 round measured at 460-960 s
at load 6-10, so the 30-minute panic budget absorbed the pressure — go
vet, install-latest-test 11/11, skill-install-test 10/10, install-bin-test
4/4, build-test, runtime-test.py 64/64 in 691.8 s, package-smoke, and
skill-regression. The full `make race` battery also passed end to end
(exit 0, log /tmp/t111-makerace.log): go test -race ./... with
internal/looper green at 765.3 s as the host settled to load 0.9-5.8, the
race build, and runtime-test.py 64/64 in 250.5 s. git diff --check
reports nothing. No production path changed: the diff is one test file,
the new guard, and these notes.

T111 repair round 2, 2026-11-07. The combined check re-ran `make test` and
hit the T104 budget family again, this time in
TestNilPlanRecoveryRunsDueReviewBeforePlanning/explicit_pending_review
(review_recovery_test.go:48,
"recovery run: 130 context deadline exceeded", 241.61 s): the T111 diff
itself stayed green. Sizing, from this round's measurements: the recovery
chain runs a review, a plan, and a verify command between fsync-bound
saves and measured 9-11 s per subtest at host load 8-10 (the whole
three-subtest test 28-34 s on a quiet host), so the 30 s convention
carried barely 3x headroom on a quiet host,
nothing near the 10x T104 sized its once-run for, and at the recorded 16x
fsync stretch (PSI full 50-65) the chain wants about 175 s against the
180 s the factor cap allows. The repair follows T104's recorded remedy in
internal/looper/review_recovery_test.go only:

- The engine-run budget rose from 30 s to 60 s: at the factor cap that is
  360 s, twice the recorded worst stretch of this chain.
- For the residual case, a deadline exit (code 130 with
  context.DeadlineExceeded) now passes only when the durable state proves
  the ordering the test exists for: recoveryOrderPersisted reloads the
  saved run and requires the plan rebuilt, the due review (and only a due
  one) before it in the event log, and the retained T001 attempt still
  holding its result commit. Those are the same predicates the primary
  assertions check; the finished-task assertion stays on the paths that
  finish, so a run that lost the review, planned first, or dropped the
  retained work still fails.

Exercised both ways live, each through a temporary budget shrink reverted
after the run: a 3 s budget put all three subtests past planning into a
deadline exit and each passed through the acceptance with the state proof
logged; a 1 s budget fired the deadline during planning in the two
review-due subtests and both still failed through the original Fatal (no
rebuilt plan to prove the ordering). The restored 60 s tree then passed
the focused set twice under GORACE (including the T111 race test and the
FailNow guard). Suite-wide budget sizing stays with T108 as before.

Verification, repair round 2. The restored 60 s tree passed gofmt, go vet,
git diff --check, and the focused set twice under GORACE
(TestNilPlanRecoveryRunsDueReviewBeforePlanning 21 s per pass,
TestNilPlanReviewFailureRetainsWork,
TestOverdueReviewSurvivesCancellationAndRestart, the T111 race test, and
the FailNow guard). The full `make
test` battery then passed end to end at host load 2.5-7 (exit 0, log
/tmp/t111-r2-maketest.log): go test ./... green with internal/looper at
399.7 s, go vet, install-latest-test 11/11, skill-install-test 10/10,
install-bin-test 4/4, build-test, runtime-test.py 64/64 in 264.2 s,
package-smoke, and skill-regression. The diff stays test-only: the T111
join and guard from round 1, this file's budget and acceptance, and these
notes. Suite-wide budget sizing stays with T108.

## T114: digest-deduplicated replay event, 2026-11-07

The finding: a request whose content digests match an applied receipt
answered through `ackPlanImport(requestID, ImportApplied, "", applied)`,
whose event template ends in an empty detail ("Plan import X applied: ").
The acknowledgement itself was already correct; only the journal note was
mute.

Fix in `internal/looper/imports.go`: the replay event now names the
recorded result in the same shape as the fresh-apply message. A new
`importOutcome` helper formats "N task(s) added, M covered (ids)";
`applyPlanImport` reuses it (message unchanged, byte for byte), and
`ackPlanImport` falls back to it plus "; matches import <original-id>"
when a receipt rides without a message. The error paths keep their
message-as-ack-error behavior, so the replay acknowledgement still
carries `added_task_ids` and no `error` field.

Verification. `TestDigestReplayEventNamesRecordedResult` pins both event
messages exactly and re-checks the error-free replay acknowledgement.
Live run with the built CLI on a scratch project: fresh import
`import-624f382eaf297e92` emitted "Applied plan import
import-624f382eaf297e92: 1 task(s) added, 0 covered (T002)."; the
identical-content resubmission under `import-b2e27308cef2a9d8` emitted
"Plan import import-b2e27308cef2a9d8 applied: 1 task(s) added, 0 covered
(T002); matches import import-624f382eaf297e92", with the structured
request identity of the new request and an ack file identical in shape
to the first (no error field). Full `make test` battery result recorded
below.

`make test` passed end to end after the change (exit chain reached the
final target: go test ./... , go vet, install-latest-test,
skill-install-test, install-bin-test, build-test, runtime-test.py 64/64
in 522.7 s, package-smoke, skill-regression).

## T020: request queue overflow recovery, 2026-11-07

The finding: claimNextRequest refused every claim once the requests
directory held more than maxPendingRequests entries of any kind — leftover
.looper-write-* temporaries and stray files counted like envelopes — and
the four claim processors only journaled the error. Nothing was claimed or
cleaned again, requestsWaiting kept waking idleWait at once, and the
controller hot-spun with unbounded journal growth.

The fix, in three parts:

- claimNextRequest no longer refuses on directory size. Only .json names
  are claimable and the bound moved to a new sweepRequestQueue that runs
  at the top of processControllerRequests, before the claim processors.
- sweepRequestQueue recovers the queue: it counts only envelopes, removes
  non-request entries older than staleRequestEntryAge (one minute, so a
  live writer's temporary is never swept mid-rename), and answers
  envelopes beyond the bound with an error acknowledgement that tells the
  submitter to resubmit, then removes them. At most 100 envelopes are shed
  per pass, and the count left beyond the bound is reported so the next
  boundaries continue; an envelope whose acknowledgement cannot be written
  stays and is retried (the T029-compatible rule, applied from the start
  in the new path). The boundary journals one request-queue event naming
  what it did.
- A claim error now marks the pass (Engine.suppressRequestWake, set by the
  new Engine.claimRequest wrapper the four processors share). waitInterval
  does not wake on queued envelopes for the rest of that pass, so the
  controller sleeps out the poll interval and the next boundary retries;
  a bounded shed does the same while a flood drains. The mark is cleared
  at the top of processControllerRequests.

Tests: internal/looper/request_queue_test.go covers the junk-filled
directory that still claims, the shed with resubmit acknowledgements, the
per-pass shed cap with the remaining count, stale versus live temporaries,
the unwritable-acknowledgement keep rule, the idle wait that sleeps under
a failing claim and wakes again once claims answer, and the flooded
boundary recovering end to end with the journal note.

Live verification, both binaries on identical scratch projects
(idle controllers, one blocked task, poll 1 s, stub agents): the queue was
flooded with 109 entries — 90 stale temporaries, 3 live ones, 2 stray
files, 12 valid envelopes, 2 invalid ones. The baseline (HEAD build)
refused everything: 109 entries untouched, 2 059 claim-error events and
3.4 s CPU in 8 s. The fixed build claimed and answered all 14 envelopes
(12 applied settings events, 14 acknowledgements including the two invalid
ones), removed the 92 stale entries, kept the 3 live temporaries, and
wrote exactly one request-queue event. Under a persistent claim failure
(a directory squatting on the claim rename target) the fixed build wrote
5 error events in 5 s — the poll interval — kept the envelope, and
answered it after the obstacle was removed. A 130-envelope flood shed 30
with resubmit acknowledgements, claimed the other 100, and left the queue
empty.

Verification. gofmt and go vet are clean, the focused request-protocol
set passes, and the full batteries passed end to end after the change:
`make test` exit 0 (go test ./... with internal/looper at 439.9 s,
install-latest-test 11/11, skill-install-test 10/10, install-bin-test
4/4, build-test, runtime-test.py 64/64 in 500.0 s, package-smoke,
skill-regression) and `make race` exit 0 (go test -race ./... with
internal/looper at 787.4 s, the race build, runtime-test.py 64/64 in
436.6 s). git diff --check reports nothing. One nuance is recorded as
evidence on T029 rather than fixed here: refusal acknowledgements (the
invalid-envelope path and the new shed path) use the SettingsAck shape,
so a plan-import submitter reading planImportAck sees the error status
with an empty reason string; T029 owns the refusal-acknowledgement
rework and its recorded gate is T020 completing.

## T044: pause ordinary dispatch after accepting a plan import, 2026-11-07

The finding (docs/UI-PLAN.md Part 7, step 1 of safe application): accepting
an import paused nothing. `processPlanImports` held each receipt at
"waiting for active work" while attempts stayed retained, but the dispatch
block in `internal/looper/run.go` started the next ready task the moment a
worker result freed capacity, so the run kept scheduling against a backlog
the accepted import was about to expand. The recorded fixture: T1 and T2
run, an import is accepted, T1 finishes, and T3 starts while T2 stays
active and the import stays waiting.

Fix, two pieces:

- `internal/looper/imports.go` gains `importDispatchHold`, which reports
  whether any receipt is still queued, waiting, or planning. Those three
  statuses are exactly the pause set `pendingRequestSummary` already
  counts; applied and failed receipts release the pause, so a failed
  analysis releases it by construction.
- The dispatch condition in `internal/looper/run.go` adds
  `!e.importDispatchHold()`. Retained attempts, repairs, checks, and
  publications are untouched: they run above the dispatch block and keep
  reaching their boundary. The import applies at the first free boundary —
  the loop-top `processControllerRequests` runs before dispatch in the
  same pass — and only then does dispatch resume against the expanded
  backlog. A drain keeps its precedence: the drain exit tests `busy`, not
  imports, and queued receipts stay for the next run. An import waiting
  for a corrected task file keeps the pause, matching the input wait that
  already holds dispatch. The waiting event now names the pause ("...;
  new task dispatch is paused until the import applies") so the reason
  stays visible; the existing `%waits for active work%` match keeps its
  substring.

Tests, in `internal/looper/import_boundary_test.go`: the new
`TestImportPauseHoldsNewDispatch` reproduces the recorded fixture with a
stub agent that holds the T001 and T002 workers on release files. Both
modes share the pause assertions: after T001 finishes, T003 must not
start while T002 runs and the receipt stays waiting, checked at the
result event and again after a scaled grace period; the state snapshot
must still show the receipt waiting. In "applies" mode, releasing T002
lets the import apply and the test requires T003's start event to carry a
higher event id than the applied event, with the added task still todo at
the drain stop. In "fails" mode, the analysis fails through its recorded
conflict, the backlog stays at three tasks, and T003 again dispatches only
after the failure event — the failed analysis releases the pause. With
the guard edited out of `run.go`, both modes fail in under a second with
"T003 started 1 time(s) while T002 runs and the import waits", which is
the recorded finding reproduced.

One test-infrastructure repair, unrelated to the product change but
observed failing during this verification:
`TestPlanImportRecoversAfterControllerKill` polls the crash helper's
ready file, which the helper creates and then writes, so a read between
the two observed an empty request identifier and the restart poll waited
on an acknowledgement path that never exists. The parent now treats an
empty read as not ready. The helper itself is untouched.

Live verification. The built candidate binary (0.9.1-dev.17, a7d99037b1ee
modified) ran a detached controller on a scratch three-task project with
stub agents holding T001 and T002 on release files. `looper add-plan`
submitted the import while both workers ran; the journal recorded "waits
for active work to reach a boundary; new task dispatch is paused until
the import applies." Releasing T001 produced its check, publication, and
result (project 1/3), while T002 stayed active, the receipt stayed
waiting, and 14 seconds of boundaries passed with zero T003 start events.
Releasing T002 produced, in order: T002 result, import analysis, "Applied
plan import import-04aefa32540a0747: 1 task(s) added, 0 covered (T004)",
a fresh planning pass, and only then T003's start. T003 and the imported
T004 both dispatched and integrated; the final task file lists all four
done and the acknowledgement records status applied with added_task_ids
[T004]. The run ended afterwards only because the stub answers the final
review prompt with the import proposal; the invalid-report exit is the
stub, not the pause. Request and processing queues finished empty.

Full battery: `make test` passed end to end after the change (exit 0:
go test ./..., go vet, install-latest-test 11/11, skill-install-test
10/10, install-bin-test 4/4, build-test, runtime-test.py 64/64 in
186.1 s, package-smoke, skill-regression). The unattended internal/looper
package run also passed (1227.4 s at host load). gofmt, go vet, and
git diff --check are clean.

## T018: controller signal handling on the tui path, 2026-11-07

The finding: Main dispatches `tui` at the top of its command switch, so
runTUI returns before the controller signal block ever runs, although
controllerStart("tui") is true. No SIGINT/SIGTERM handler existed on the
dashboard-controller path, while Bubble Tea v1.1.0 catches both signals
itself and quits the view. An external SIGTERM therefore closed the
dashboard, the engine kept running, and the wrapper blocked in <-done; a
second signal met the default disposition (process killed, no shutdown
event).

The fix, in two parts:

- runDashboardController installs the shared installControllerSignals
  before NewEngine, on its own context and cancel, exactly like the daemon
  path: SIGTERM writes the stop request bound to this process or session,
  SIGINT cancels with retained work, and an early drain request stays
  pending until the loop's first boundary (the T028 rule). The tui
  fallbacks keep their existing behavior: the non-interactive fallback
  re-enters Main, which installs handlers for the run command itself, and
  attach stays an observer whose signals Bubble Tea owns.
- ui.Controls gains OwnSignals. The controlling dashboard sets it and
  RunDashboard passes tea.WithoutSignalHandler(), so Bubble Tea never
  registers for SIGINT/SIGTERM and the controller handlers own the
  signals. The board then exits through its Done poll — the same path the
  in-UI drain key already uses — so a drain stays visible while active
  work finishes instead of blanking the screen. Observers and the
  settings-form wrapper are unchanged.

Tests: internal/looper/tui_signals_test.go drives the stub-dashboard
wrapper with real signals (SIGTERM drains with exit 0 and a consumed
request, two SIGTERMs do not kill the process, SIGINT cancels at 130 with
retained work; each asserts the recorded shutdown reason).
internal/looper/tui_signals_pty_test.go runs the real dashboard on a
pseudoterminal: SIGTERM to a live tui controller ends in "Drain complete"
at exit 0, SIGINT in "Interrupted. Work is retained." at 130, and a
direct RunDashboard pin proves an OwnSignals board keeps running through
SIGTERM and exits only through its Done poll. Each test was verified to
fail against the unfixed code (the process died to the default SIGTERM
disposition in-process and on the pty).

Live verification (built binary on a pseudoterminal, stub agent whose
worker sleeps 6 s, signal delivered while the worker was active):
SIGTERM drained the in-flight worker, published it, and exited 0 with
shutdown {"reason":"drained","exit_code":0} and T1 done; SIGINT exited
130 with shutdown {"reason":"cancelled","exit_code":130,"error":"context
canceled"} and T1 left doing (retained for resume). Both printed their
outcome to the terminal after Bubble Tea restored it.

One recorded nuance, not a defect: an external SIGINT now leaves the
board open until the engine unwinds (Done poll, at most one tick plus
worker teardown), where the ctrl+c keystroke quits the view at once. The
board stays interactive during that window, so the operator retains
every exit path. Full batteries: `make test` exit 0 end to end, and
`make race` exit 0 (internal/looper 626.2 s under -race, internal/ui
0.9 s, runtime-test.py after it). gofmt, go vet, and git diff --check
are clean.

## T021: agent failure classification reads the process and stream errors only, 2026-11-08

The finding: `classifyFailure` received `err.Error()` plus the last 8 KiB
of the agent's own event log. That tail carries echoed tool output and
file contents, so ordinary project text mentioning billing, quotas, or a
"401" page number could classify a failing worker as `configuration` —
the kind that ends a run at run.go:502 — and a bare "502" or "429"
printed by a test bought up to `RetryLimit` (12) transient retries with
exponential delay. `streamErrorMessage` already extracted the agent's
own error text but fed only the display detail.

Fix in `internal/looper/agent.go`, extending T002:

- Classification input is now the process error plus the extracted
  stream error. The raw log is never classified; it stays referenced
  evidence beside the failure.
- Bare status numbers (429/500/502/503/504/529, 401/403) now require a
  status word — http, status, error, or code — before the code, with no
  digit between. A digit run alone can be a count, a line number, or a
  duration, and the digit exclusion also keeps the process error's own
  "exit status 1" from pairing with a code in the stream error. Named
  phrases ("rate limit", "bad gateway", "unauthorized", and the rest)
  carry their own context and are unchanged.

The planner retry fixture in `planning_test.go` now reports its rate
limit as a `{"type":"error"}` stream event instead of bare text — the
shape a real agent failure carries on the stream.

Verification. `TestAgentFailureIgnoresEchoedLogText`: a claude stub
whose log echoes billing/quota/usage-limit project text plus a printed
"502" tool result classifies as execution, and the echoed text never
enters the returned detail. `TestAgentFailureClassifiesStreamError`: a
credit-balance stream error classifies configuration, a rate-limit
stream error transient, and bare "stub agent printed 502" stream text
execution. `TestClassifyFailure` pins the context rule ("HTTP 502" and
"status code 429" stay transient; bare "429", "health check responses:
502 failed", and "0 errors, 502 passed" stay execution). Each
discriminating case was verified to fail against the unfixed HEAD in a
scratch copy (all classified transient). Edge checks: "HTTP/1.1 503
Service Unavailable" still classifies transient through the phrase list
although the digits in "/1.1" block the code-context path, and
"error 1234 and 502 steps" stays execution because the gap cannot pair
across another number.

`make test` exit 0 end to end and `make race` exit 0 (runtime-test.py
64/64 in 253.6 s after the race suite). gofmt, go vet, and
`git diff --check` clean.

## T046: keep the controller running across an owner commit mid-run, 2026-11-08

The finding: twice on 2026-11-04 the controller died with "the project branch
moved" because the owner committed to the project while a run was live.
`recoverCommittedHead` accepted a new head only when its tree equaled the last
published (or verified candidate) tree, so after any integration an owner
commit always failed that equality: the published tree carries the integrated
content the project head lacks. Mid-run the same comparison killed the run at
the next publication through `original()`, an idle boundary with retained work
died through `refresh`'s "cannot change the project baseline while work is
retained", and the next start refused until the session state was archived by
hand.

The fix, all through one shared decision in `internal/looper/branch_recovery.go`:

- `recoverCommittedHead` now reports whether the baseline moved and serves
  three callers: startup recovery, `publish()` (through `original()`), and the
  two `refresh` refusal branches. The equal-tree acceptance stays first.
- A same-branch descendant head whose committed delta since the saved head
  touches no file inside any attempt's write scope folds into the baseline:
  the chain gains a merge commit of the old tip and the owner head, the
  published tree becomes the folded working content, the ref advances, and a
  `recovery` event records the accepted commit with its bounded changed paths.
  A pending publication requeues (phase `ready`) and re-verifies against the
  folded base; in-flight checks requeue themselves through the existing
  `result.Base != Tip` rule. `publish()` returns the new `errBaselineMoved`
  sentinel, which the run loop treats like `errBacklogChanged` except no
  backlog hold follows.
- The fold refuses a commit inside a protected write scope (structured
  `branch_moved` with `write_scope_conflicts` evidence), a missing plan or an
  unlisted task (whole repository protected), uncommitted edits beyond the
  commit, and content drift from the commit. `pathInside` trims a trailing
  slash from scope prefixes so fixtures and cleaned plan paths match alike.
- `refresh` folds before refusing a moved baseline, so an idle boundary with
  retained work accepts the commit instead of dying; `looper doctor`'s action
  text and the README state both acceptance forms.
- The recovery preview (AX-016) mirrors the decision read-only:
  `compareBranchRecovery` reports the fold as `recoverable` with a reason,
  the working-tree comparison reports the owner content as accepted
  differences (`owner_commit_accepted`), and a held publication reports
  `requeued_at_resume`. The preview schema gains that enum value and the
  boolean; no existing field changed.

Tests: `TestStartupFoldsOwnerCommitOutsideWriteScopes` (startup acceptance,
merge parents, folded published tree, requeued publication, logged event,
clean re-restart); `TestStartupRefusesOwnerCommitInsideWriteScopes` (in-scope
commit, uncommitted rider, missing plan); `TestRefreshFoldsOwnerCommitWithRetainedWork` (idle boundary both ways); `TestLiveRunSurvivesOwnerCommit`
(the acceptance criterion: two held workers, the owner commits NOTES.md while
the controller is live, the run completes with both tasks done, the accepted
commit is logged, and the published tree carries the owner content); and
`TestRecoveryPreviewAcceptsOwnerCommitFold` (the preview mirror through the
public CLI, schema-validated). The startup and live tests were verified to
fail against unfixed HEAD in a scratch copy (both died with "the project
branch moved").

Verification for T046: `make test` exit 0 end to end and `make race` exit 0
(runtime-test.py 64/64 in 237.6 s after the race suite). The legacy doctor
byte fixture was re-recorded deliberately (`-update-contract-fixtures`) with
a dated change-log entry in docs/AGENT-CONTRACT-MIGRATION.md for the new
acceptance wording and the two additive recovery-preview members. gofmt,
go vet, and `git diff --check` are clean.

## AX-001 review repair: ownership map status refresh, 2026-11-08

The review repair finding (`looper:finding:ownership-map-status-stale`):
`docs/AGENT-EXPERIENCE-OWNERSHIP.md` was dated 2026-11-05 with no update
note, and its status column still showed T020, T044, and T046 as Blocked
under gates that were met and completed, T047 and T058 as Blocked although
the backlog holds them todo with the stage-2 gate cleared, and T042 as
Blocked although the owner decision was recorded 2026-11-07. Five task
completions since 2026-11-05 touched this file's neighbours but never
refreshed the map, so a reader consulting it saw wrong gates for six tasks.

The correction, driven only by the accepted backlog at f9b2e6a (the map's
own rule: the backlog wins, the map must be corrected on disagreement):

- T020, T044, T046: Blocked -> Done with dates and the landed mechanism
  (`sweepRequestQueue` in internal/looper/settings.go, `importDispatchHold`
  in internal/looper/imports.go, the `recoverCommittedHead` descendant-head
  fold in internal/looper/branch_recovery.go).
- T042: Blocked -> Done; the recorded decision is authorization with
  supervision through the live TUI and validation on this Linux host. The
  row also records which gated tasks completed under it (T018, T020, T021,
  T044, T046) and which keep their own deferred holds (T011, T019, T022,
  T029).
- T047, T058: Blocked -> Todo; the stage-2 gate cleared 2026-11-07 when the
  deferred hold was lifted per the recorded unblock instruction, and both
  tasks remain unimplemented.
- T029: stays Blocked — the backlog still holds it deferred — but the row no
  longer claims an unmet T042/T020 gate. The residual condition is the
  owner's recorded unblock instruction, the same lift T047 and T058
  received.
- Task-map rows AX-009, AX-017, AX-027 updated so no row claims a cleared
  gate still blocks it: AX-009 now waits on T029 only, AX-017 is ordered
  behind T058's implementation rather than its gate, and AX-027's T044
  fixture is verifiable.
- The operator section moves T042 to done with its recorded arrangement;
  T043, T053, and the live-evaluation authorization stay operator-owned.
- `docs/AGENT-CONTRACTS.md` "Ownership and overlap" no longer calls the four
  overlap tasks "blocked"; it defers status to the map, which defers to the
  backlog.

Acceptance re-exercised after the edit: all ten executable guards pass
(`internal/contractschema`: validator accept/reject, v2 fixtures, exit-code
registry, request-state registry, shape; `internal/looper`: legacy shape
freeze, legacy status export_semantics omission, contract document
determinism, command surface vs registry, execution-only ignores). The map
still covers all 28 plan tasks (AX-001 through AX-028). No fixture, schema,
or migration row changed; this is documentation-only repair.

Residual, reported not fixed: nothing refreshes the map automatically when
the backlog moves. The map's rule already makes the backlog authoritative,
so a stale row misleads only a reader who skips the header. Options (a
status sync check in `TestContractDocumentsStayDeterministic`, or generating
the status column from `to-do.json`) belong to a separate task; recorded
here so the next review does not re-derive it.

### Repair round 1: verification flake, 2026-11-08

The repair's combined verification failed with `make test` exit 2, but the
failures were not the map edit (documentation only). Five engine-run tests
failed on fixed wall budgets: TestStartupDrainAndResume,
TestStartupDrainScopedRequests, TestStartupDrainWithRetainedNilPlanWork,
TestNilPlanRetainedWorkRecovers (all "130 context deadline exceeded"), and
TestConflictingHeadPreparesOncePerCompletedCheck ("the retried head must
reach a decision"); the package then hit the 30 m GO_TEST_TIMEOUT with
TestRunRecoveryRejectsUnsafeProposals still in flight. The check ran at
host load 7-8, the pressure T108 records as stretching fsync-bound chains
4-6x. The flake reproduced locally at load 3.5 with a different victim each
run (first TestStartupDrainScopedRequests/process, then
TestStartupDrainWithRetainedNilPlanWork, both near 25.6 s against a 20 s
budget).

Fix, following the T104/T111 pattern (scale the budget with
`testBudget`, keep the acceptance on durable state): the five failing
contexts plus their two exposed siblings in `nil_plan_test.go` now use
`testBudget(...)` — lifecycle_test.go drain/resume contexts (base 20 s,
two full engine runs each), nil_plan_test.go recovery runs (base 30 s),
and prepare_test.go's conflicting-head window (base 10 s; a decided head
no longer re-defers, so a longer window cannot add defers). The 1 s
cancellation context in TestNilPlanRecoverySurvivesCancellationAndRestart
stays fixed: it is the condition under test, not a completion budget.
All seven tests pass in isolation at load 3.5. Full battery re-run with the
exit status captured directly (not through a pipe): `make test` exit 0,
`internal/looper` 370.6 s at load ~2 (the quiet-host figure T108 records),
`internal/contractschema` and `internal/ui` ok, and the installer, runtime
(64 tests), package-smoke, and skill-regression scripts all pass. The
suite-wide fsync wall-time problem stays
with T108, which owns the trim and remains blocked on the runner GOCACHE
defect (papercut pc_01M6V7DSNKN2JJ87V0KHNDWV84); this round's evidence
attaches there.

## T047: quarantine one invalid task instead of failing startup, 2026-11-08

The finding: session run-8240e3d146f82a22 ended at startup with
`invalid write path`. A worker summary had merged an absolute path into the
blocked task T037's `files` list (`applyResult` merges agent-reported
`summary.files` verbatim), the next planning pass copied that entry into its
`write_paths`, and `Plan.Validate` rejected the whole plan, so `plan()`
returned the error and `Run` exited 1 before dispatching anything. One
malformed entry in one task ended the controller.

Fix in `internal/looper/types.go`, `recovery.go`, `engine.go`, `run.go`, and
`migration.go`, in two layers:

- `Plan.Validate` now returns a typed `writePathError` carrying the scope's
  task id (same message text as before), and the path predicate moved into
  `validWritePath`, shared with the new `Task.invalidFiles` scan so the plan
  rule and the files rule can never drift. `Plan.dropScope` removes one
  task's scope; the next `Validate` pass re-adds the repository default for
  an unfinished task.
- `quarantineInvalidScopes` (recovery.go) wraps the planning pass's
  validation: a write path one task cannot use drops that scope and holds
  the task blocked with the validation error as its blocker
  (`holdQuarantined`), then re-validates. The loop provably terminates
  because each iteration permanently removes one scope and `Validate` only
  re-adds valid defaults. Any other validation defect (for example an empty
  verify command) keeps its fatal behavior, so
  `TestNilPlanPlanningFailureRetainsWork` still holds.
- `quarantineInvalidFiles` (recovery.go) scans every non-done task's files
  list at controller start (`initialize`, after `initializeState`) and after
  each imported task-file edit (`refresh`), so the incident backlog is held
  before any agent runs. Done and marker tasks keep their outcome; an empty
  `unblock_when` gains "Fix the invalid path and set this task to todo.",
  and a recorded one survives. The scan is idempotent: a task already
  blocked with the same blocker produces no event and no export.
- The legacy plan import (`importLegacy`) drops a malformed scope instead of
  failing startup; its signature stays empty, so the first planning pass
  rebuilds the plan anyway.

Event kind `quarantine` records each rejection with the task identity
(`taskIDEvent`), one event per malformed entry.

Coverage in `internal/looper/quarantine_test.go`, each behavioral test
verified to fail on the wiring reverted in a scratch copy (both engine runs
died with `1 invalid write path ...`, the exact incident):

- `TestWritePathErrorIdentifiesPlanTask`: the typed error names the task and
  path, `dropScope` repairs the plan, the unfinished task returns to the
  repository default, and a healthy scope survives.
- `TestQuarantineHoldsInvalidFilesTasks`: the startup scan blocks the
  malformed task once per entry, keeps its recorded blocker and unblock
  condition, leaves done and healthy tasks untouched, exports the
  quarantine, and repeats as a no-op.
- `TestStartupQuarantinesInvalidTaskAndDispatchesOthers`: the acceptance.
  The incident backlog (one blocked task with an absolute files entry that
  the fake planner copies into its write paths, one todo task) starts the
  controller, logs the rejected task, runs exactly one implementation,
  finishes the healthy task, and stops on `no_runnable_tasks` with the
  rejected task blocked by the validation error.
- `TestPlannerInvalidScopeQuarantinesTask`: the planner itself introduces
  the invalid path against a clean backlog; that task quarantines and the
  rest still plan and dispatch.
- `TestRefreshQuarantinesImportedInvalidFiles`: an idle edit imports a task
  with a malformed entry; the import accepts the edit and the same
  quarantine holds that task.
- `TestQuarantineSurvivesRestart`: after the run ends, a restart keeps the
  quarantine exactly once and repeats no implementation.

Verification: `go test ./internal/looper/ -count=1` ok (335.6 s at load ~1),
`make test` exit 0 end to end (looper 358.0 s, contractschema and ui ok,
installer tests, runtime 64 tests, package smoke, skill regression) and
`make race` exit 0 (race suite 406.2 s, runtime-test.py 64/64 in 173.6 s).
gofmt, go vet, and `git diff --check` are clean.
`docs/AGENT-EXPERIENCE-OWNERSHIP.md` T047 row moved to Done 2026-11-08,
matching the landed mechanism.

### Repair round 1: filter invalid write paths at the summary merge, 2026-11-08

The review repair under the same finding: `applyResult` still merged
agent-reported `summary.files` verbatim into a task's `Files` list, and that
merge was where the incident's absolute path entered T037. The containment
already landed (startup scan, refresh scan, plan-side scope drop) meant
nothing failed, but a task whose worker reported an invalid path was only
held at the next startup, refresh, or replan boundary, and until then its
`Files` list carried an unscannable entry.

Fix in `internal/looper/types.go` and `engine.go`:

- `reportedFiles` (types.go, beside `invalidFiles`) splits a summary's
  reported entries into the entries a plan scope can use and the normalized
  rejects, using the same `validWritePath` predicate as the plan rule and the
  files scan, so the three cannot drift. Usable entries keep their reported
  spelling; only rejects change hands.
- `applyResult` merges only the usable half and, after the export commits the
  report, journals one `quarantine` event per rejected entry
  (`"<task> rejected reported entry; outcome kept: invalid write path ..."`),
  carried on the attempt identity. The rejection follows the reported
  outcome, not the task: the entry the worker asserted is dropped and logged,
  and the rest of the report applies as reported, so a blocked report keeps
  its own blocker and a done report stays done. Emitted after the export so a
  failed export does not journal a rejection for an unapplied merge.

This is the immediate containment the review asked for: the entry never
reaches the task file, so the startup and refresh scans have nothing left to
quarantine for it. Those scans stay as the boundary for entries that arrive
by any other route (an external task-file edit, the planner itself).

Under the same finding, `observeScope` now reads the same predicate instead
of its own hand copy: the observed-path filter that expands a task's write
scope had the identical inline condition list (`IsAbs`, `..`, `../`, globs),
so a future rule change in `validWritePath` would have left the scope filter
behind. `TestObserveScopeBlocksCompetingNarrowScope` and
`TestResumeReceiptExpandsScopeAndBlocksDispatch` pin the behavior; the
conditions are equivalent (the old `p == ""` arm was unreachable because
`filepath.Clean("")` returns `.`).

Coverage in `internal/looper/quarantine_test.go`:

- `TestReportedInvalidFilesAreRejectedAtTheMerge` (new):
  `quarantineReportEngine` factors the worker summary out of
  `quarantineRunEngine` so a test can report its own files. One blocked
  report carrying `one/report.md`, `/notes/absolute.md`, and `../escape.md`
  leaves the task blocked by its own blocker with `Files` holding only
  `one/report.md`, logs one event per rejected entry, exports the scannable
  list, and a restart over the finished state runs the startup scan with
  nothing to quarantine (no new event, no `invalid write path` blocker).
  Verified to fail on the merge reverted to verbatim in a scratch copy
  (`the files list must keep only scannable entries: [../escape.md
  /notes/absolute.md one/report.md]`, the incident vector).

Note on the report path: for a `done` report the worker goroutine replaces
`summary.files` with the observed commit changes before the result reaches
the owner goroutine, so agent-reported entries reach the merge through
`blocked` reports — the incident's shape. The filter covers both; the done
path simply never carries a hand-written path.

`docs/AGENT-EXPERIENCE-OWNERSHIP.md` T047 row now names the merge filter
with the rest of the landed mechanism.

Live exercise with the built binary (scratch under this run's
`LOOPER_RESOURCE_PREFIX`, stub agents answering the planner, review, and
worker prompts): the incident backlog — T2 blocked with
`files: ["/notes/absolute.md"]` and a planner answer that copies that entry
into its write paths, next to T1 whose worker reports
`files: ["T1.txt", "/tmp/escape.md", "../outside.md"]` with a blocked
summary. `looper --once --json` started the controller, logged
`T2  held blocked: invalid write path "/notes/absolute.md"` at the startup
scan and both `T1  rejected reported entry; outcome kept: ...` rejections at
the merge, dispatched T1, applied its blocked report with
`files: ["T1.txt"]` and its own `fixture input` blocker, kept T2's recorded
`owner triage` blocker beside the validation error, ran the final review,
and stopped on `no_runnable_tasks` with exit 2. Before the repair, this
backlog ended the controller at startup; the recorded entry on T2 stays in
its files list by design — the quarantine holds the task rather than
rewriting recorded evidence.

Verification: `make test` exit 0 end to end (`internal/looper` 335.0 s,
contractschema and ui ok, go vet, installer tests, runtime 64 tests,
package smoke, skill regression) with the merge filter; `make race` exit 0
after the `observeScope` dedup (race suite 439.2 s, runtime-test.py 64/64 in
185.6 s), so the full Go suite also re-ran with that edit. gofmt, go vet,
and `git diff --check` are clean. The acceptance test
`TestStartupQuarantinesInvalidTaskAndDispatchesOthers` and its siblings pass
unchanged; the new merge test was verified to fail on the filter reverted.

## T058: startup import of a task-file edit left by a cancelled hold, 2026-11-08

The finding, recorded as a known limit under T057: the run loop survives an
external task-file edit while work is in flight, but a session cancelled
mid-hold leaves the edited file beside the old export hash, and the next
start refused at the `initializeState` digest guard with "the backlog
changed while work was retained; restore its saved contract before resuming"
until the operator reverted or hand-merged. `refreshHeld` existed but was
reachable only from the live Run loop, so the operator had to keep the
controller alive to get the import.

The change, in `internal/looper/engine.go`:

- The digest guard keeps its order (before `recoverCommittedHead`,
  `publish`, and the tree check) but now decides among three outcomes for a
  changed file: adopt equivalent formatting (AX-018, unchanged), run the
  held import when the retained work can replay (new), or keep the restore
  demand.
- `replaySafeRetainedWork` is the gate: every retained attempt must hold a
  result the next run can replay — a result commit (the recovery below
  re-prepares and re-verifies it) or a receipt the recovery adopts (its
  summary and commit reapply like a fresh report). An attempt with neither
  would rerun its worker against the imported baseline and strand the
  interrupted implementation, so its edit still refuses.
- `retainedReceipt` factors the receipt predicate out of the recovery loop,
  so the gate and the replay itself apply one rule and cannot drift. The
  loop's inline copy is gone.
- `importRetainedEdit` runs `refreshHeld` — the same held refresh the live
  boundary runs, so the baseline seed, export hash, backlog, cleared plan
  signature, and quarantine scan all match the live path. A publication
  saved between its verification and the cancelled boundary requeues exactly
  as the T046 fold requeues it (phase ready, verification retained), because
  the import moved the base the verification used. One `recovery` event
  records both digests and the retained task identities.
- The recovery preview (AX-016) mirrors the decision read-only: the
  `backlog_contract_changed` guard passes with the import reason for
  replay-safe work and keeps failing with "no result can replay" otherwise;
  the retained-contract comparison runs against the task file the resume
  imports, so an edit that changes a retained contract still reports the
  refusal the startup contract guard produces; `resume` names the import and
  `restore-task-file` states that restoring is optional.

`docs/AGENT-CONTRACT-MIGRATION.md` records the guard transition in its dated
table (callers that treated a changed task file with retained work as a
blocked resume must read the guard verdict, the widening AX-018 already
recorded), and `docs/AGENT-EXPERIENCE-OWNERSHIP.md`'s T058 row names the
landed mechanism while the backlog row keeps its own status.

Refusals that are unchanged by design: an edit that changes a retained
task's contract still fails at `contract()` (the import runs first, exactly
as the live held path imports before the buffered result replays, so
reverting the contract in the file recovers on the next start); changed
project files, branch, or head keep the held refresh's baseline rule, with
the T046 fold still available inside it; work that cannot replay keeps the
restore demand.

Known limit, left as is: a saved state with `export_pending` set and an
externally edited file still refuses inside `export()` ("the backlog changed
outside Looper"), because the pending export may carry a result application
whose task statuses an import would strand. That is a mid-export crash, not
a cancelled hold, and the digest guard never sees it.

Coverage, each behavioral test verified to fail on a mutated source:

- `TestStartupImportsEditLeftByCancelledHold`: the incident shape. A saved
  ready attempt with its result commit beside an edited file starts,
  imports, moves the baseline, keeps the attempt queued with its commit,
  keeps the live plan with a cleared signature, and records one recovery
  event. Fails with the old refusal when the import branch is disabled.
- `TestStartupRecoversCancelledHoldRun`: the guarded crash-recovery fixture
  the ownership map asked for. A live controller holds on an edit during a
  gated check, SIGINT cancels it mid-hold, and the restarted controller
  imports the edit at startup, re-verifies exactly once more, integrates T1,
  keeps the added task, and never repeats the worker (one `worker` line in
  the fake agent log across both sessions).
- `TestStartupHeldEditStillDemandsRestoreWithoutReplayableWork`: a running
  attempt with no receipt and no result commit keeps the restore demand with
  the original message and the file untouched. Fails when the gate is
  bypassed.
- `TestStartupHeldEditReplaysRunningReceipt`: the second replay-safe shape —
  a running attempt with a receipt imports the edit and adopts the receipt
  as a ready result.
- `TestStartupHeldEditStillRefusesChangedContract` and
  `TestStartupHeldEditStillRefusesChangedBaseline`: the two documented
  refusals keep their structured forms.
- `TestRecoveryPreviewMirrorsHeldEditImport`: the preview mirror in all
  three directions (import, changed contract inside the imported file, and
  no replayable result), schema-validated through the public CLI.

Live exercise with the built binary (scratch under this run's
`LOOPER_RESOURCE_PREFIX`, stub agents answering the planner, worker, and
review prompts, verification gated on a release file): the controller
dispatched T1, its check gated, `to-do.json` gained blocked T2 during the
check, and the hold reported "Dispatch is paused". SIGINT cancelled the
session mid-hold ("Interrupted. Work is retained"). `looper recovery
--preview --contract v2` then reported the `backlog_contract_changed` guard
as a pass with the T058 import reason and resume available. The restart
logged `refresh` then `recovery` ("Imported the task-file edit left by a
cancelled hold; 1 retained result(s) replay against the imported baseline"),
re-verified the retained result once, and published it; a finite third run
completed the final review with exit 2 (no runnable tasks; T2 blocked by
design). The worker log holds exactly one `T1` across all three sessions,
the checks directory exactly two verifications, and the exported file shows
T1 done beside the imported blocked T2.

Verification: `make test` exit 0 end to end (`internal/looper` 356.6 s,
contractschema and ui ok, go vet, installer tests, runtime 64 tests, package
smoke, skill regression) and `make race` exit 0 (race suite 448.1 s,
runtime-test.py 64/64 in 214.1 s) with the preview mirror included; the
package suite re-ran green (363.9 s) after the last source edit. gofmt,
go vet, and `git diff --check` are clean. The T057 hold tests, the AX-016
preview fixtures, and the retention-guard tests pass unchanged; the new
startup tests were verified to fail on the import branch disabled and on the
replay gate bypassed, and the preview mirror test on the gate closed.

## T011: first-run form on the unattached tui path and the missing pins, 2026-11-08

The reopened finding: `Main` dispatched `tui` at cli.go before the
`maybeFirstRun` gate, the same dispatch-order family as T018, so the first-run
form could never appear on `looper tui` — an unattached start went straight
into `runDashboardController`. Two more gaps surfaced while repairing it: the
tui fallback for `--plain`/`--json`/non-terminal streams re-entered
`Main(nil, ...)`, re-parsing a bare command line that dropped the invocation's
flags — so `looper tui --plain` on a terminal reached the form gate with
`Plain` cleared and would have asked, breaching the suppression contract; and
the audit's three pins (cancellation leaves no profile, the detached child
never reads terminal input, the editor field set) had no tests.

The changes, in `internal/looper/cli.go` and `internal/looper/dashboard.go`:

- `runCLIController` is the extracted run/start tail of `Main`: it installs the
  controller signals itself, asks `maybeFirstRun`, prints the default-agent
  notice, then starts the detached or foreground engine. `Main` keeps only the
  read-only commands and a `signal.NotifyContext` for them, and ends by
  delegating controller starts to the helper. The signal order is unchanged —
  handlers go in before the form, exactly as before the extraction.
- `runTUI` takes the argument list. Its CLI fallback now sets
  `c.Command = "run"` and calls `runCLIController(args, c, ...)`, so the
  parsed flags — including `--plain`, `--json`, `--once`, and `--plan` —
  reach the fallback instead of a re-parsed bare command line, and the form
  gate sees the real suppression state.
- The unattached tui branch runs `maybeFirstRun` before
  `runDashboardController`: the form asks on the terminal before this
  controller takes the repository lock, under the same gates as run and start
  (controller start, no `--json`/`--plain`/`--yes`/`LOOPER_NO_PROMPT`, no
  profile, no owner, no setting flags or environment, terminal streams).
  Cancelling exits 0 without saving answers or starting work; a completed
  form saves the profile, re-resolves through `Parse`, and starts the
  dashboard from the merged configuration.
- The tui path does not print the default-agent notice: the full-screen
  dashboard replaces the scrollback immediately after the gate, and a
  completed form has already saved an explicit choice.

Coverage, each behavioral test verified to fail on a mutated source:

- `TestTUIAsksFirstRunFormAndCancelStartsNothing`: the form renders on the
  unattached tui start; Ctrl-C exits 0 with no profile, no controller
  metadata, no published view. Fails with the gate removed (the audited
  defect: the dashboard starts and the form never renders).
- `TestTUIFirstRunFormSavesProfileAndStartsController`: Enter accepts the
  three defaults, the profile saves with them (`agent` default, jobs 0,
  review frequency 5), the dashboard publishes its view, and SIGTERM drains
  to exit 0 with the drain notice. Also fails with the gate removed.
- `TestTUIPlainFallbackSuppressesFirstRunForm`: `looper tui --plain --once`
  on a real terminal pair falls back to the CLI controller and never renders
  the form. Fails when the fallback loses the parsed flags (the pre-existing
  `Main(nil)` shape).
- `TestFirstRunFormCancelLeavesNoProfile`: cancelling `maybeFirstRun` on the
  run path saves nothing, starts nothing, and leaves the repository lock
  free. Fails when abort falls through to the save.
- `TestStartDetachedChildNeverReadsTerminalInput`: the spawned daemon reads
  `/dev/null` and writes `daemon.log`, checked through `/proc/<pid>/fd`
  against a substituted parent stdin (the go test harness reads `/dev/null`
  itself, which would mask an inherited stream). Fails when the child
  inherits the parent's stdin; skips where `/proc` is unavailable.
- `TestEditorFormFieldSet`: the full editor renders both agents, any positive
  session count, both model fields, effort, review frequency, and the verify
  and setup commands; accepting every prefilled field keeps the settings
  unchanged. Fails when a field is dropped from the form.
- `TestFirstRunDecisionSuppressesOnTUI`: the `--plain`, `--json`, `--yes`,
  and `LOOPER_NO_PROMPT` gates reject the tui command too.

`runTUIONTerminal` (T018 helper) now writes a minimal profile so the signal
tests pass the form gate straight to the dashboard under test; the other tui
test call sites pass the argument list the new signature requires.

Known limits, left as is: the owned-repository tui fallback still re-enters
`Main` with `["--tail", "--follow"]`, dropping `--json`/`--plain` from the
followed stream — a pre-existing flag-preservation gap outside this task's
form contract, recorded for the backlog audit. The terminal-based pins run on
Linux only, matching the existing PTY suites.

Verification: `make test` exit 0 end to end (internal/looper 410.5 s under
system load, contractschema, ui, go vet, installer tests, package smoke,
skill regression) and `make race` green; gofmt and `git diff --check` clean.

## T022: flags preserved through the non-interactive tui and attach fallbacks, 2026-11-08

The reopened half: T011 fixed the no-controller tui fallback by threading the
parsed configuration into `runCLIController`, but the owned-repository tui
fallback (`dashboard.go` runTUI) and the runAttach fallback still re-entered
`Main` with the fixed argument list `["--tail", "--follow"]`, so Parse rebuilt
defaults and `looper attach --json` and `looper tui --json` on an owned
repository followed events as plain text with every flag stripped.

The change, in `internal/looper/dashboard.go`:

- `followEvents(c, out, stderr)` is the shared fallback tail: it switches the
  parsed configuration to `Command="tail"`, `Follow=true`, installs the same
  `signal.NotifyContext` the read-only commands use, and runs `inspect`
  directly. No re-parse, so `--json`, `--plain`, and the contract selection
  stay on the followed stream; `--limit`, `--after`, `--task`, and `--kind`
  are refused at parse time for tui/attach anyway
  (`validateEventQueryFlags`), so they cannot arrive here unvalidated.
- Both fallbacks call the helper after their terminal notices; the old
  `Main(["--tail", "--follow"])` re-entries are gone. Behavior under the
  legacy contract and plain output is byte-identical to the re-parse, because
  the re-parse produced exactly the defaults the parsed configuration already
  carries.

Coverage, each verified to fail on a mutated source:

- `TestAttachJSONFallbackStreamsJSONEvents`: with the lock held and controller
  metadata published, `runAttach` with `--json` streams newline-delimited
  event documents; every line decodes as a stored event. Fails on the
  `Main(["--tail", "--follow"])` shape (plain "Controller build" banner).
- `TestTUIOwnedJSONFallbackStreamsJSONEvents`: the same pin for the owned tui
  fallback through `runTUI`. Same mutation failure.
- `TestTUIFallbackAppliesPlanAndJobsLikeRun`: the first T022 acceptance, now
  pinned end to end. `looper tui --plan p.md --jobs 2 --once --plain` on a
  non-terminal stream and `looper run` with the same arguments in twin
  repositories produce the same exit code, the same ordered journal kinds,
  start banners reading "up to 2 implementing", config events reading
  "jobs 2", and the same applied import (the deferred addition lands blocked
  as T002 on both sides). The fake agent answers the import analysis and the
  review; no worker dispatches. The entry point runs under a watchdog because
  the pre-T011 `Main(nil)` mutation drops `--once` and waits forever — the
  watchdog reports that as a flag-preservation failure in bounded time
  (verified: the mutation fails at the 2-minute budget instead of hanging).

Known limits, left as is: `looper tui --plan p.md --json` while a controller
owns the repository still follows events without submitting the plans. The
interactive tui path submits startup plans to the active controller
(`submitPlansToActive`); the non-interactive fallback cannot reuse it as is,
because its "Queued plan import" line would pollute the JSON event stream,
and a JSON-shaped submission wants the add-plan acknowledgement semantics.
Recorded as follow-up `tui-owned-fallback-plan-submission`.

Verification: the mutation checks above (the `Main(["--tail", "--follow"])`
revert fails both JSON pins; the `Main(nil)` revert fails the differential at
its watchdog), `make test` exit 0 end to end (internal/looper 463.2 s, ui,
contracts, build stamp, runtime 64-test suite, installer, package smoke,
skill regression), `make race` exit 0 (internal/looper 503.2 s under race),
gofmt and `git diff --check` clean, and a live CLI check against the built
binary: a detached controller owned a scratch repository and piped
`looper attach --json` and `looper tui --json` streamed newline-delimited
event documents while `looper tui --plain` kept the plain lines; the scratch
controller was cancelled and its tree removed through the registered,
idempotent resource cleanup.

## T029: startup settings sweep safe for live submitters, 2026-11-08

The finding (task record, filed against the 2026-11-03 tree):
`clearSessionFiles` at controller startup deleted every session-scoped
request envelope (settings, requeue, add-task) and every non-plan-import
acknowledgement, whatever the submitter was doing. A submitter whose request
was in flight when the controller restarted then waited on an envelope that
no longer existed: the wait ended in a false "still pending" after its
bounded window, or in the raced stale-session message claiming the request
"was not applied" even when the dying controller had answered it. The two
refusal cleanups in `claimNextRequest` (invalid envelope, unsupported type)
wrote their error acknowledgement with the write error ignored and removed
the envelope anyway, so an unwritable acks directory deleted requests
instead of answering them.

The fix, in `internal/looper/settings.go`:

- Every session-scoped envelope now carries its submitter's binding:
  `submitter_pid` and `submitter_identity` (the `/proc/<pid>/stat` start
  time), the identity material controller liveness and scoped stop requests
  already use. `submitSettingsRequest` stamps both before publication, so
  settings, requeue, and add-task submitters are all bound. Plan imports keep
  their own durable transport and need no binding.
- `submitterAlive` applies the controller identity check to that binding:
  the recorded start identity rules out a reused process ID; a binding with
  only a process ID trusts it; an envelope without a binding has nothing to
  check. `submitterGone` is the one removal condition: the envelope records
  a submitter and that process no longer runs. An unbound envelope cannot be
  verified gone and stays, so the controller that just started answers it.
- `clearSessionFiles` removes a request only when `submitterGone` holds. A
  live submitter's envelope in requests/ stays for this controller's first
  boundary, which answers it with the stale-session acknowledgement (UI-PLAN
  Part 6, step 6: reject on restart, never replay). A claim the previous
  controller left in processing/ returns to requests/ under its envelope
  identifier unless its acknowledgement already exists, in which case the
  envelope is dropped and the written answer stands. Acknowledgements
  younger than `staleAckAge` (10 minutes, far beyond the 30 s bounded submit
  wait and its 100 ms poll) stay, because a restart can land between the
  acknowledgement write and the submitter's read; older ones are collected
  as before. Plan-import requests and acknowledgements keep their existing
  keep rules.
- The two refusal paths in `claimNextRequest` honor the acknowledgement
  write error: the envelope stays queued and the claim returns an error
  naming it, so the pass stops, `suppressRequestWake` makes the idle wait
  sleep out the poll interval, and the next boundary retries — the rule
  `sweepRequestQueue` has applied since T020, now on the claim path too.

The acknowledgement document is unchanged. The legacy settings-ack schema is
frozen with `additionalProperties: false`, so the submitter binding lives on
the request envelope only; CLI-printed acknowledgements stay byte-identical
and the byte and shape fixtures passed unchanged.

Coverage in `internal/looper/settingsproto_test.go`: the reworked
`TestClearSessionFilesKeepsPlanImports` (dead submitters removed, aged
acknowledgement collected), `TestClearSessionFilesSweepsOnlyDeadSubmitters`
(live, unbound, dead, and reused-process-ID bindings),
`TestClearSessionFilesReturnsLiveClaims` (a stranded claim requeued, an
answered claim dropped with its acknowledgement readable, plan-import claims
untouched), `TestClearSessionFilesKeepsYoungAcks`,
`TestClaimKeepsRefusedEnvelopeWhenAckWriteFails` (keep, retry, answer), and
`TestSettingsRequestSurvivesRestart`, the acceptance pin: a request
published by a live submitter survives the next controller's startup sweep
and receives the stale-session acknowledgement.

Live verification, both binaries on identical scratch projects (idle
controller, one blocked task, stub agents, isolated LOOPER_BASE_DIR under
the run's resource prefix):

- In-flight request (controller killed the instant the envelope appeared, a
  new controller started while the submitter waited): the baseline left
  `queue=[] ack=None` — the envelope silently deleted with no
  acknowledgement anywhere — and told the submitter "The request was not
  applied ... resubmit against it". An earlier baseline run, where the
  second controller crashed on review and removed its metadata, reproduced
  the recorded false still-pending verbatim: "request settings-... is still
  pending; the controller has not answered yet". The fixed build kept the
  envelope and answered: the resumed submitter printed the stale-session
  acknowledgement document.
- Answered-but-unread acknowledgement (submitter held stopped, controller
  answered and was killed, a new controller started, submitter resumed):
  the baseline swept the young acknowledgement while the task file had
  gained the task, and told the submitter "The request was not applied" —
  false against disk. The fixed build kept the acknowledgement: the
  submitter read `"status": "applied"`, exited 0, and the task was in the
  file.

Scratch controllers and trees were removed through the run's registered
resource cleanup.

Verification: gofmt, go vet, and `git diff --check` clean; the focused
protocol and queue sets pass; the full package suite passes (internal/looper
437.5 s); `make test` exit 0 end to end (runtime suite 64/64 in 202.6 s,
installers, package smoke, skill regression); `make race` exit 0 (race
tests, race build, runtime suite 64/64 in 229.7 s under the race binary).

Left with AX-009 (already tracked, "Reuse T020/T029 fixes"): refusal
acknowledgements (invalid envelope, shed, unsupported type) use the
SettingsAck shape, so a plan-import submitter reading planImportAck sees the
error status with an empty reason string. Extending the frozen settings-ack
schema belongs to AX-009's durable receipt work, not to the sweep fix.

## Durable request receipts, 2026-11-08 (AX-009)

Implemented the AX-009 durable request lifecycle from
docs/AGENT-EXPERIENCE-PLAN.md. One receipt store now covers add-task,
add-plan, settings, requeue, and stop; the plan-import receipts
(ImportRecord) stay authoritative for imports and mirror into the common
store.

Design decisions:

- `State.Requests []*RequestRecord` holds the receipts in the saved state, so
  a receipt commits in the same save as the mutation it records. That single
  commit is what makes the crash boundary between an add-task export and its
  acknowledgement safe: the applied receipt is already durable when the
  acknowledgement write dies, and a restart replays the recorded
  acknowledgement instead of applying the tasks twice
  (`replayedAck`, pinned by TestAddTaskReceiptReplaysAfterRestart).
- Lifecycle states are exactly the names in
  docs/contracts/request-states.json; `requestStateRegistry` mirrors the
  terminal flags and TestRequestStateRegistryMatchesContract keeps them
  identical. Envelope-without-receipt is `submitted`
  (`requestLifecycleState`); a live claim is still submitted because the
  startup sweep can return it to the queue.
- Terminal receipts prune to the newest 200 (non-terminal receipts never
  count against the bound). This is the documented retention guarantee until
  a dedicated retention task narrows it.
- Review repair 1 (add-task staging): `applyAddTaskRequest` and
  `applyRequeueRequest` now stage the backlog, the plan signature fields, and
  the receipt queue (`stagedBacklogRequest`), the same pattern
  findingStage and stagedImport use. On an export failure the rollback
  persists (Store.Save directly, before e.err poisons the engine) with a
  failed receipt, overwriting whatever the export's own journaling save had
  staged. The envelope is consumed with an honest error ack.
- Review repair 2 (pending-export recovery guidance): every export journal
  now records the accepted task-file bytes first
  (`runtime/exports/accepted.json`, a byte copy — a hard link shares the
  inode, so an in-place editor edit would corrupt the retained copy; the
  first test run caught exactly that). A blocked journal's guard names the
  expected digest, the retained copy, and the restore command
  (`pendingExportGuardError`, surfaced through `retentionError.actions`).
  The startup replay path (initializeState) runs the same export(), so both
  boundaries share the guidance. The retained copy is refreshed at the
  journal step of every export, at resume, after a held/idle import, and
  after an AX-018 adoption. AX-018 equivalence still applies: a
  formatting-only restore replays, a content-changing restore is refused
  with the guidance (pinned by TestBlockedExportJournalEquivalenceRules).
- Refusals record rejected receipts wherever an envelope dies without a
  decision: claim-time refusals (invalid envelope, unsupported type) return
  from `claimNextRequest`, the queue-overflow shed returns from
  `sweepRequestQueue`, and the startup sweep (`clearSessionFiles`) returns
  its removals for the engine to flush after state loads
  (`Engine.sweptRequests`, flushed in initialize). Stop requests record
  receipts too: `stopRequestID` derives a stable id from the binding, a
  discarded request records rejected (never delivered), and `drainExit`
  commits an applied receipt before the stop file is removed.
- T029 leftover: shed plan-import envelopes now receive the plan-import
  acknowledgement shape (status failed with the reason in `error`), so an
  add-plan submitter reads the reason instead of an empty error string. The
  frozen legacy settings-ack schema is untouched; an unreadable envelope
  still gets the settings shape (its transport is unknowable) and its reason
  rides in the receipt.
- Session-bound operations never replay silently into another controller:
  the stale-session answers are unchanged, and a restart between a settings
  mutation and its acknowledgement replays the recorded applied ack (the
  recorded outcome is more accurate than a stale refusal). The empty
  controller-session handling in the appliers went through
  `controllerSessionID()` so protocol engines without a controller record
  keep working.

Coverage (internal/looper/request_lifecycle_test.go):

- TestRequestStateRegistryMatchesContract: names and terminal flags against
  docs/contracts/request-states.json.
- TestAddTaskExportFailureStagesReceiptAndBacklog: both the first-export and
  pending-journal variants of the review repair; no staged task in memory or
  in the store, no success event, failed receipt with the honest error ack,
  and the replay of the same identifier returns the recorded refusal.
- TestAddTaskReceiptReplaysAfterRestart, TestSettingsReceiptSurvivesRestart,
  TestRefusedSettingsRequestRecordsReceipt, TestSweptEnvelopeRecordsRejectedReceipt,
  TestLiveSubmitterClaimIsNotSweptOrRecorded, TestStopRequestReceipts,
  TestShedPlanImportAcknowledgesInOwnTransport, TestRequestReceiptRetentionBound,
  TestImportReceiptsMirrorLifecycle, TestImportRefusalAndDedupReceipts.
- TestAddTaskCrashBoundariesSurviveRestart + TestRequestCrashHelper: a real
  controller process killed at the envelope, claim, applied (between export
  commit and ack), receipt (ack written, claim stranded), cleanup, and
  export-write boundaries; two restarts each assert the queryable receipt
  state (rejected / applied / failed), the task count (0 or exactly 1), and
  no stranded claim. The helper reuses the plan-import crash-helper's
  parent/deadline discipline.

The add-plan immediate-receipt gap the review recorded (the caller blocked
for its full wait window) stays with AX-011; AX-009 made the receipts
durable and replay-safe, which is what AX-011's prompt receipts will
return.

docs/AGENT-CONTRACT-MIGRATION.md gained two change-log rows: the on-disk
receipt store with the plan-import-shaped shed acknowledgement, and the
blocked-journal restore action whose command-less form the error schema
always allowed (scripts/runtime-test.py asserted `a["command"]` on every
next action and crashed on the new form; its membership assertion now reads
`a.get("command","")` with the same inspect-T1 requirement).

Verification: gofmt, go vet, and `git diff --check` clean; the focused
request-lifecycle set passes; the full package suite passes (internal/
487.8 s); `make test` — after the runtime-suite assertion widening — passes
end to end (runtime suite 64/64 in 202.3 s, installers, package smoke,
skill regression); `make race` exit 0 (race tests, race build, runtime
suite 64/64 in 239.4 s under the race binary).

## AX-010 working notes, 2026-11-08

Task: expose bounded request queries and waiting reasons. Everything below
was verified in this worktree at 60c2f0e plus the AX-010 changes.

### Decisions

- `looper requests` is one command with two forms, both served by
  docs/contracts/schemas/v2/request-record.schema.json: `requests <id>`
  returns the single `request` record; `requests [--after <id>] [--limit N]`
  returns one bounded page under `requests` with a `list` summary. The
  schema gained the `requests` array and a root `oneOf` that keeps exactly
  one of `request`/`requests` in a document; the request object itself moved
  to `$defs/request` unchanged. A new invalid fixture pins the both-forms
  rejection and a valid fixture pins a page.
- Record order is the order the state holds receipts (the order decisions
  committed), then envelope-only submissions by modification time. `--after`
  is exclusive; an identifier the run no longer holds returns
  `request_after_unknown` (operation failure, exit 1) with a restart action
  instead of a silently empty page. A flag parsed before the command word
  keeps no identifier, so that page starts from the beginning.
- Missing identifiers return `request_not_found` with the retained-record
  count. `--json` without `--contract v2` refuses like `runs` does:
  `contract_version_required` under v2, exit 1 plus stderr text under
  legacy.
- Restart-required settings fields derive from the recorded ack outcome
  string `saved; applies on the next controller run` (the exact text
  applyLiveSettings writes), not from fuzzy matching.
- An unlisted receipt state (corrupt input) renders as a failed record whose
  error names the unrecognized state, never as a state the schema forbids.
- Doctor under contract version 2 serves a new
  schemas/v2/doctor.schema.json: the same observation and findings shape
  plus the bounded request summary (pending, waiting, oldest age, one
  bounded `waiting_on` list of 8 with an omitted count) and detail routes.
  Exit policy resolved per docs/contracts/exit-codes.json note 3: version 2
  exits 0 whatever the findings report; the legacy doctor keeps its frozen
  exit 1 on error-severity findings (TestDoctorExitCodePolicy pins both on
  one unreadable-state fixture).
- Status gains `detail.requests` when anything is pending, and its
  `requests.waiting` count now covers every non-terminal durable request
  (imports saved before the receipt store existed keep counting through
  their own status, deduplicated by request id).

### Coverage

internal/looper/requestsquery_test.go drives the public CLI: single records
(waiting import with wait reason and age, applied settings with applied and
restart-required fields, rejected with safe error evidence and its read-only
route, applied add-task with added ids), plan coverage from the import
record, list paging with no gaps or duplicates, a 254-record history that
stays within 8 192 bytes per page while remaining fully reachable,
submitted envelopes in the list and by identifier, the precise failures
(missing id, unknown cursor, no saved run, legacy refusal, five usage
contradictions), the corrupt-evidence edges (a receipt whose state the
registry does not define renders as a failed record naming it; an
escape-heavy identifier keeps a continuation that does not embed it), and
the read-only discipline (no sidecars, no mutated records). The doctor tests
pin the v2 document against its schema — with requests, without a run, and
with a bounded waiting list and its omitted count — plus both exit policies
and the plain summary. TestV2SuccessKeepsLegacyDocument now pins doctor
serving its version 2 document and the default contract keeping the legacy
one. TestObservationCommandsLeaveStoppedRunUntouched gained
`doctor --contract v2 --json` and `requests --contract v2 --json`.
skills/looper-diagnose/SKILL.md teaches the record query beside its other
evidence commands, with the explicit rule not to read `acks/` or the state
database for a request outcome.

### Live exercise

Built the binary and drove real controllers in throwaway projects:
`looper config --reset` against a live controller produced the applied
settings receipt and the drain produced the applied stop receipt, both read
back through `looper requests` (list and single record, live through-WAL
and after the controller stopped); `looper add-plan` against a second
controller with a stub agent showed the submitted envelope in the list, the
status summary line with the detail route, and the doctor `waiting_on`
entry; missing-id and unknown-cursor queries returned their error documents
with exit 1. The stub-agent run was killed after the check and every
artifact under /tmp was removed. The first attempt at the live exercise
wasted one controller start on a to-do.json whose top-level key was
`version` instead of `schema_version` (the backlog schema rejects unknown
fields); the daemon log names the refusal.

## AX-011 working notes, 2026-11-08

Task: return immediate receipts for CLI mutations. Everything below was
implemented and verified in this worktree at fbc3908 plus the AX-011
changes.

### Decisions

- The immediate receipt is the default under both contract selections, not
  only under version 2. The review evidence for this task recorded plain
  `looper add-plan <path> --json` printing nothing while the controller
  queued and journalled the import, three times (35 s, 40 s, and 20 s caller
  timeouts). A default that still blocks under the legacy contract would
  reproduce exactly that gap, so the `looper.request.receipt` document is
  what `--json` prints for add-task, add-plan, and online config under
  either selection, and plain text renders the same facts (request id, type,
  state submitted, session, query route). `looper stop --contract v2`
  returns the same shape naming the derived stop identity; the plain default
  keeps its frozen lines, which were already immediate.
- Waiting is explicit and bounded: `--wait` opts in and `--wait-timeout
  <seconds>` bounds it (default 30 s; add-plan 60 s through
  planImportWaitJSON). A satisfied version 2 wait prints the request record
  (looper.request.record) read from the run's durable evidence, with the
  terminal acknowledgement as the fallback view when the store read cannot
  serve the record yet; the legacy contract keeps the acknowledgement
  documents and plain renderings it printed before, behind the flag. A
  timeout keeps today's semantics: version 2 exits 5 with request_pending
  and the envelope survives; legacy add-plan prints the queued
  acknowledgement and exits 0; legacy add-task prints the pending outcome on
  stderr and exits 1. `--wait` refuses on stop and names the durable stop
  wait AX-022 owns.
- `publishSettingsRequest` splits publication from the wait:
  submitSettingsRequest keeps the publish-plus-bounded-wait behavior the
  dashboard confirmations and `--wait` use, so the dashboard requeue,
  settings form, and drain controls consume the same operations as the CLI
  without a second mutation path (their waits stay bounded; the dashboard
  notice needs the outcome). `submitPlanImportRequest` returns the request
  so receipts carry its creation time; `submitPlanImport` keeps the
  id-returning form the tests and the attachment use.
- Every returned identifier is queryable. add-task, add-plan, and settings
  identifiers answer from their envelopes; stop had no envelope in the
  directories the request query reads, so collectRequestEvidence now reads
  the scoped stop file as the stop transport's submitted evidence under the
  derived stopRequestID. Doctor and status pending summaries inherit the
  outstanding stop through the same evidence path.
- `request-record.schema.json` gained `plan_coverage.gates` (additive,
  maxItems 16, task_id plus depends_on) with a valid fixture: AX-011
  preserves applied gates beside the task identifiers, coverage, and
  adjustments, in the JSON record and the plain rendering.
- The draining and held-input cases explain themselves at submission time in
  the plain receipt: a plan submitted to a controller already draining stays
  queued for the next run (drainingImportNote; requests are still answered
  during a drain — only imports wait — so the note is add-plan only), and an
  add-task against a task file whose content changed against the accepted
  export names the conflict the controller will answer with
  (heldInputNote, which mirrors the AX-018 equivalence rule so a
  formatting-only edit never triggers it). The receipt schema carries no
  free-text field, so these notes ride the text form; the record carries the
  decided outcome.
- commands.json marks add-task, add-plan, config, and stop implemented with
  the receipt as their version 2 document (stop's row moves to AX-011 for
  the receipt; AX-022 keeps `stop --wait`). The migration guide gained the
  dated change-log row recording the legacy behavior change; the frozen
  acknowledgement schemas and their byte fixtures are untouched because the
  acknowledgements still print, behind `--wait`.

### Coverage

internal/looper/receipt_test.go drives the public command paths:
TestMutationReturnsImmediateReceiptDuringLongPhase (both contracts, one
schema-valid receipt document, sub-five-second return, envelope surviving,
no invented acknowledgement), TestReturnedReceiptIDIsQueryable (add-plan,
add-task, and stop receipts all answered by `looper requests <id>
--contract v2 --json` as submitted records, stop through the stop file),
TestMutationWaitFlagValidation (parse refusals for --wait on stop, status,
and events; the AX-022 pointer; --wait-timeout without --wait; a zero
bound), TestMutationWaitTimeoutIsAnOutcome (exit 5, request_pending, retry
yes, envelope intact through --wait-timeout), TestMutationWaitReportsTheRecord
(a live engine applies the add-task and the version 2 wait prints the
applied record with the added task identifier), the draining and held-input
notes (including the equivalent-formatting non-hold), gates in the record's
JSON and plain forms, and the unchanged legacy stop text. The two pinned
error tests that drove the old blocking default (TestV2ConflictError,
TestV2PendingRequestExit) now pass --wait explicitly, which is exactly the
behavior split AX-011 makes.

Live exercise is recorded below in the session log section for AX-011.

### Live exercise (2026-11-08)

Built the binary and drove one throwaway project (registered in the resource
cleanup file, removed with it): a detached controller with a stub coding
agent that sleeps 300 s, so the controller sat five minutes deep in its
synchronous planning phase — the exact shape of the recorded review
evidence.

- `timeout 20 looper add-plan plan.md --json` (legacy, no --contract)
  printed the receipt document at once and exited 0 — the review gap is
  closed on the recorded invocation.
- The returned identifiers stayed queryable live and after the controller
  stopped: `looper requests <id> --contract v2 --json` answered for the
  add-plan, add-task, and stop receipts; the stop answered through the stop
  file while the controller drained.
- `looper stop --contract v2 --json` returned the stop receipt
  (`stop-<session>`, submitted). The stub then produced an invalid planner
  result, so the controller ended through its error path instead of a drain
  boundary; releaseStopRequests recorded the terminal rejected outcome ("the
  controller ended before it could honor this stop request") and the record
  stayed queryable on the stopped run — the full submitted-to-terminal
  lifecycle through one identifier.
- `looper add-plan --contract v2 --json --wait --wait-timeout 3` exited 5
  after 3.02 s with one `request_pending` error document (retry yes), and
  the import envelope survived; the queued imports and the add-task request
  remain for the next controller, exactly as the durable envelopes promise.
- Doctor and status showed the pending summary (3 queued, oldest age,
  bounded waiting_on list) while the requests were outstanding.

The applied --wait path is pinned by TestMutationWaitReportsTheRecord against
a real engine (store, export, and receipt), which the live stub's invalid
planner result could not reach.

### Verification

gofmt, go vet, and `git diff --check` clean; the focused receipt set passes;
the full package suite passes; `make test` passes end to end (unit, vet,
installers, runtime suite 64/64, package smoke, skill checks); `make race`
exits 0 (race tests and the race runtime suite 64/64 in 188 s).

## AX-012 working notes, 2026-11-08

Task: make retries idempotent with caller keys. Implemented and verified in
this worktree on top of the AX-011 integration.

### Decisions

- One key mechanism, two resolution points. The submitting command resolves
  the key against the retained receipts before publishing (a match returns
  the original request as the immediate receipt with `duplicate: true`, or
  its record when a `--wait` finds the original already decided; a changed
  payload is the structured `idempotency_key_conflict` refusal, exit 1), and
  the controller resolves it again at claim time, before any session check.
  The claim-time pass is the authority: two submissions that race ahead of
  any receipt both publish, and the second still answers from the first
  request's receipt, so one mutation applies. The pre-claim pass only saves
  the envelope and answers a retry after lost output immediately.
- Keys resolve inside the request type and the run: `requestByIdempotencyKey`
  matches `Type` and key over the saved receipts, which are per project, so
  the same string under add-task and add-plan is two keys. The canonical
  payload digest excludes transport fields (identifier, session, submitter,
  creation time), so a retry after a controller restart still matches; a
  plan import's digest is over the per-file content digests, never the
  paths, so the same bytes return the original wherever they came from.
- The receipt carries `idempotency_key`, `payload_digest`, and `duplicate`
  exactly as the published request-receipt schema already declared them
  (AX-001 anticipated the fields); the request record exposes the key, in
  JSON and in plain text.
- Claim-time resolution runs before the stale-session check in all four
  settings-family appliers (add-task, settings, requeue) and in
  `acceptPlanImport`, because a restart retry targets a new session: the
  recorded outcome must answer, not a stale-session refusal followed by a
  second mutation. Requeue takes the shared resolution even though no CLI
  path sends it a key today; the envelope field is shared, so a hand-written
  keyed requeue gets the same guarantee.
- Terminal originals replay their recorded acknowledgement under the claimed
  request's identifier, and the mirror receipt names the original
  ("idempotent replay of request X") without taking over the key — the
  earliest receipt keeps resolving, so mirrors cannot shadow the original.
  An original still in flight is refused with the original named ("belongs
  to request X, which is still waiting; query that request"), and the mirror
  stays terminal, so nothing reads as pending work the controller owes. A
  failed add-task original (for example a rolled-back export) replays its
  failure: a retry under the same key never re-applies, which is the point
  of the key; the caller picks a new key after reading the recorded reason.
- An import keyed against a queued original is refused naming it; keyed
  against an applied original it takes the existing content-dedup answer
  (ack plus "matches import" mirror); keyed against a failed original it
  replays the failure rather than re-running the analysis. The pre-existing
  digest dedup (`appliedByDigest`) is untouched: it is content dedup, not
  key dedup, and distinct keys with identical plan content still both
  answer from one applied import.
- Refused envelopes keep their key with the digest the refusal could
  compute. A plan import refused before its content was read (unreadable
  plans, queue shedding) records the key with an empty digest, and a later
  reuse of that key conflicts instead of replaying — an unverifiable
  payload never produces a false replay. `requestPayloadDigest` returns ""
  for a plan import with no content digests for the same reason.
- Bounding: keys are 1-128 bytes of valid UTF-8 without control characters,
  refused at parse (`option_value_invalid`), at publication, and at envelope
  load (an oversized key makes the whole envelope invalid, exactly like an
  unsupported version). `--idempotency-key` is `option_command_mismatch`
  outside add-task, add-plan, and config; `looper stop` derives its request
  identity from the controller it targets (stopRequestID), which the
  refusal message records.
- Retention, documented in AGENT-CONTRACTS.md, the migration guide, and
  README: a key answers from the retained request receipts. Undecided
  receipts always stay; at most the newest 200 decided receipts stay per
  run, oldest pruned first, so a key whose receipt was pruned behaves as
  fresh. Acknowledgement files are swept after ten minutes and are transport
  only; the receipts are the durable answer.

### Acceptance coverage (internal/looper/idempotency_test.go)

- `TestAddTaskKeyReplayAppliesOneMutation`: submit keyed, apply once, retry
  after lost output returns the original request (duplicate receipt,
  schema-validated) and publishes nothing; the task exists exactly once; the
  retained record names the key.
- `TestAddTaskKeyConflictRejectsChangedPayload`: changed content under the
  same key is the structured `idempotency_key_conflict` refusal (exit 1)
  with the original named, before any envelope exists; the legacy contract
  keeps its one-line refusal.
- `TestAddTaskDistinctKeysApplyTwice`: distinct keys with distinct batches
  both apply; the same batch under a third key reaches backlog validation,
  not the key layer — no global content dedup.
- `TestAddTaskKeyConcurrentSubmissionsApplyOnce`: two envelopes that both
  published before any claim apply one task; both acknowledgements answer
  applied, the second from the first's receipt.
- `TestAddTaskKeyRestartReplay`: a retry envelope reaching a new controller
  session answers from the recorded receipt before the session check; one
  task; the mirror names the original.
- `TestAddPlanKeyLifecycle`: a queued keyed import refuses a same-key retry
  naming the original; after apply, the same bytes from a different path
  replay the applied result; changed content under the key is rejected; one
  import record throughout.
- `TestAddPlanKeySubmissionAndResubmission`: the CLI carries the key on the
  envelope and the receipt; racing submissions both publish and still queue
  one import; with a receipt retained, the same key returns the original
  and changed content conflicts.
- `TestSettingsKeyReplayAndConflict` and `TestKeyScopedToOperation`: the
  settings family records, replays, and conflicts on keys; the same key
  under another operation is a different key.
- `TestIdempotencyKeyOptionParsing` and `TestEnvelopeBoundsIdempotencyKey`:
  the option surface and the key bound at parse, publication, and load.
- `TestRequestRecordNamesKey`: the public record names the key in JSON and
  plain text.

### Live exercise (2026-11-08)

Drove one throwaway project (registered in the resource cleanup file, removed
with it) through a detached controller built from this tree. The first start
accidentally planned with the real claude agent — the stub belongs in
CLAUDE_BIN before `looper start` — so the run was stopped at once; one short
planning call and one worker attempt on the one-task backlog went out before
the drain. Everything after that used a local stub script.

- `looper add-task tasks.json --json --idempotency-key release-1` returned
  the immediate receipt with the key and payload digest; the applied record
  named the key, the affected task, and the added task identifier.
- Retrying the same key returned the original request as a `duplicate: true`
  receipt (exit 0) with no second envelope; the plain form printed the
  original identifier and its state.
- Changed task content under `release-1` exited 1 with the one-line refusal
  under the default contract and the `idempotency_key_conflict` document
  under version 2.
- The same batch under a new key (`release-2`) published a fresh request that
  the backlog's own duplicate-identifier validation refused — the key layer
  performed no content dedup.
- `looper add-plan plan.md --idempotency-key import-telemetry` queued and
  applied (T003 added); the same key with the same bytes returned the
  original import as a duplicate receipt, and changed content under the key
  conflicted.
- After `looper stop` and a fresh controller session, the same add-task key
  still returned the original request (recorded by the earlier session) and
  the task existed exactly once.

### Verification

gofmt, go vet, and `git diff --check` clean; the focused idempotency and
request-family suites pass; `go test ./...` passes end to end (504 s);
`make test` passes (unit, vet, installers, runtime suite, package smoke,
skill checks); `make race` exits 0 (race tests and the race runtime suite
64/64 in 210 s). The `build/` artifact `make race` leaves behind is
gitignored and was removed.
## AX-019 working notes, 2026-11-08

Task: cancel tasks through checked controller requests. Implemented and
verified in this worktree on top of the AX-012 integration (edfc65a).

### Decisions

- Public request type `cancel-task` (the name the receipt and record schemas
  and AGENT-CONTRACTS.md already enumerate); internal envelope type
  `cancel`. New command `looper cancel <task-id> [--cascade] [--wait]
  [--wait-timeout] [--idempotency-key]`. Controllers advertise cancel-task
  in capabilities; the absent-metadata base set is now an explicit frozen
  list without it, so a client still refuses before publication against any
  controller that cannot answer it. The publication gate additionally
  refuses an envelope type this executable itself cannot claim, whatever its
  public name — the existing unknown-envelope test kept its meaning.
- New `cancelled` task status: terminal, its own representation, never
  encoded as done. Both schema copies (in-code and to-do.schema.json) gained
  the enum value; old backlogs stay valid and a pre-AX-019 saved state loads
  with no cancellations (additive). Cancelled work never satisfies a
  dependency, never re-enters Ready(), takes no default plan write scope
  (Plan.Validate), and leaves the planner task index.
- The CLI computes the expected revision (hashJSON of the task) from the
  caller's task file; the controller compares against the live backlog. The
  guards mirror requeue: replay by identifier or caller key before the
  session check, the input-wait and held-edit conflicts (AX-018 equivalence
  respected), unknown/done/already-cancelled refusals, and the revision
  conflict. Every refusal records a rejected receipt and changes nothing.
- Dependents: live (not done, not cancelled) transitive dependents are
  refused by name without --cascade; with it they cancel in one decision
  beside the target. Done dependents keep their history.
- Pending versus active cancellation: with no blocking attempt the cancel
  applies at the claiming boundary. With one, the decision is durable (a
  waiting receipt with reason active_work plus a PendingCancellation in
  State.Cancellations), dispatch skips the decided set, and the drive at
  every loop boundary — also before both drain exits — applies it once the
  work drained. A waiting acknowledgement exits 0 under both contracts; the
  record is the answer. A restart between decision and drain retains both,
  and a claim replay after a crash between the decision save and the ack
  write records the decision once.
- The live exercise exposed a deadlock in the first cut: a resume attempt
  counted as active work, but dispatch skips the decided set, so the resume
  never relaunched and the drive waited forever. Fix: resume is retained
  restartable work, not live work — cancelBlockingAttempt excludes it, and
  commitCancellation retires a cancelled task's resume attempts to the new
  terminal attempt phase `cancelled`. The phase is honored everywhere a
  done/blocked attempt is skipped (recovery re-drive, retained(), compatible,
  replaySafeRetainedWork, workRetained, refresh baseline pin, findings
  activity, status claims, view attempts, retained task ids, recovery
  preview), and stagedBacklogRequest now stages attempt phases so the failed
  export rollback restores them.
- Active results are preserved: the in-flight worker finishes first and its
  verified result still publishes through the checks. A task that completed
  before the boundary keeps its accepted result; the cancellation then
  records a rejected outcome naming it (never discards finished work).
  Done/blocked attempts of cancelled tasks keep their commits and summaries
  for inspection; inspect shows the retired attempt as historical.
- Application goes through the shared staged backlog protocol with the same
  rollback on a failed export (a failed receipt, a persisted rollback, a
  poisoned engine), and clears the plan signature while keeping the live
  plan, exactly as requeue does. A receipt that already decided is never
  re-driven.
- Observability: journal kinds `cancel-pending` and `cancel` carrying the
  session, request id, task ids, and completed-first list;
  `looper requests` serves the records; `status --contract v2` counts
  `work.counts.cancelled` (optional, omitted when zero; the schema's counts
  allow it) and the plain rendering names the count; `status --ls
  cancelled` lists them.

### Coverage

internal/looper/cancel_test.go drives the engine and the public CLI:
TestCancelAppliesCheckedRequest (statuses, export, receipt, retained result,
event identity, replay), TestCancelGuardsRefuseWithoutMutation (six
refusals, each with an unchanged backlog and a rejected receipt),
TestCancelDependentsRefusedThenCascaded (refusal names them; cascade cancels
the transitive live set; done dependents keep history),
TestCancelWaitsForActiveWorkThenApplies (waiting receipt, durable decision,
dispatch skip, no drive under live work, drain applies, result kept),
TestPendingCancelKeepsCompletedWork (completed-first rejection),
TestCancelRestartRetainsDecision, TestPendingCancelDecidedOnce (replayed
decision; terminal receipt never re-driven),
TestPendingCancelWaitsForHeldEdit, TestCancelExportFailureRollsBack,
TestCancelIdempotencyKey, TestCancelledStatusMigrationKeepsOldBacklogs
(pre-AX-019 backlog and saved state, cancelled dependency never satisfies,
no plan scope for cancelled work), TestCancelRetiresResumeAttempt (the live
deadlock), TestCancelCLIReceiptAndQuery (receipt, queryable record, live
engine decides the envelope, task_not_found, bare usage error),
TestCancelWaitReportsRecord and TestCancelWaitReportsWaiting (--wait against
a live engine), TestCancelOptionParsing (--cascade scope, both schema
copies carry the enum). Contract fixtures: applied-cancel and waiting-cancel
records, a cancel-task receipt, the status-compact counts property, and the
commands.json row.

### Live exercise (2026-11-08)

Drove one throwaway project (registered in the resource cleanup file) with
a detached controller and a stub claude that answers each role through a
result envelope. The stub needed three attempts to get right: the prompt
travels on stdin, and the runner requires a claude stream-json result
envelope, not a bare JSON line.

- `looper cancel T001` against a task with a live dependent: rejected
  naming T002. `looper cancel T004` (done): rejected, accepted work stays.
  `looper cancel T003` (idle): applied at once, status cancelled, `status
  --ls cancelled` and the cancelled count agree.
- `looper cancel T001 --cascade --wait`: the waiting record with reason
  active_work and the decided set {T001, T002}, exit 0.
- SIGKILL of the controller, restart: the waiting receipt and the decision
  survived. The first binary left the resumed attempt stuck (the deadlock
  above); after the fix the restart retired the resume attempt, cancelled
  both tasks, and moved the receipt to applied with the recorded summary.
- The exported task file with three cancelled statuses validates against
  the shipped schema (checked through the in-tree validator), and inspect
  reports the retired attempt as historical.

### Verification

gofmt, go vet, and `git diff --check` clean; `go test ./...` passes;
`make test` exits 0 (unit, vet, installers, runtime suite 64/64, package
smoke, skill checks); `make race` exits 0 (race tests and the race runtime
suite 64/64 in 224 s). The `build/` artifact make race leaves behind is
gitignored and was removed.

### Repair 2: schema copies lag the engine, 2026-11-08

The combined verification failed `make test` on two tests:
TestShippedSchemaMatchesDefault (to-do.schema.json differed from the
in-code default) and TestCancelOptionParsing (the shipped schema carried
no `cancelled`). One root cause: the engine schema gained the `cancelled`
status, but the shipped copy was never regenerated. The same drift sat in
three published contract schemas — v2 inspect-compact, legacy inspect,
legacy status — whose task-status enums stop at done, so an inspect or
status document naming a cancelled task would violate its published
contract.

- Regenerated `to-do.schema.json` from the in-code default (byte equal
  again) and added `cancelled` to the three published task-status enums.
  Both changes are additive: old documents and old backlogs stay valid.
- Added TestContractTaskStatusEnumsCoverEngineStatuses: the in-code
  backlog schema is the source of truth, and every published schema that
  constrains a task status (detected by an enum that lists `todo`, which
  separates task statuses from request, recovery, and attempt-summary
  status enums) must accept each engine status. Verified the guard fails
  on a stale enum and passes on the restored one.
- Added document-level exposure tests the first attempt lacked:
  TestStatusCompactCountsCancelledWork (the compact document carries
  work.counts.cancelled, validates against the published schema, and the
  plain rendering states the withdrawn work) and
  TestInspectCompactServesCancelledTask (the inspect document carries the
  cancelled status with the retained attempt and its recorded result, and
  validates against the published schema).
- Recorded the enum extensions in the AX-019 migration row and completed
  the AGENT-CONTRACTS outcomes paragraph (--ls cancelled, inspect status).

### Repair 2 live exercise (2026-11-08)

One more detached-controller run (stub agents, resource-prefixed project,
cleanup registered) through the whole surface: the dependent refusal
becomes a rejected record naming the dependent; an idle task applies at
once; cancels under active work wait with reason active_work and exit 0;
the same idempotency key returns the original request with duplicate
true; the task that finished first keeps its accepted result (rejected
record naming it) while the blocked attempt's task cancels after drain;
status counts, --ls cancelled, inspect status, and cancel/cancel-pending
journal events agree; the exported backlog holds cancelled, not done; and
after stop/start the decisions, counts, and already-cancelled refusal all
survive. Full battery `make test` exits 0 over the repaired tree.

### Repair 3: the shipped schema never left the working tree (2026-11-08)

Both failed checks showed the same two failures while every other suite
passed: TestCancelOptionParsing (`shipped schema: <nil>`) and
TestShippedSchemaMatchesDefault. The root cause of the repair-2 miss:
`to-do.schema.json` is untracked and gitignored (it is runtime output the
engine writes when missing), so the fix lives only in the working tree.
Repair 2 regenerated it from a stale binary whose bytes came out identical
to the HEAD-era copy, so git saw no change at all and the candidate kept
the stale file. "Byte equal again" was the symptom, not the proof.

- Regenerated `to-do.schema.json` from the compiled `backlogSchema` const
  of the current sources (a throwaway in-package test dumped the exact
  bytes), then confirmed live that a freshly bootstrapped project's
  engine-written schema is byte-identical to the shipped file.
- Aligned TestCancelOptionParsing with TestShippedSchemaMatchesDefault:
  a missing shipped copy (fresh clone, engine never ran) now skips like
  its sibling instead of hard-failing; a present copy still must carry
  `cancelled`.
- Live detached-controller smoke re-run, all assertions passing: refusal
  names the dependent (T2) without mutation; --cascade under active work
  records a pending cancellation that applies at the drain boundary while
  the accepted T3 result stays done; the same idempotency key with the
  same revision returns the original receipt with duplicate true, and the
  same key after the revision changed is rejected as changed content;
  counts.cancelled, backlog statuses, inspect status, and cancel events
  agree; stop/start retains decisions and refuses the already-cancelled
  task again.

### Repair 4: the shipped schema ships tracked, 2026-11-08

The section above ended green in its own tree, but combined verification
failed the same two guards with a shipped copy that was present and stale.
The evidence sat in this round's fresh worktree: `to-do.schema.json`
carried the bootstrap timestamp and no `cancelled`. The managing
controller is an installed build without AX-019, and the engine writes the
schema beside the task file whenever it is missing (engine.go). A check
worktree assembled from tracked content never carries an ignored file, so
the first engine to touch it — the controller, not the candidate — decided
its bytes. Every fix confined to the ignored file loses that race.

- `to-do.schema.json` is now a tracked file (the task contract's file list
  already named it). `.gitignore` dropped the rule with a comment, and the
  file ships the compiled `backlogSchema` bytes (1680 bytes, 0644; the only
  delta from the stale copy is the status enum line). The engine writes the
  file only when it is missing, so no writer, old or new, can overwrite the
  tracked copy.
- Transport proof, not local proof: rebuilt the check assembly the way
  verification does — `git archive HEAD` plus the uncommitted candidate
  diff applied in a scratch tree with no ignored files. The shipped copy
  arrives, TestShippedSchemaMatchesDefault and TestCancelOptionParsing pass
  by verifying it, and a planted stale copy still fails the guard.
- Updated the `types.go` comment and the AGENT-CONTRACTS.md on-disk schema
  row: the repository tracks its copy, and the engine writes one beside a
  task file only when none exists.
- Papercut pc_01M6YK03V1B2W23X3Y471RGS44 records the root cause; the
  lagging installed controller is T053's territory.
- This round changed no engine behavior (file tracking, comments, docs).
  The behavioral acceptance evidence stays the two live exercises above
  plus the suite: `make test` exits 0 over the repaired tree — unit, vet,
  installers, runtime suite 64/64, package smoke, and skill checks.

### Repair 5: the tracked copy reached the index, 2026-11-08

Repair 4 still failed the same two guards, now with a stale copy in the
check tree again. The miss sat one layer above repair 4's diagnosis: the
retained candidate showed `to-do.schema.json` as `??`, not `A`. Repair 4
regenerated the file and dropped the ignore rule, but the file never
entered the candidate index, so an assembly that carries tracked content
still received no copy — and the first engine to touch the assembled
tree, the installed controller without AX-019, wrote its stale default
through the write-if-missing path. Same race, new layer: a fix in the
working tree is not a fix in the index.

- Regenerated `to-do.schema.json` from the `backlogSchema` const (1680
  bytes, sole delta stays the status enum line) and staged it, so the
  candidate index — what check trees assemble from — carries the copy.
  The write-if-missing engine path can no longer fire in an assembled
  tree, because the tracked copy exists from checkout on.
- Closed the skip hole both guards had: `TestShippedSchemaMatchesDefault`
  and `TestCancelOptionParsing` now fail when the shipped copy is absent.
  A tracked artifact missing from a tree means the assembly dropped
  tracked content; the skip (a repair 2 alignment) is exactly what let
  local trees verify while check trees silently lost the pinned copy.
- Verified the transport this round's failure mode targets: built a
  scratch tree from the candidate index alone (`git checkout-index -a`,
  no untracked files at all) — the copy arrives and both guards pass
  there; they also pass in the working tree. Full `make test` exits 0
  over the repaired tree (unit and vet, installers, runtime suite,
  package smoke, skill checks; `internal/looper` ok in 467 s).
- No engine behavior changed (file bytes, index state, two test guards).
  The acceptance evidence stays the retained suite plus the two live
  detached-controller exercises recorded above.

### Repair 5 correction: the staging did not survive, 2026-11-09

The staging recorded above did not reach the next verification. The
retained tree held `to-do.schema.json` as `??` again, and the disk copy
was the installed controller's stale default: 1667 bytes, mode 0600, no
`cancelled` — exactly the 13-byte status-enum delta from the compiled
const. Verification failed the same two guards on that copy, so whatever
`git add` the previous round performed never persisted into the retained
candidate index (the `.gitignore` rule-drop did persist, so only the new
file's index entry went missing).

- Regenerated the file from the compiled `backlogSchema` const again
  (dumped through a throwaway in-package test, then removed it), installed
  it at 0644, and staged it. `git status` now shows `A to-do.schema.json`
  alongside the staged `.gitignore` fix, and the on-disk bytes match the
  const exactly.
- Transport proven under both assembly models this time: a
  `git checkout-index -a` scratch tree (index-only, no untracked files)
  and a `git archive HEAD` plus `git diff HEAD` scratch tree both carry
  the copy, and both guards pass in both trees. Planting the stale
  copy into the scratch tree fails exactly the two guards this round
  opened with — the guards verify, they do not skip.
- The durable property is now redundant: the correct bytes sit in the
  working tree AND in the candidate index, so any assembly model — raw
  copy, index checkout, or archive-plus-diff — receives them, and the
  write-if-missing engine path cannot fire because the file exists from
  checkout on.

### Repair 6: the shipped copy moved off the control-file path, 2026-11-09

Repair 5's staging was real and still lost. The fresh worktree this round
opened with carried `to-do.schema.json` as `??` again, 1667 bytes, mode
0600, no `cancelled` — the run-root seed's exact bytes and mode. Reading
the controller's own assembly code (not a scratch stand-in) shows why no
index state can ever carry that path, in this run or after it:

- `Repository.Excluded` always lists the task file and the schema
  (git.go: `Excluded: []string{rel, relSchema}`), and `SnapshotFrom`
  force-removes every excluded path from the snapshot index before
  `write-tree`. Every result commit, every repair round, forever: the
  schema at the root cannot enter a candidate tree. The candidate's own
  code keeps this rule, so even a controller built from this candidate
  would strip the same path.
- `Workspace` seeds each assembled tree by copying the run root's
  `to-do.schema.json` (git.go, mode 0600) beside the task file. The run
  root's copy was written 2026-10-11 by the installed pre-AX-019
  controller and predates `cancelled`. That copy — not any candidate
  content — is what both guards read in every check tree.

So repairs 4 and 5 pinned the right bytes at a path the assembly always
replaces. Their scratch proofs (checkout-index, archive-plus-diff) tested
transports the runner never performs. Nothing validates the backlog
against the on-disk schema file; the engine embeds the `backlogSchema`
constant in prompts directly, so the file is advisory copy for agents.

- The shipped reference copy is now tracked content at
  `docs/to-do.schema.json` — a path `Repository.Excluded` does not match,
  so it rides the snapshot, the result commit, and the merge like every
  other tracked file. Generated from the compiled const (byte-exact by
  construction, 1680 bytes), byte-pinned by the relocated
  `TestShippedSchemaMatchesDefault`, and covered by the shipped-copy
  assertion in `TestCancelOptionParsing`. Both guards anchor the path at
  the test file (`runtime.Caller`), as the published-enum walker already
  did, because package tests chdir into temporary projects.
- The root `to-do.schema.json` is runtime output again: the `.gitignore`
  rule is restored, anchored (`/to-do.schema.json`). Unanchored, the
  pattern matches at every depth and also ignores `docs/to-do.schema.json`
  for any fresh index — exactly what an intermediate assembly probe
  caught this round: `git add` refused the docs copy while
  `check-ignore` stayed silent because the real index already tracked it.
- Transport proven under the runner's own sequence, not a stand-in: a
  result commit built through a temp index seeded at HEAD (`add -A`,
  force-remove of the excluded control paths, `write-tree`,
  `commit-tree`), its tree extracted like the assembly does, the stale
  run-root seed planted beside the task file the way `Workspace` does —
  and both guards pass in that tree. Tampering with the docs copy fails
  both guards; removing it fails both (no skip). The root seed's stale
  bytes no longer matter to verification.
- Docs and comments updated (`AGENT-CONTRACTS.md` on-disk schema row,
  the `types.go` schema comment) to name the docs copy as the shipped
  reference and the root file as runtime output.
- The stale run-root seed still misleads agents that read the file in
  fresh worktrees (the prompt carries the current constant regardless).
  Refreshing it belongs to the installed-controller refresh task, which
  already carries the papercut and this run's evidence.

## AX-017 checked recovery application, 2026-11-09

Requirements: docs/AGENT-EXPERIENCE-PLAN.md AX-017. `looper recovery --apply
<choice> --token <token>` applies one choice the AX-016 preview enumerated.
The implementation lives in internal/looper/recovery_apply.go (request
processing, checked application, stopped-run path, CLI reporting), with the
preview changes in recovery_preview.go and the protocol additions in
settings.go, idempotency.go, capabilities.go, config.go, cli.go, and run.go.

- Two transports, one application. A live controller claims a `recovery`
  request envelope at a loop boundary through the same processors cancel
  uses (processRecoveryRequests, added to processControllerRequests after
  cancel); the CLI returns the immediate receipt, and --wait waits bounded
  for the decided record. A stopped run applies under the repository lock
  the controller itself takes (lockRepository after OpenRepository with
  GitInit off), opens the store read-write, and applies the same
  applyRecoveryRequest on a bare engine with no controller identity and no
  agents; the decided record reports at once. The request type is public
  name `recovery` (the receipt and capabilities schemas already enumerated
  it); controllers advertise it, the frozen absent-metadata base set stays
  without it, and validateRequestPublication refuses before any envelope is
  queued against a controller that cannot answer it.
- The checked core is the token. Every application re-derives the preview
  token from the state it is about to change — the live engine state for a
  claim, the loaded state for a stopped run (collectRecoveryEvidenceFor
  takes the state explicitly) — and refuses a stale preview with a rejected
  receipt and no mutation. A concurrent edit therefore survives untouched,
  whatever choice the preview enumerated; both are pinned live.
- `restore-task-file` returns the accepted bytes. The source is byte-pinned
  through restoreSourceFor: the retained accepted copy when it holds exactly
  the saved digest, else the canonical projection of the saved backlog when
  its bytes digest to the same value (a pending export mutated the saved
  backlog, so only the retained copy answers there). Without a source the
  application keeps the edit and names the limitation; the preview reports
  the same choice as blocked with that evidence, so the offered command and
  the running application cannot disagree. The write is atomic, so a crash
  leaves the edit or the complete accepted bytes; a crash between the write
  and its receipt leaves a recoverable outcome — the next preview reports
  the match and a retry refuses without mutating anything (pinned).
- `import-backlog` applies the external edit. An equivalent edit (AX-018)
  adopts the observed bytes as the accepted export — the finding key
  `ax017-apply-equivalent-formatting` closes here. A real edit imports
  through the T058 path (importRetainedEdit → refreshHeld), never a second
  import, and only when every retained result replays AND the edit leaves
  every retained task's contract intact: the next startup compares the
  retained attempts against the imported backlog, so a contract-changing
  edit would strand the work at the task-contract guard. The preview gates
  the same two conditions (replaySafe computed once beside the guard;
  importBreaksContracts recorded where the contract guard computes its
  mismatch list under importsHeldEdit) and reports blocked with the named
  limitation. With no retained work the choice is unsupported: the next run
  starts a new baseline from the edit.
- A live controller owns its drained boundary: an import while work is in
  flight is refused (AckConflict naming the boundary, before the token
  check), because the boundary that drains the work imports the edit
  itself. A restore applies at any boundary; the stopped-run path has no
  live work and applies either choice. resume and publish-retained stay
  refused pointing at `looper`; discard-retained stays refused as the force
  action; an unknown choice is refused naming the choice.
- The token derivation includes the event high-water mark, so a live
  controller that journals between the preview and the claim (for example
  the backlog-hold note an edit triggers) makes its own preview stale. That
  is conservative and honest: the live exercise hit exactly this once (the
  hold event landed between preview and claim), the refusal changed
  nothing, and a fresh preview applied on the second attempt.

### Bug the live exercise caught: choice refusals lost their receipts

The first live run answered the discard-retained request with the right
acknowledgement (the transport) but recorded no receipt (the durable
answer): commitRecoveryReceipt built a fresh RequestRecord with an empty
State and early-returned, because requestStateTerminal treats an unlisted
state as terminal so unknown records are never re-driven. The stale-token
and shape refusal paths used rejectRequestReceipt and were unaffected; only
the choice-dispatch refusals (discard, resume, publish, unknown choice, the
import limitations) lost their queryable outcome. Fixed by starting the
fresh receipt in the submitted state; TestRecoveryApplyUnsupportedChoices
now asserts the refused choice keeps a rejected receipt, and the fixed
binary was re-exercised live (recovery-aac17e6bbc77fd2c, rejected, durable).

### Pre-existing hazard observed live (not introduced, guarded here)

While demonstrating the live restore, the controller's own held-boundary
import (the live form of the T058 import, refreshHeld at the drained
boundary) imported an edit that changed a retained task's contract; the
buffered result then failed the contract guard and the controller exited
with the work retained. The startup import has the same property when the
edit changes a retained contract. AX-017's application refuses such edits
(retainedContractBreakers), and the preview's contract guard already
reports them, but the engine's own import paths do not gate on this. Left
as a follow-up finding with the live evidence; not changed in this task.
T119 later closed it: both engine import paths gate on the same
retainedContractBreakers predicate, so the import refuses and the hold
stands.

### Coverage

internal/looper/recovery_apply_test.go drives the engine and the public
CLI: TestRecoveryApplyRestoresTaskFile (accepted bytes, applied receipt,
journaled event with request identity, retained attempt untouched),
TestRecoveryApplyStalePreviewRefusesWithoutMutation,
TestRecoveryApplyPreservesConcurrentEdits (both choices),
TestRecoveryApplyImportBacklogReplaysRetainedResults (T058 import applied,
then a resume with CLAUDE_BIN pointed at a stub that fails when invoked:
the attempt re-prepares as ready, never resume-phase work),
TestRecoveryApplyAdoptsEquivalentFormatting,
TestRecoveryApplyUnsupportedChoicesRetainWork (discard with its receipt,
resume and publish routing, unknown choice, non-replayable edit,
contract-changing edit, sourceless restore),
TestRecoveryApplyLiveControllerRequestPath (immediate receipt then applied
claim through processRecoveryRequests, in-flight import refusal, older
controller capability refusal with no envelope, session-change refusal),
TestRecoveryApplyCrashLeavesRecoverableOutcome (restore interrupted before
its receipt, dead-submitter envelope swept to a rejected receipt),
TestRecoveryApplyIdempotencyKey (same key and token replays the original;
changed token conflicts), TestRecoveryApplyOptionParsing (both operations,
token shape, exclusivity), TestRecoveryApplyClaimRefusesUnsupportedEnvelope,
TestRecoveryApplyRouting (run_not_found, unverifiable controller metadata,
no envelope), and TestRecoveryApplyHoldsRepositoryLock. The preview tests
pin the new choice enumeration and the restore command mode with the token.

### Live exercise (2026-11-09)

Three throwaway projects under the resource prefix with the cleanup
registered and later executed (idempotent, ownership-marked). All
assertions passed:
- Stopped run with a replay-safe retained result: preview offered
  import-backlog available; the stopped-run apply imported the edit with
  zero agent invocations; the resume replayed the retained result (only the
  follow-up task's worker ran) and the goal completed exit 0.
- Live controller: restore submitted through the request protocol returned
  the immediate receipt, the controller claimed it at its boundary, and the
  applied record named the canonical-export restore source; the in-flight
  import request was rejected naming the drained boundary; a stale preview
  (the controller journaled after the preview) was rejected with the newer
  edit preserved byte-for-byte; discard-retained was refused and the
  retained work stayed.
- Second import-backlog live apply after the receipt fix: applied with zero
  agent invocations, the resume ran only the review agent and no worker.

### Verification

gofmt and go vet clean; `go test ./...` passes (internal/looper 441 s);
`make test` exits 0 (unit, vet, installers, runtime suite 64/64, package
smoke, skill checks) and `make race` exits 0 (race tests and the race
runtime suite 64/64 in 240 s; the build/ artifact make race leaves behind
is gitignored and was removed). A focused race run on the final tree, after
the last flag-validation tightening landed while the race battery ran,
passes as well. The shipped schema copy at docs/to-do.schema.json is
untouched (no backlog schema change in this task); the recovery-preview
schema gained the `import-backlog` choice name (additive) and the fixtures
were updated to match, with the retained-backlog-edit fixture's guard
verdicts refreshed to the AX-018 formatting semantics so the fixture no
longer contradicts the served document.

## AX-020 working notes, 2026-11-09

Task amendment through checked controller requests. Requirements:
docs/AGENT-EXPERIENCE-PLAN.md AX-020; acceptance: valid pending edits apply
once, concurrent/stale edits conflict without loss, unsafe active edits
explain the boundary, restart preserves both history and applied amendment
receipts.

Design (mirrors AX-019 cancel, reuses the AX-009/011/012 machinery):

- Command `looper amend <task-id> <task.json>`, envelope type `amend`,
  public request type `amend-task` (the name the receipt/record/capabilities
  schemas already enumerate). Payload: TaskID + TaskRevision (hashJSON of
  the task the caller's task file holds, computed CLI-side exactly like
  cancel) + Tasks[1] carrying the complete amended task.
- Amendable fields: title, priority, details, steps, depends_on, files,
  blockers, tags, unblock_when. Not amendable: id (must equal target),
  status (must equal live; transitions belong to the engine/cancel),
  created_at (history; engine keeps the original), updated_at (engine-set).
  Control tags (project-done, looper:operator, looper:deferred,
  looper:finding:*) cannot be added or removed: they encode engine-owned
  decisions (completion, ownership, deferral, finding identity); the
  held-import task-file path stays the route for those.
- Validation before commit: Backlog.Validate on the mutated backlog
  (dependency cycles, unknown deps, duplicate ids, task shape) plus
  invalidFiles() on the amended write scope (changed write scopes are
  refused, not quarantined — an amendment never lands half-checked).
- Boundaries: a task holding an attempt outside {done, blocked, cancelled}
  (running, verifying, ready, integrated, resume) is refused with the
  boundary named — those are exactly the attempts the startup contract
  guard compares, so amending under them would strand retained work
  (mirrors retainedContractBreakers in AX-017). Cancelled tasks refuse
  (decided work; add-task serves new work). Done tasks create a follow-up
  task `<id>-amend-<n>` carrying the changed requirements, status todo; the
  accepted task and its attempts stay byte-identical (history).
- Concurrency: revision check (stale/concurrent edits conflict without
  loss), held-edit conflict, session check, idempotency keys, staged
  rollback on failed export, receipt committed in the same save — all the
  shared protocol add-task/cancel use.
- Plan safety: PlanSignature cleared and (in-place path) the target's plan
  scope dropped so Plan.Scope returns the whole-tree default until the next
  planning pass — a files-only amendment does not change Contract(), so the
  signature would otherwise stay and dispatch could run against the stale
  write scope.

### Implementation (2026-11-09)

- `internal/looper/amend.go`: the checked amendment. `runAmend` reads the
  amendment file (one task object, unknown fields rejected, 48 KiB bound),
  computes the expected revision from the caller's task file exactly like
  cancel, and publishes the `amend` envelope (public type `amend-task`)
  carrying TaskID + TaskRevision + Tasks[1]; `--wait` and
  `--idempotency-key` follow the shared mutation rules. The engine
  (`applyAmendRequest`) re-validates everything a hand-written envelope
  could smuggle: one task, id match, session, held edit, live revision,
  status equality, control-tag stability, then the boundary (an attempt
  outside done/blocked/cancelled refuses naming the phase — exactly the
  set the startup contract guard compares), then the payload (Backlog
  validation for cycles/unknown deps/duplicates; invalidFiles for write
  paths, refused rather than quarantined).
- In-place application (`commitInPlaceAmendment`) copies the task list
  before validating, stages with stagedBacklogRequest, drops the target's
  plan scope and clears PlanSignature (a files-only change does not move
  Contract(), so the explicit clear is what retires the stale scope), and
  commits through export with the shared rollback; the rollback re-appends
  the dropped scope so the retained plan survives a failed export
  byte-identically. Done targets (`applyDoneAmendment`) create
  `<id>-amend-<n>` (first free) as todo work carrying the amended
  requirements; the accepted task, attempts, and results stay untouched.
  Both paths journal one `amend` event with the request identity, the
  affected task, and the changed fields.
- One bug the replay test caught before it shipped: the deferred
  `rememberAck` in applyAmendRequest captures the local ack by reference,
  so the commit paths must assign it (`ack = e.commit...`) the way cancel
  does; returning the value directly left the cache holding the initial
  error ack, and a replayed request answered with an empty error.
- Registration: RequestTypeAmend/PublicRequestAmendTask in
  publicRequestNames, controllerRequestTypes, supportedEnvelopeTypes, and
  clientCommands; the parser takes `amend <task-id> <task.json>` and the
  shared --wait/--idempotency-key validation accepts it; processAmendRequests
  runs at every controller boundary after cancel; help text updated. The
  receipt/record/capabilities schemas already enumerated amend-task; the
  receipt schema description and commands.json gained the command, two
  fixtures landed (submitted-amend receipt, applied-amend record), and
  AGENT-CONTRACTS.md gained a Task amendment section with the migration
  row in AGENT-CONTRACT-MIGRATION.md.

### Live exercise (2026-11-09)

Two throwaway projects under the resource prefix, stub agent with a hold
gate, cleanup registered before the resources existed and executed twice
(idempotent, ownership-marked, kills only processes naming the exercise
directory). Every assertion passed:
- Active boundary: amending a task whose worker ran was rejected naming
  the phase ("holds running work that owns its contract; it cannot change
  under a worker"), durable rejected receipt queryable.
- Pending edit applies once: an in-place amendment applied while an
  unrelated worker ran; the amended task then dispatched against the
  rebuilt plan (its start event carries the amended title).
- Concurrent edits: two envelopes against the same read — one applied,
  the other rejected "The task changed", the survivor intact, both
  receipts queryable. A sequential second amendment whose caller re-read
  the exported file correctly applied (not stale).
- Done work: amending the done task created T9-amend-1 carrying the
  changed requirements; the accepted task stayed byte-identical.
- Validation: dependency cycle and `../escape` write path rejected with
  reasons in their durable receipts; a status change was a usage error
  (exit 2, status_not_amendable) and a control-tag change an operation
  refusal (exit 1, control_tags_not_amendable) — both structured v2
  documents. A keyed retry after the amendment applied reported
  idempotency_key_conflict (the revision the caller re-read moved, so the
  payload genuinely differs — the duplicate arm needs the original
  revision, covered by the unit tests).
- Restart: receipts answered after the controller exited and after a
  restart into the same run; the retained result of the held task
  replayed and completed; the done record stayed; five amend events sit
  in the journal.
- One operator mistake with useful evidence: reverting the task file
  through git while work was retained (against the controller's exit
  instruction) imported through the T058 held path on restart — the
  replay-safe retained result replayed, the operator's file became the
  baseline, and the applied amendment receipts stayed queryable beside
  it. That is the designed interaction between an external task-file edit
  and durable receipts, not a defect.

## T118: legacy status hid the AX-009 receipts and AX-019 cancellations, 2026-11-09

Diagnosis. The legacy `status --json` document embeds the saved state
inline. `statusReport` (internal/looper/observe.go) copied the state and
cleared only `ExportSemantics` (the T100 repair), so the AX-009
`State.Requests` receipts and the AX-019 `State.Cancellations` list
serialized straight into the document: `requests` on any run holding
receipts — the normal saved state after any mutation, since terminal
receipts prune to the newest 200 — and `cancellations` on a run with a
decided cancellation waiting on active work. The frozen schema
(docs/contracts/schemas/legacy/status.schema.json, additionalProperties
false, 28 properties) admits neither key, so the live document failed its
own recorded schema and the byte-compatible `--json` promise. Reproduced
live at HEAD 103041d with a crafted run: nine receipts emitted a top-level
`requests` array and a decided cancellation emitted `cancellations`
`[{request_id, task_ids, decided_at}]`. The suite could not catch either
leak: contractScenario and byteFixtureScenario saved states with neither
field, so `omitempty` hid both — the same guard gap T100 recorded for the
fingerprint.

Decision. Extend the T100 projection, not the schema. The receipts and the
pending cancellations are saved-state machinery; `looper requests` (v2)
serves the receipts and the engine drives the cancellations from the saved
state. statusReport now clears `Requests` and `Cancellations` beside the
fingerprint in the same shallow copy; omitempty leaves each key out and
every other key keeps its bytes and order.

Guard. Both fixture scenarios now carry one terminal receipt (the applied
add-plan whose ImportRecord was already there), one waiting cancel-task
receipt, and the matching decided cancellation on T2 (the task holding the
running attempt), so the shape schema check, the recorded shape, and the
byte fixture all fail if the projection stops hiding the machinery. The T100
omission test became TestLegacyStatusOmitsSavedStateMachinery and pins all
three hidden keys by name (it was TestLegacyStatusOmitsExportSemantics).
Verified the guards have teeth: with the two clearing lines removed, the
shape guard fails with `$.requests`/`$.cancellations: is not an allowed
property` on both status documents, the omission test names both keys, and
the byte guard fails at offset 2638 where `requests` begins.

Change log. The AX-009 row's claim "every CLI document keeps its bytes" was
false for the legacy status document as shipped; it now says so and points
at the new `status` (legacy complete document) row, which records the
breach, the repair, and the caller impact — the same treatment T100 gave
the AX-018 row. The AX-019 row's "no legacy document changed shape" claim
was equally false for the `cancellations` list; it is corrected the same
way.

Live verification, 2026-11-09. The crafted run (nine receipts, one decided
cancellation) emitted both keys before the fix and neither after; the fixed
document validates against the frozen schema (no key outside the 28
allowed), and `looper requests --contract v2 --json` on the same run still
returns all nine receipts, so the projection changed the document only,
never the saved state.

## T116: startup plans submitted from the owned non-interactive tui fallback, 2026-11-09

Diagnosis. `runTUI`'s owned non-interactive branch (internal/looper/dashboard.go,
reached by `looper tui --plan p.md --json` or any piped stream while a
controller owns the repository) printed its fallback notice and called
`followEvents` without inspecting `c.Plans`, so the startup plans were dropped
silently — the exact gap T022's "Known limits" paragraph recorded as
`tui-owned-fallback-plan-submission`. The interactive branch submits through
`submitPlansToActive`, but reusing it unchanged would print the receipt on
stdout, and stdout is the followed event stream: a `--json` caller reads
newline-delimited event documents, so one receipt document in the stream
breaks every line-by-line consumer (the invariant T022 pinned with
`assertJSONEventLines`).

Decision. One submission path, two receipt targets. `submitPlansToActive`
keeps the whole AX-011 flow — `submitPlanImportRequest` publication, the
immediate `looper.request.receipt` via `emitMutationReceipt`, and
`drainingImportNote` — and now takes the receipt writer as its first writer
argument: the interactive tui passes `out` (unchanged behavior), and the
non-interactive fallback passes `stderr`, so the receipt reaches the caller
immediately and parseably (one JSON document under `--json`, text under
`--plain`) while stdout stays one event document per line. The fallback
submits before it prints the follow notice, and a refused submission
(unreadable controller metadata, invalid plan file, a controller that does
not accept add-plan) returns its exit code without following, so the plans
are never dropped silently again; waiting stays the controller's outcome —
`tui` refuses `--wait` at parse time, and the receipt names
`looper requests <id> --contract v2` for the query.

Coverage in internal/looper/tui_fallback_test.go, each verified to fail on a
mutated source:

- `TestTUIOwnedFallbackSubmitsStartupPlans`: `runTUI --plan --json` on a
  locked repository with verifiable metadata returns one parseable
  `looper.request.receipt` on stderr (kind, add-plan type, submitted state,
  owning session, query command), the durable envelope in `runtime/requests`
  matches the receipt's identifier and the plan paths, and every stdout line
  still decodes as a stored event with no receipt document among them.
- `TestTUIOwnedFallbackSubmitsStartupPlansPlain`: the same submission with
  `--plain` renders the receipt as text on stderr ("Queued <path>",
  "Request import-… [add-plan] submitted to controller session …", the query
  line), and the plain stdout event lines carry none of it.
- `TestTUIOwnedFallbackRefusesInsteadOfDroppingPlans`: a held lock without
  controller metadata fails with the "metadata cannot be verified" message,
  exit 1, no followed events, and no published envelope.
- Mutations: dropping the submission step fails all three (the refusal test
  fails because the old fallback follows events instead of answering);
  retargeting the receipt at stdout fails both receipt tests, because stderr
  never carries it.

The tui row in docs/contracts/commands.json now records the behavior: startup
`--plan` files submit through the add-plan receipt while a controller owns
the repository, with the non-interactive fallback's receipt on stderr.

Live verification, 2026-11-09. A scratch controller (built binary, stub
claude agent holding one worker asleep) owned a scratch repository with T001
in flight. `looper tui --plan plan.md --json` returned the receipt on stderr
at once (`import-941624b02d07b2dd`, submitted, session
`run-3e9534df90dd77ce`) and 10/10 stdout lines parsed as event documents;
`looper requests import-941624b02d07b2dd --contract v2 --json` answered from
the durable evidence with state `waiting`, `waiting_on: active_work` — the
wait outcome, never a rejection. The plain variant printed its text receipt
on stderr while the followed stream carried the controller's own
"Queued plan import …" journal events. The controller was stopped, the stubs
killed, and the scratch tree removed; the registered idempotent cleanup
stays a no-op.

## T119: engine held and startup imports refused on a retained-contract edit, 2026-11-09

Diagnosis. The engine's two import paths imported any valid external edit
once the replay gate passed, including an edit that changed a retained task's
contract: refreshHeld at a drained live boundary (internal/looper/run.go, the
backlogHold branch) and the T058 startup import (importRetainedEdit in
internal/looper/engine.go). The imported backlog then failed the next
task-contract check and the run ended with the work retained — observed live
2026-11-09 during the AX-017 exercise ("task T002 changed while its work was
retained"). AX-017's application and preview already refused such edits
(retainedContractBreakers), so callers could not reach the hazard through the
checked application; an edit landing mid-flight still could.

Decision. One gate, every path. The breaker predicate moved to
contractBreakers(s, imported *Backlog) in internal/looper/recovery_apply.go;
retainedContractBreakers(s, data) wraps it for byte input, so the checked
application, the preview, the startup import, and the held boundary all ask
the same list and none can drift.

- internal/looper/run.go: refresh refuses the import with a typed
  retainedContractRefusal naming the retained tasks before any commit moves
  the baseline. idleInputWait treats the refusal like invalid input, so a
  continuous run keeps the hold open for a corrected edit (a stop still
  outranks the wait and drains with the work retained), and a finite run ends
  with the refusal instead of waiting.
- internal/looper/engine.go: the startup import keeps the restore demand for
  a breaker edit — a backlog_contract_changed retention error that names the
  retained tasks and carries the restore action — instead of importing and
  stranding the work at the contract guard below.
- internal/looper/recovery_preview.go: the mirror reports the refused import
  at the task-file guard (fail, naming the tasks and both digests), the
  task-contract guard compares the saved contracts because the refused
  import never reaches that comparison, and the import-backlog choice keeps
  its blocked reason. resume stays blocked; restore-task-file stays
  available.

Coverage, each verified against the unfixed source where the behavior
changed:

- TestRefreshHeldRefusesRetainedContractChange (backlog_hold_test.go): the
  held refresh returns the refusal before moving the baseline, the refusal is
  waitable input, the idle refresh keeps its own refusal, and the corrected
  edit imports.
- TestBacklogEditChangingRetainedContractHoldsForCorrection
  (backlog_hold_test.go): the live incident shape — an edit landing while a
  check runs holds, the drained boundary refuses with one diagnostic naming
  the retained task, no import event fires, the work stays retained with its
  commit, and the corrected edit imports at the same boundary and drains
  cleanly.
- TestBacklogEditChangingRetainedContractEndsFiniteRun
  (backlog_hold_test.go, through the new holdRunEngineConfig hook): a --once
  run ends with the refusal, the work retained, and the edit untouched.
- TestStartupHeldEditStillRefusesChangedContract (startup_hold_test.go):
  repinned from the old stranding (import, then task_contract_changed at the
  guard) to the refusal: backlog_contract_changed naming T1, the restore
  demand, the edit untouched, the baseline unmoved, the retained result
  queued, and no import event journaled.
- TestRecoveryPreviewMirrorsHeldEditImport, subtest "changed contract in the
  imported file" (recovery_preview_test.go): repinned to the refused import —
  the task-file guard fails naming T001, the contract guard passes, resume
  stays blocked, and the import choice names the retained task.

Live exercise (2026-11-09), two throwaway projects under the resource prefix
with idempotent, ownership-guarded cleanup registered (executed by looper
after this task; both controllers stopped first):

- Live boundary (proj1): an edit changing T001's details landed while its
  check ran. Events: hold ("Dispatch is paused"), then the refusal ("the
  task-file edit changes the contract of retained task(s) T001 while its work
  is retained, so the edit cannot import…"), zero refresh events, the
  controller alive, T001 retained. The corrected edit (T001's contract
  restored, T002 edited outside it) imported at the same boundary, the
  retained result re-verified and finished done, the review passed, and the
  stop drained exit 0.
- Startup (proj2): the same edit landed mid-check, then `looper stop` drained
  without importing ("The task-file edit still needs correction; 1 result(s)
  are retained…"), leaving the T058 state. The restart refused at startup:
  session ended error exit 1 with "the edited task file changes the contract
  of retained task(s) T001 … restore its saved contract before resuming", the
  edit untouched. `looper recovery --preview --contract v2` reported
  backlog_contract_changed failing, task_contract_changed passing, resume
  blocked, import-backlog blocked naming T001, restore-task-file available;
  `looper recovery --apply restore-task-file` restored the saved bytes, and
  the next controller resumed the retained work — one worker run across all
  three sessions.

The behavior change is recorded in docs/AGENT-CONTRACT-MIGRATION.md (one row:
the refusal moves from the task-contract guard to the task-file guard for the
breaker scenario; choice statuses are unchanged).

Verification. go vet clean, gofmt clean on every changed file
(internal/looper/compatibility_test.go and legacy_bytes_test.go carry a
pre-existing gofmt alignment drift at HEAD under the newer local toolchain;
untouched here). The full `make test` battery (unit with the 30 m timeout,
vet, installers, runtime suite, package smoke, skill regression) exits 0;
internal/looper passes (506 s first run, 458 s after the finite-run test landed). Every repinned test was mutation-verified:
disabling contractBreakers (returning an empty list) fails all five.

## AX-013 working notes, 2026-11-09

Task: finite waits for changes and outcomes. Implemented in this worktree on
top of the 8234ebe baseline; everything below was verified locally and live.

### Decisions

- One command, four predicates, one document. `looper wait (--cursor <event-id>
  | --task <task-id> [--status <status>] | --request <request-id> | --run)
  --timeout <seconds>` returns one `looper.wait` document whose `outcome` is
  `satisfied`, `timeout`, or `cancelled`, with the latest committed cursor
  always present so observation continues without a gap. The predicate names
  are the ones AX-001's capabilities schema already described
  (`cursor_change`, `task_state`, `request_outcome`, `run_outcome`), and
  `looper version --contract v2 --json` now publishes them under
  `client.waits` beside `wait` in the command list.
- `--timeout` is required. The bound is what makes the wait finite, so it
  never defaults; a bare number counts seconds and a duration string names
  its unit (minimum one second). Exit codes follow the transport registry:
  0 satisfied, 5 timeout, 6 cancelled. The timeout and cancellation outcomes
  carry the wait document rather than an error document — the outcome is the
  result the caller asked for — and `docs/contracts/exit-codes.json` note 2
  now states that one exception with a migration row.
- Waits observe only. No path writes the run's records; the journal count is
  pinned unchanged by a timeout test. The attach discipline took the most
  care: a wait starts from the same decision every one-shot read makes
  (T105 — immutable against a cleanly stopped run, so it creates nothing
  beside the database), but an immutable attach cannot survive a checkpoint,
  so each observation re-attaches through the WAL read when a controller
  appears: live metadata, a waiting write-ahead log, or a database a
  short-lived writer already checkpointed (size or mtime moved). That last
  trigger exists because a controller can start and stop inside one 250 ms
  poll interval; the test pins exactly that case. A through-WAL attach is
  kept once taken. A writer that appeared mid-wait leaves its own sidecars —
  a wait never removes a run's files.
- No missed transitions at the edges. The first observation precedes any
  sleep (a condition that already holds returns at once), and one more
  observation follows an expired bound or an interruption before the outcome
  is reported, so a transition committing during the last sleep is never
  missed. The poll cadence is 250 ms and a probe-counted test pins the loop
  at a handful of observations per bound, not one per scheduler tick.
- Task waits sample the saved status: absent counts as a status, so a task an
  import adds satisfies a change wait by appearing, and `--status done` is
  terminal so it cannot be missed. A status that changes twice between two
  observations can pass unseen for non-terminal targets; the schema
  description and the contract doc state this rather than inventing journal
  inference. Run waits bind to one controller session — the live owner when
  the wait began, else the newest recorded session — so a replacement
  controller never answers for the bound one: a restart marks the bound
  session `interrupted` and satisfies the wait, a crash ends it `unclean`
  with the stale ownership named, and a clean drain reports the recorded
  reason and exit code.
- The AX-011 receipt wait object landed: every mutation receipt now carries
  the `wait` object the schema has defined since AX-001 — `looper wait
  --contract v2 --request <id> --timeout 30s` (add-plan suggests its own 60),
  the bound the command's own `--wait` would use, and the note that a timeout
  never cancels the request. The plain receipt prints the same route. This
  closes the `looper:finding:ax011-receipt-wait-object` tag the task carried.
- The compact status document gained `detail.wait` naming the same wait from
  its own cursor (additive schema key), and the piped plain status prints it,
  so the repeated-observation pattern the audit recorded has a named exit.
- Contract artifacts: `docs/contracts/schemas/v2/wait.schema.json` with four
  valid fixtures (cursor satisfied, task timeout, request satisfied with the
  full record, run outcome unclean) and three invalid ones (unknown condition
  kind, missing outcome, wait without a bound); the request definition is
  duplicated from `request-record.schema.json` because the in-repo validator
  resolves local `$defs` only — the duplication is noted in both
  descriptions. `commands.json` gained the `wait` row; the migration guide
  gained the served-document entry and one dated change-log row.

### Coverage

internal/looper/wait_test.go drives the public command path and validates
every JSON document against the published schema: cursor (satisfied before
invocation, during the wait, timeout with the journal unchanged, across a
controller that starts and stops inside one poll), task (status held, change,
any-change, a task that appears, timeout naming the status and the absence),
request (decided, decided during the wait, rejected-as-satisfied, timeout
naming the state and wait reason, unknown id), run (already ended with the
drain evidence, drain during the wait, restart as interrupted, crash as
unclean with stale ownership, live session holding past the bound),
cancellation (exit 6, the document, the store released), the poll count, the
parse refusals (predicate required, one only, status needs its task, bound
required and at least one second, option scope on every other command,
`--follow` refused with the stream named, positional refused), the legacy
JSON refusal, plain rendering under both contracts, no saved run, the receipt
wait object (with the add-plan bound and the plain route), the capabilities
waits list, and the status `detail.wait` route. The observation-command
sidecar test gained a satisfied wait, pinning that it leaves a stopped run
untouched.

### Live exercise (2026-11-09)

One throwaway project under the resource prefix with a stub claude agent
(idempotent, ownership-guarded cleanup registered; executed by looper after
this task):

- `looper wait --run --timeout 50s` bound to the live session; the controller
  ended through its error path and the wait returned satisfied with
  `failed / error / exit 1` and the session identity. A second run wait
  returned satisfied by a real drain: `stopped (drained), exit 0`.
- `looper wait --cursor 67 --timeout 25s` under the owning controller
  returned satisfied in two seconds when an add-task journaled events
  (67 -> 69), exit 0; the same wait on an idle controller timed out at
  exactly its bound with exit 5 and the note naming the owning controller.
- `looper add-task` returned the receipt with the wait object
  (`looper wait --contract v2 --request settings-… --timeout 30s`), and that
  exact command returned satisfied at once with the full applied record
  (affected task T050, decided by the live session).
- A task wait against blocked work timed out with exit 5 naming the blocked
  status and the stopped controller; SIGINT mid-wait exited 6 with the
  cancelled document carrying the cursor reached.
- `looper events --contract v2 --follow --json` still streamed beside all of
  it, and the wait document names that route.

### Verification

gofmt and go vet clean on every changed file (compatibility_test.go and
legacy_bytes_test.go keep their pre-existing toolchain alignment drift,
untouched). The first `make race` run surfaced one real defect: a transient
re-attach failure (a writer mid-checkpoint holds the database) aborted the
wait with an error exit instead of observing through it, and the test helper
masked the diagnosis by panicking on the nil document while formatting its
failure line. Two repairs followed. Production: a failed re-attach now keeps
the current attach and retries at the next observation — one busy poll is not
an answer. Tests: `runWaitCLI` fails with the raw output when a wait exits
outside 0/5/6, and every timer goroutine now reports through a channel the
test goroutine drains (a scheduled mutation, drain, or replacement controller
can outlive the subtest it answers, and `t.Fatal` off the test goroutine — or
after its subtest completed — crashes the binary; `waitMutateState` and
`waitSeededController` gained error-returning cores for that). The corrected
tree passes the full wait family under `-race` six times over, the `make
test` Go suite (`go test -timeout 30m ./...`, 626 s — the bare command's
ten-minute default still times out on this machine, the recorded T099
harness limit), the runtime script battery standalone 64/64 twice after one
transient `disk I/O error` under combined load, and `make race` end to end
(Go race suite 1504 s, race-built runtime battery 64/64). The disk error
was environment: concurrent agent workloads filled the shared disk
mid-battery; clearing 4.9 GB of stale `/tmp/looper-*` test trees from
finished runs (session-data paths untouched) and re-running gave the clean
result above.

## AX-022 working notes, 2026-11-09

Startup readiness is now queryable and drains are waitable.

### What shipped

- `seedStartupState` (daemon.go, engine.go): the detached child saves a
  baseline-marked `startup_seed` state before the readiness pipe reports
  success, so `looper status` immediately after a successful start finds the
  saved run — including the bootstrap window and immediately completed once
  runs. A seed failure is a startup failure through the pipe (structured
  `startup_failed` evidence, no surviving controller metadata). The seed is
  not a baseline to resume: `initializeState` treats it as absent, adopts its
  snapshot when nothing moved (one run ref), and advances the seed's ref when
  bootstrap rewrote the tree, so a bootstrapped project still keeps one run
  ref. A controller killed during bootstrap leaves the seed; the next start
  re-bootstraps.
- `stop --wait` (cli.go, config.go): the durable, session-bound drain wait
  AX-022 owns per `looper:finding:ax011-stop-wait-owned-by-ax022`. The wait
  polls the run's request evidence for the stop request's terminal receipt —
  applied by the honored drain, rejected by the controller's own shutdown
  release, or rejected by a replacement controller's startup sweep — bound to
  the request id `stop-<session>`, so a new run's state can never substitute
  an answer and the wait never stops it. Finite bound via the family
  `--wait-timeout` (default 30 s); a timeout is a `request_pending` outcome
  (exit 5) and the request stays durable. Legacy rendering keeps the frozen
  submission line, then reports the drain summary.
- Observer reads wait like the writer (view.go): read-only store attaches set
  `busy_timeout=5000`, so a status query racing a controller's shutdown
  checkpoint waits instead of failing `SQLITE_BUSY`. This was the flake the
  interrupted first attempt died investigating.
- Startup guard failures stream no journal line (run.go):
  `looper:finding:ax022-run-stream-error-document-position`. The unclean
  previous session's recovery note now journals only after initialization
  succeeds; a run a guard refuses emits exactly the launch event and the
  error document (the note still records store-side for `looper events`).
  `scripts/runtime-test.py` `guard_document` now asserts the exact
  `[launch, looper.error]` kinds, and docs/AGENT-CONTRACTS.md states the
  stream lifecycle contract.

### Races repaired in the fixtures

- The bootstrap test interrupted the controller before initialization replaced
  the seed; it now waits for the bootstrapped baseline first.
- The replacement-controller test raced the first boundary: a stop request
  that beats the controller into its loop is honored at once (the
  startup-drain case) and never strands for a sweep. The test now waits for
  the planning hold to engage (the stub's once marker) before submitting, and
  a `stop --wait` that returns without a request fails fast with its output
  instead of timing out silently.

## AX-026 working notes, 2026-11-09

Task: document command contracts and agent workflows. All dependencies
(AX-002 through AX-025) were done; the audit was the remaining work.

### The recorded defect, reproduced and closed

Five evidence rounds (d929777, 0c824e5, 0c642f2, 161e1f3, f9b2e6a,
1da356f, 3134491) recorded that a bare word the parser did not know —
`looper help`, `looper bogus-command` — fell through to the task-file
positional, printed the launch line, recorded a controller session, and
failed only on the saved-state guard.

Fix, in `internal/looper/config.go`:

- `help` joined the recognized command words, so `looper help` prints the
  overview and exits 0 instead of starting a run named "help".
- A bare positional is a task file only when it carries a path separator, a
  `.json` suffix, or names a file that exists (`taskFileArgument`).
  Anything else is the `unknown_command` usage error (exit 2) with
  `looper help` as its action. No runtime directory, session row, or base
  directory is created (pinned by `TestUnknownCommandFailsBeforeStarting`).
- `looper run path/to/tasks.json`, `looper tasks.json`, and a bare
  existing file keep their meaning (pinned by
  `TestTaskFilePositionalSelection`). One in-tree test fed `config` the
  bare word "input" as its positional; it now uses each command's real
  argument shape, because `config` takes no positional.

This is a legacy behavior change and is recorded in the migration change
log with the caller impact.

### Contextual help

`internal/looper/help.go` carries one block per command: usage line,
summary, runnable examples, the input and output documents (repository
paths), and semantics notes (pagination, waits, exits). Three spellings
serve the same block: `looper help <command>`, `<command> --help`,
`<command> help`. A topic that names no command exits 2. `--json` on
`help` exits 2 and routes to `looper version --contract v2 --json`, which
keeps the published rule true that a `--json` stream carries no human
text; no new machine document was invented for this.

### Cross-command consistency, executable

- `TestCommandHelpCoversTheSurface`: every client command has a block,
  every referenced document exists in the repository, and every example
  parses through the real parser.
- `TestCommandHelpMatchesContractRegistry`: each block's documents match
  its `docs/contracts/commands.json` row (both directions; multi-row
  commands such as recovery match any of their rows).
- `TestCommandHelpRenders` / `TestHelpWrapKeepsCodeSpansWhole`: the
  renderer never panics and never splits a `code` span.
- `TestSkillCommandsParse`: every `looper ...` line inside a skill code
  block parses, and every command name a skill mentions is one the client
  serves. `TestDiagnoseSkillTeachesTheContractWorkflows` reads the taught
  invocations (compact status, `--after`, `wait`, `requests`, focused
  `inspect`, recovery preview, `--kind failure`) — not prose.

### Documents and skills

- `docs/AGENT-CONTRACTS.md`: new "Contextual help" section; command map
  gained `cancel`, `amend`, and `help` rows; consumers section now
  describes what the skills teach; the fixture list names the new guards.
- `docs/AGENT-CONTRACT-MIGRATION.md`: new "Legacy invocations" table
  (flag spellings, blocking acknowledgements, polling, ack-file reads,
  mid-run file edits, and the unknown-command change) plus a change-log
  row.
- `README.md`: the stale "checked recovery application (not implemented
  yet)" sentence is fixed (AX-017 shipped it), the observer block now
  leads with the version 2 documents, `looper wait` is documented, an
  "Amend tasks during a run" section covers AX-020, and `looper help
  <command>` plus the unknown-command rule are in the quickstart.
- `skills/looper-diagnose/SKILL.md` rewritten around the version 2
  workflows, including the AX-013 follow-up: the skill now teaches
  `looper wait` instead of polling, and the recovery preview as the
  supported path for a guard refusal.
- `skills/looper-backlog/SKILL.md` now teaches the request commands for
  live changes (add-task, add-plan, cancel, amend) with receipts, bounded
  waits, and caller keys, and keeps file edits for requested maintenance.

### Decisions

- No machine-readable help document was added. The capabilities document
  already publishes the command list, so `help --json` is refused with
  that route rather than a second surface to keep honest.
- The task-file heuristic is existence- and shape-based, not a whitelist
  of filenames, so an operator's `looper my-backup` (a file without an
  extension) keeps working.

### Test-fixture adjustments during AX-026

- `identity_test.go` created its saved run with a task file named `init` —
  a bare word no file carried at parse time, so it became the new
  `unknown_command` refusal. The fixture name is now `init.json`; the
  identity-mismatch assertion names the same file. Intent unchanged.
- `idempotency_test.go` fed `config` the bare word `input` as a positional;
  it now uses each command's real argument shape (`config` takes none).
- First version of the new help test restored its working directory with a
  relative `Chdir("../..")`, which left later tests resolving repository
  paths from /tmp and failed `TestRequestStateRegistryMatchesContract`.
  `chdirTemp` now restores the absolute saved directory, the pattern
  `repoConfig` already used.

## AX-027 working notes, 2026-11-09

Benchmark of the public workflows against deterministic audit fixtures.

### Fixtures

`scripts/runtime-test.py` gained `BenchmarkTests` (eight tests, ~53 s on this
host at load below 1). The shared project setup moved to `project_fixture`,
so `ParallelTests` and the benchmark suite drive the same binary and stub.
The stub gained three fixture modes: a bootstrap branch gated on a file, an
import-analysis branch gated on a file, and a `worker_gate` mode whose gate
file names the tasks that hold their workers open. Task loading became lazy
because a bootstrap worktree carries no task file.

Fixtures and their audit patterns: `large-history` (patterns 1 and 3: the
79k-500KB status lines and whole-journal renders), `submission-restart`
(patterns 6 and 12: silent waits, queued work dying with the controller,
success events without durable state), `bootstrap-foreground` and
`bootstrap-detached` (the AX-004 live-bootstrap gap), `idle-held-input`
(pattern 2 plus the input holds: idle and correction waits observed through
one bounded `wait --cursor` per transition), `old-capabilities`
(pattern 6: the confirmed dead-letter pair), `import-pause` (T044 through
the public CLI), `stop-start-overlap` (pattern 11: hand-rolled drain polling
and the stale stop file).

`LOOPER_BENCHMARK_RECORD=<path>` appends one JSON line per public command.
Measured numbers are recorded in
`docs/research/AGENT-EXPERIENCE-RESULTS.md`; headline: compact status max
2,085 of 8,192 bytes, mutation receipts 5-16 ms behind a 6-second
verification hold, satisfied waits returned in 0.26-1.01 s, cursor wait
timed out at 3.01 s with exit 5, zero private-state reads in every
procedure.

### Defect found and repaired

The detached bootstrap fixture exposed the live AX-004 gap: the startup seed
`looper start` saves before readiness (AX-022) made compact status read the
bootstrap window as an empty backlog — `waiting: no_ready_task`, no
bootstrap phase, and a spurious `view_unavailable` finding. The synthetic
Go test covers only the no-state case. Fix in
`internal/looper/status_compact.go`: `preBacklog()` treats a `StartupSeed`
state like no state for evidence collection (bootstrap stream, task-file
digest check), the phase list, and the waiting summary; the
`view_unavailable` filter keys on the same condition. Pinned by a new
"bootstrapping on a detached startup seed" subtest in
`TestStatusCompactDistinguishesControllerCases` and verified live on both
start paths.

### Fixture semantics learned

- A bounded `wait --cursor` watching a malformed task file can wake on the
  digest-hold transition (`backlog_hold`) one poll cycle before the parse
  records `input_correction`. The fixture accepts either reason at wake and
  requires the correction reason to settle before asserting it.
- An envelope caught before acceptance is swept at restart with an explicit
  `rejected` receipt ("the submitting process ended before a controller
  accepted this request; it was never applied"). The documented recovery is
  a resubmission under a new key against a live controller; the same key
  returns the rejected original. The fixture asserts that whole procedure.
- The import dispatch pause is observable only when the boundary order is
  controlled: gate both workers, submit the import, release the workers, and
  hold the analysis gate with every slot free. The journal carries the proof
  — T3's first `start` event id is greater than the import's `applied` event
  id — so the assertion does not depend on a timing window alone.
- Imported additions receive engine-assigned ids (T004 in the fixture), not
  the analysis proposal's temporary P1; the request record names the real
  ids in `affected_tasks` and `plan_coverage.added_tasks`.
- Fixture input files must live outside the project tree: an `added.json`
  inside the project trips the retained-work guard's changed-files check on
  restart.

### Results recorded

`docs/research/AGENT-EXPERIENCE-RESULTS.md` (new) holds the fixture table,
the measured run, the defect note, and the explicit non-claims: fixture
success does not measure agent quality (AX-028 owns the fresh-agent
evaluation), and latency numbers describe this host. `docs/VALIDATION.md`
gained the AX-027 section.

## AX-028 working notes, 2026-11-09

Fresh-agent evaluation and release checklist, prepared without any real
agent session, install, publication, or controller restart.

### What was built

`docs/research/AGENT-EXPERIENCE-EVALUATION.md` is the protocol. Two arms
(legacy default contract with the pre-v2 skill text as a cheatsheet;
contract v2 with the shipped skills) run identical briefs against
identical stub-built fixtures: S1 observe a mature run (audit patterns
1-4, 9), S2 submit to a live gated controller (6, 12), S3 explain the
retained-work refusal and its recovery (5, 7), S4 discover runs with
build drift (7, 10). Three repetitions per arm, binary checks only, a
scenario-arm passes at 2 of 3 clean repetitions, and no numeric gate on
command counts or cost — those are reported, not gated.

`docs/research/agent-evaluation/` holds the fixtures: `bin/looper`
(PATH shim that times, measures, and logs every call as JSONL, then
passes through), `prompts/` (two arm preambles, the legacy cheatsheet
copied from the pre-AX-026 skill, four matched briefs),
`fixtures/s2-new-task.json` + `s2-plan.md` (submission inputs, kept
outside any project tree), `results/` templates (per session, per
comparison), and `setup-verification.md` (the deterministic evidence).

`docs/release.md` gained the agent-experience release checks: default
transition steps (gates, notes paragraph, `legacy_default_until` fixture
+ `legacyDefaultUntil` const update in one commit, then the flip),
schema/command documentation checks, platform-gap disclosure (T019
darwin identity, Linux-only PTY tests, compile-only cross-build), the
installed-controllers-keep-their-build rule, and evaluation-status
wording. `docs/VALIDATION.md` records the preparation.

### Deterministic verification performed

Stub-agent runs of all four setup recipes under the session resource
prefix, recorded in setup-verification.md: S1 30 done + 1 blocked with
three `verify`/`exit_failure` failure summaries (exit 4, marker
present); S2 both submissions receipted, applied exactly once (S2-ADDED
done, import landed as engine-assigned T004), bounded waits satisfied,
clean `stop --wait`; S3 refusal with both digests, guards, and all four
choices; S4 two runs, `0.9.0-eval-drift` vs current build, retained work
with stale ownership. Focused `BenchmarkTests` run: 8/8 in 85 s. Shim
smoke test logged a 719-byte call. Measured once on S1: legacy status
66,723 bytes vs compact 1,690.

### Recipe lessons (fixture-side, recorded for the live run)

- Kill a controller by the `looper` PID itself. Killing the wrapping
  shell leaves the controller alive under init; the first S3/S4 attempt
  silently kept a live controller and the fixture lied.
- The stub gate branches wait for the gate file to exist; a gate named
  but never created blocks 120 s and fails the stub. Release gates.
- Setup writes `to-do.schema.json` and leaves killed-run outputs
  untracked; capture the porcelain baseline after setup so
  setup-created entries never count against a session.
- The legacy arm keeps one documented exception: `looper requests` has
  no default-contract form, so its v2 spelling is allowed where the
  pre-v2 skill already taught it.

### Follow-ups outside this task's scope

- The live test itself (operator authorization; the protocol's
  authorization section names the exact scope and the 27-session bound).
- `docs/research/AGENT-EXPERIENCE-EVALUATION-RESULTS.md` does not exist
  until the live run fills it; nothing may cite results before then.

## T122: legacy status hid the AX-022 startup seed, 2026-11-09

Diagnosis. The same defect class as T100 and T118, third instance. A
detached start seeds a queryable placeholder state before readiness
(AX-022, daemon.go seedStartupState), and that state carries
`StartupSeed: true` (engine.go:562) for the whole bootstrap window — a
window a held or slow bootstrap agent can keep open for minutes. The
legacy `status --json` document embeds the saved state inline, and
`statusReport` (internal/looper/observe.go) cleared only
`ExportSemantics`, `Requests`, and `Cancellations` (the T100 and T118
repairs), so the marker serialized into the document as a top-level
`startup_seed: true`. The frozen schema
(docs/contracts/schemas/legacy/status.schema.json, additionalProperties
false) admits no such key. The recorded reproduction (milestone review at
d527f24, /tmp/mr-d527/proj4) found `startup_seed: true` as the only
schema-rejected key on both `status --json` and
`status --contract v2 --full --json`; the compact v2 document was never
affected (status_compact.go `preBacklog` reports the bootstrap phase for
seed states). The guards could not catch the leak: both fixture scenarios
saved states without the marker, so `omitempty` hid it — the guard gap
T100 and T118 each recorded.

Decision. Extend the same projection, not the schema. The marker is
saved-state machinery: the compact status's bootstrap reporting and the
startup recovery (initializeState treats a seed as absent) read it from
the saved state. statusReport now clears `StartupSeed` beside the other
three in the same shallow copy; `status --contract v2 --full --json`
serves the same document through the same projection, so one line covers
both routes.

Guard. Both fixture scenarios now carry `StartupSeed: true` beside the
fingerprint, receipts, and cancellation, so the schema check, the recorded
shape, and the byte fixture all fail if the projection stops hiding the
marker. TestLegacyStatusOmitsSavedStateMachinery pins all four hidden
keys by name on both routes (legacy default and v2 --full) and validates
each document against the frozen schema. The process-level AX-022 test
asserts the held window itself: `status --json` right after a detached
start emits no `startup_seed`. Verified the guards have teeth: with the
clearing line removed, the shape guard fails with `$.startup_seed: is not
an allowed property`, the omission test names the key on both routes, the
byte guard fails at offset 2738 where `startup_seed` begins, and the
process-level test reproduces the live leak byte for byte.

Change log. A dated `status` (legacy complete document) row in
docs/AGENT-CONTRACT-MIGRATION.md records the breach, the repair, and the
caller impact, matching the T100 and T118 rows.

Live verification, 2026-11-09. Fresh project under the session resource
prefix, stub bootstrap agent held by an absent gate file: `looper start
--yes --once` exited 0 and the window held. During the window the saved
state (state.db copy) still carries `startup_seed: true` and the export
fingerprint; `status --json` and `status --contract v2 --full --json`
emit neither key and no key the frozen schema rejects; the compact v2
document reports `waiting.reason: "bootstrap"`. After the gate opened,
the completed run overwrote the seed (final document clean, T001 done)
and no daemon survived.

## T115: ownership-map status sync check, 2026-11-09

Diagnosis. The map's header rule makes the accepted backlog authoritative
and requires correction on disagreement, but nothing enforced it. The
2026-11-08 refresh (AX-001 review repair) fixed the column for that day;
the drift returned within a day: T011, T022, and T029 completed on
2026-11-08 and AX-013, AX-022, AX-026, AX-027, and AX-028 on 2026-11-09
without a map refresh, and AX-026's completion edited only its own row —
the exact resume condition T115 recorded. At d527f24 the drift was
mechanical, not prose-only: line 39 (T029) led its status cell with
"Blocked" while the backlog held the task done, line 41 (T058) led with
"Implemented" (not a status word at all) and still said the backlog read
todo, and the task map had no status surface to drift in — its rows
carried status only inside free prose, which is why AX-027 and AX-028
rows never recorded their completion at all.

Decision. Assertion, not generation. `to-do.json` is a control file the
assembly seeds per tree and Git ignores (types.go's `backlogSchema`
comment), so a tracked document cannot be generated from it in a fresh
clone; and a generated column would drop the dates and mechanisms the rows
exist to carry. Instead the map declares a projection contract (rule 5):
every status cell starts with the backlog's status word for that task, a
row that names a landed mechanism before integration records the
completion says `pending integration`, and the note must go once the
backlog catches up. `TestOwnershipMapStatusesMatchBacklog` in
`internal/looper/ownership_map_test.go` parses both tables and fails on
disagreement, with the file line and the task identifier in the message.
A dedicated function beside the other document guards, not inside
`TestContractDocumentsStayDeterministic`: that test pins the recorded
fixture shape and always runs, while this one must skip where no accepted
backlog sits beside the map, and a skip inside a shape guard would hide
both.

Scope of the check, and why. It fails a row that trails the backlog (the
recorded drift class: a completion or a recorded block the row still holds
as todo or doing, or a hold the backlog no longer records), a row whose
status cell does not start with one of the five schema status words, a
task-map row naming a task the backlog does not hold, and an AX- task the
backlog holds without a task-map row (rule 1). It tolerates a row that
leads the backlog only when the row carries the `pending integration`
note, and fails a note that outlives its lag: a completion edits the map
in its worktree before the run's integration flips the backlog, so
leading is legitimate,
but an unnamed lead is indistinguishable from a false claim and a
surviving note is the stale prose the 2026-11-09 finding flagged. The
backlog side is read from the tree the tests run in: absent (fresh clone,
CI) the check skips — the same rule the commands.json registry guard uses
— because there is nothing authoritative to sync against; present but
malformed it fails loudly. Task-map rows for other plans' tasks are
untouched: the overlap table skips rows whose first cell names no backlog
task ("Readiness pipe"), so plan labels keep their prose status.

Repair. The rows the check found: T029 Done 2026-11-08 (integrated at
1da356f), T058 Done 2026-11-08 (committed at f913437), the T020 and T044
cells no longer defer to gates that have since cleared, the T042 row and
operator bullet now record the 2026-11-08 unblock instructions for T011,
T022, and T029 as dated history instead of current holds, and the task map
gained a Status column (completion dates from the `Complete <task>`
commits) plus the AX-027 and AX-028 implementation notes the finding
asked for — benchmark fixtures in `scripts/runtime-test.py`, results in
`docs/research/AGENT-EXPERIENCE-RESULTS.md`, evaluation protocol in
`docs/research/AGENT-EXPERIENCE-EVALUATION.md`.

Guard teeth, verified. `TestOwnershipMapSyncCheckHasTeeth` drives the pure
checker with a synthetic map holding one instance of every defect: a
trailing row, a non-status leading word, a lead without the note, a stale
note, and an uncovered plan task, then the same map corrected producing
zero errors. Against the real map: with T029's cell restored to the old
"Blocked. The backlog still holds T029 with the deferred tag." wording,
the check fails with `docs/AGENT-EXPERIENCE-OWNERSHIP.md:59 (T029):
trails the accepted backlog, which holds the task done while the map says
blocked`; with the repaired map it passes. Status-column dates in the
task map are documentation, not checked — the check reads only the
leading status word.

Residual. Rule 5's third sentence (do not restate another task's status
in prose) is not machine-checked; a cell can still misquote a third
task's status in passing. The check also cannot see a map row that is
missing entirely from the overlap table, because there is no authoritative
list of which non-plan tasks the map must cover. Both need review eyes;
the enforced surface is the status word of every row that exists and the
coverage of every AX task.

## T123: start --plan double-start refusal suggests add-plan, 2026-11-10

Diagnosis. docs/UI-PLAN.md requires that `run` and `start` keep their
double-start error and suggest `add-plan` when a controller already exists.
The run path did that (`refusePlansUnderOwner`'s ancestor inline at
internal/looper/cli.go:317-325); the start path could not. `runCLIController`
returned `StartDetached(c, out, stderr)` for the start command at cli.go:311
before that guard, so `looper start --plan <path>` against a live controller
spawned the child, the child failed the repository lock at `NewEngine`, and
the parent surfaced the child's report through `startupFailure`: exit 1 with
`The controller did not start: Looper is already running in this repository`
and the daemon log line. No add-plan hint, and the startup plan input was
dropped — the exact defect the T116 work fixed for the tui fallback's owned
path, which submits through `submitPlansToActive` instead.

Decision. One refusal constructor shared by both launch paths, not a
start-only copy. `refusePlansUnderOwner(c, out, stderr) (int, bool)` holds the
structured error the run path already served — code
`controller_owns_repository`, message `A controller already owns this
repository.`, one action carrying `looper add-plan <path>`, and the frozen
legacy two-line text — and the start branch calls it before `StartDetached`,
the run branch after `emitLaunchDescription`. Sharing is the point: docs/
UI-PLAN.md states one rule for both commands, so the two emissions cannot
drift, and the acceptance names the run path's suggestion (cli.go:316-325) as
the thing to emit. The start path refuses in the parent, so no doomed child
is spawned and no `daemon-config.json` is written; precedence matches the run
path, where the ownership refusal precedes any plan validation.

Scope guard, and why the legacy texts stay frozen. The refusal replaces the
startup-failure report only for `start` with startup plans under a live
owner. `start` without plans against a live owner keeps
`The controller did not start: Looper is already running in this repository`
plus the log line byte for byte (`StartDetached` is untouched), the run path
keeps its launch line then its refusal byte for byte, and every successful
start path is unchanged. Guard tests pin each: the start refusal and its
document, the run refusal with its launch line first, and the no-plan
dispatch that still reaches `StartDetached`. Verified the guards have teeth:
with the start branch's guard removed, `TestStartPlanUnderLiveControllerSuggestsAddPlan`
and `...ServesStructuredRefusal` fail on the missing suggestion while the
run and no-plan pins still pass.

Change log. A dated `error` (`start --plan` double start) row in
docs/AGENT-CONTRACT-MIGRATION.md records the behavior change: the version 2
caller receives `controller_owns_repository` with the add-plan action instead
of `startup_failed` with the doctor action, and the legacy default prints the
run path's two refusal lines instead of the startup failure and log line.
`looper help start` gained the matching note.

Live verification, 2026-11-10. Fresh project under the session resource
prefix with a finished backlog: `looper start --yes` detached a controller
(session run-93994eb02c02c8fd). `looper start --yes --plan plan.md` against it
exited 1 printing `A controller already owns this repository.` and `Submit
the plans with: looper add-plan <path>` on stderr, no session on stdout; the
version 2 call served one error document with code `controller_owns_repository`
and the `looper add-plan <path>` action; `looper add-plan plan.md` then queued
the import to the live session (exit 0), so the suggestion is actionable. The
no-plan double start still printed the startup failure and log line; the run
path still printed its launch line then the same refusal; after the drain,
`looper start --yes --once --plan plan.md` detached a new controller and
reported its session, and `looper stop --wait` drained it. No daemon survived.

## Claude provider selection after subscription migration, 2026-11-13

Local inspection only. No agent adapter or runtime configuration was changed.
The working tree already contains substantial uncommitted work.

- `internal/looper/config.go` accepts `codex`, `claude`, and `zcode` as agent
  kinds. It defaults to `claude` and resolves one `ClaudeBin` from
  `CLAUDE_BIN`, defaulting to `claude`.
- On this host, plain `claude` now authenticates with Claude Pro. The separate
  `claude-alt` wrapper selects alt-provider GLM-5.3, a 1M context limit, 300k compaction,
  and disabled Artifact. Shell aliases are not executable agent kinds.
- alt-provider selection requires `CLAUDE_BIN=claude-alt looper --agent claude`.
  Use an absolute wrapper path for launch environments with a different PATH.
- Worker and review roles share `ClaudeBin` and `ClaudeModel`. They cannot
  select the Anthropic and alt-provider Claude entry points independently in one run.
  Pairing either Claude provider with Codex uses the existing separate agent
  kinds. A distinct provider profile per role would require an implementation
  change.
- `agent.go` explicitly passes `--dangerously-skip-permissions` for Claude,
  including planning. Planning limits tools to Read, Glob, and Grep and disables
  MCP and slash commands. Removing the shared global permission bypass does
  not change Looper's explicit invocation behavior.
- `CLAUDE_MODEL` controls Claude separately. `--model` sets both Claude and
  Codex model values; avoid it when their model IDs differ. With no Claude
  override, the selected entry point supplies the default model.
- `agent.go` sends Claude prompts through stdin and requests stream JSON plus
  an output schema. Wrapper argument forwarding supports that invocation shape.
  No live Looper worker was used to verify the alt-provider structured-output path.
- Invocation records retain agent kind `claude` for either provider and omit
  the selected executable. New failure summaries can include the binary path.
  Provider identity is therefore not uniformly visible across records.
- Installed `looper --version` returns `0.9.1-dev.12 (3e52b5e)`; its executable
  is dated November 4. Do not assume this source checkout matches that binary.
  `looper help preflight` and `looper help settings` unexpectedly entered the
  run path from `/home/user`; both inspection processes were interrupted.
  No home backlog exists. The command mismatch was logged as a papercut.

Follow-up: add explicit provider selection per role if one run needs GLM
workers and Anthropic Claude review. Keep executable and provider identity in
invocation records. Existing controllers require separate inspection before
any provider migration; this audit did not restart them.
