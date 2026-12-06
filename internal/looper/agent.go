package looper

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Agent struct{ Config Config }
type AgentError struct {
	Kind   string
	Detail string
	// Summary is the bounded public evidence this failure carries (AX-021).
	// Error() keeps its historical text; the summary rides beside it.
	Summary *FailureSummary
	// Retry is the provider's own reset time for a timed quota failure,
	// parsed where the provider supplies one. It is zero for every other
	// kind (T125).
	Retry time.Time
}

func (e *AgentError) Error() string { return e.Kind + ": " + e.Detail }

const summarySchema = `{"type":"object","additionalProperties":false,"required":["task_id","status","summary","files","blockers","followups","unblock_when"],"properties":{"task_id":{"type":"string"},"status":{"type":"string","enum":["done","blocked"]},"summary":{"type":"string"},"files":{"type":"array","items":{"type":"string"}},"blockers":{"type":"array","items":{"type":"string"}},"unblock_when":{"type":"string"},"followups":{"type":"array","items":{"type":"object","additionalProperties":false,"required":["title","details","evidence","depends_on","priority","owner","key","existing_task_id","defer_until"],"properties":{"title":{"type":"string"},"details":{"type":"string"},"evidence":{"type":"string"},"depends_on":{"type":"array","items":{"type":"string"}},"priority":{"type":"integer"},"owner":{"type":"string","enum":["agent","operator"]},"key":{"type":"string","minLength":1},"existing_task_id":{"type":"string"},"defer_until":{"type":"string"},"transition":{"type":"string","enum":["resume","complete","reassign"]},"revision":{"type":"string"}}}}}}`

const planSchema = `{
  "type": "object",
  "additionalProperties": false,
  "required": [
    "setup",
    "verify",
    "tasks"
  ],
  "properties": {
    "setup": {
      "type": "string"
    },
    "verify": {
      "type": "string"
    },
    "tasks": {
      "type": "array",
      "items": {
        "type": "object",
        "additionalProperties": false,
        "required": [
          "task_id",
          "write_paths",
          "resources"
        ],
        "properties": {
          "task_id": {
            "type": "string"
          },
          "write_paths": {
            "type": "array",
            "items": {
              "type": "string"
            }
          },
          "resources": {
            "type": "array",
            "items": {
              "type": "string"
            }
          }
        }
      }
    }
  }
}`

func (a Agent) Run(ctx context.Context, kind, cwd, dir, prompt string, summary bool) (json.RawMessage, error) {
	return a.run(ctx, kind, cwd, dir, prompt, summary, nil)
}

// run reports process starts and retry delays on the caller's goroutine.
func (a Agent) run(ctx context.Context, kind, cwd, dir, prompt string, summary bool, progress func(string, string)) (json.RawMessage, error) {
	ctx, finish, err := beginResourceOperation(ctx, dir)
	if err != nil {
		return nil, err
	}
	defer finish()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	if err := atomicWrite(filepath.Join(dir, "prompt.txt"), []byte(prompt), 0600); err != nil {
		return nil, err
	}
	resultPath := filepath.Join(dir, "result.json")
	schema := filepath.Join(dir, "schema.json")
	outputSchema := ""
	if summary {
		outputSchema = summarySchema
	} else if progress != nil {
		outputSchema = planSchema
	}
	if outputSchema != "" {
		if err := atomicWrite(schema, []byte(outputSchema), 0600); err != nil {
			return nil, err
		}
	}
	profileName := kind
	toolName := agentToolOf(a.Config, profileName)
	profile, err := a.Config.effectiveAgent(profileName)
	if err != nil {
		evidence := filepath.Join(dir, "invocation.json")
		if saveErr := writeJSON(evidence, map[string]any{"agent_profile": profileName, "configuration_error": err.Error()}); saveErr != nil {
			return nil, saveErr
		}
		return nil, &AgentError{Kind: "configuration", Detail: err.Error(), Summary: (&FailureSummary{Operation: opLaunch, Tool: profileName, Outcome: outcomeLaunch, Cause: err.Error(), Evidence: []FailureEvidence{{Kind: "file", Reference: evidence}}}).bound()}
	}
	resolved, resolveErr := resolvedAgentCommand(profile)
	if resolveErr != nil {
		resolved = profile.Command
	} // launch errors retain invocation evidence
	kind = profile.Adapter
	adapter := agentAdapters[kind]
	invocation := agentInvocation{profile: profile, executable: resolved, cwd: cwd, resultPath: resultPath, schemaPath: schema, schema: outputSchema, prompt: prompt, planning: progress != nil}
	args := adapter.protocol.arguments(invocation)
	transport := adapter.protocol.transport()
	role, target := promptBudget(prompt, summary, progress != nil)
	var files []contextFile
	_ = readJSON(filepath.Join(dir, "context.json"), &files)
	contextBytes := 0
	for _, file := range files {
		contextBytes += file.Bytes
	}
	if err := writeJSON(filepath.Join(dir, "invocation.json"), map[string]any{"agent": kind, "agent_profile": profileName, "adapter": kind, "adapter_version": agentAdapters[kind].Version, "executable": resolved, "model": profile.Model, "effort": profile.Effort, "cwd": cwd, "prompt_bytes": len(prompt), "prompt_transport": transport, "context_role": role, "context_bytes": contextBytes, "prompt_target_bytes": target, "prompt_target_exceeded": len(prompt) > target}); err != nil {
		return nil, err
	}
	for retry := 0; retry < a.Config.RetryLimit; retry++ {
		os.Remove(resultPath)
		log := filepath.Join(dir, fmt.Sprintf("events-%02d.jsonl", retry))
		if progress != nil {
			progress(fmt.Sprintf("%s attempt %d/%d", profileName, retry+1, a.Config.RetryLimit), log)
		}
		input := strings.NewReader(prompt)
		err := runProcess(ctx, cwd, log, args, input, resourceEnv(dir))
		// Every failure below carries its bounded summary (AX-021): the
		// operation role, the agent identity, the exit status, the agent's own
		// reported cause, and the Looper-owned records beside the run. The
		// raw event log is evidence, never context: a session stream carries
		// private reasoning.
		operation := operationOf(role)
		tool := toolName
		agentEvidence := []FailureEvidence{
			{Kind: "log", Reference: log},
			{Kind: "file", Reference: filepath.Join(dir, "invocation.json")},
		}
		var launchErr *LaunchError
		if errors.As(err, &launchErr) {
			return nil, &AgentError{Kind: "invalid_request", Detail: fmt.Sprintf("%v; see %s and %s", err, filepath.Join(dir, "prompt.txt"), filepath.Join(dir, "invocation.json")),
				Summary: (&FailureSummary{
					Operation: opLaunch, Tool: tool + " [" + launchErr.Stage + "]", Outcome: outcomeLaunch,
					Cause: launchErr.Err.Error(),
					Evidence: []FailureEvidence{
						{Kind: "file", Reference: filepath.Join(dir, "prompt.txt")},
						{Kind: "file", Reference: filepath.Join(dir, "invocation.json")},
					},
				}).bound()}
		}
		raw, readErr := readAgentLog(log, 64<<20)
		if readErr == nil {
			recordAgentUsage(ctx, log, kind, profile.Model, raw)
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if readErr != nil {
			return nil, readErr
		}
		wrapper := adapter.protocol.envelope(raw)
		reportedError := false
		if string(wrapper["is_error"]) == "true" && err == nil {
			reportedError = true
			err = errors.New("agent returned an execution error")
		}

		if err != nil {
			// Classification reads the process error and the agent's own
			// error text, never raw log bytes. The session log echoes tool
			// output and project files: ordinary text that mentions billing
			// or quotas would end the run as a configuration failure, and a
			// status number printed by a test would buy a full round of
			// retries.
			message := streamErrorMessage(raw)
			failure := classifyFailure(err.Error() + "\n" + message)
			if failure == "transient" && retry+1 < a.Config.RetryLimit {
				delay := min(10*time.Minute, a.Config.RetryDelay*time.Duration(1<<min(retry, 8)))
				if progress != nil {
					progress(fmt.Sprintf("%s retry in %s after a transient failure", profileName, delay), log)
				}
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(delay):
					continue
				}
			}
			detail := fmt.Sprintf("%v; see %s", err, log)
			cause := shortText(err.Error(), maxFailureCause)
			if message != "" {
				// The agent's own failure text names account, model, and
				// request errors that the exit code alone hides.
				detail = fmt.Sprintf("%v; agent reported: %s; see %s", err, message, log)
				cause = message
			}
			code, signal := exitDetail(err)
			outcome := outcomeFor(err, code, signal)
			if reportedError {
				outcome = outcomeReported
			}
			retry := time.Time{}
			summary := &FailureSummary{
				Operation: operation, Tool: tool, ExitStatus: exitOf(code), Signal: signal,
				Outcome: outcome, Cause: cause, Evidence: agentEvidence,
			}
			if failure == failureQuota {
				// The provider names its own reset where it supplies one. The
				// controller waits out the window; this retry loop never does
				// (T125).
				retry, _ = quotaResetTime(message, time.Now())
				if retry.IsZero() {
					retry, _ = quotaResetTime(err.Error(), time.Now())
				}
				// The diagnostic itself reports the quota failure: its class,
				// the provider's reset wording in the cause, and the recovery
				// action. The provider's text stays as reported, including a
				// timestamp without a time zone (T136).
				summary.Outcome = outcomeQuota
				summary.Action = quotaRecoveryAction(retry)
			}
			return nil, &AgentError{Kind: failure, Detail: detail, Retry: retry, Summary: summary.bound()}
		}
		invalidResult := func(detail string) *AgentError {
			zero := 0
			return &AgentError{Kind: "invalid_result", Detail: detail, Summary: (&FailureSummary{
				Operation: operation, Tool: tool, ExitStatus: &zero, Outcome: outcomeInvalidResult,
				Cause: detail, Evidence: agentEvidence,
			}).bound()}
		}
		raw, err = adapter.protocol.result(invocation, wrapper)
		if err != nil {
			return nil, invalidResult(fmt.Sprintf("%v; see %s", err, dir))
		}
		data, err := extractObject(raw)
		if err != nil {
			return nil, invalidResult(fmt.Sprintf("%v; see %s", err, dir))
		}
		if err = atomicWrite(resultPath, append(data, '\n'), 0600); err != nil {
			return nil, err
		}
		return data, nil
	}
	return nil, &AgentError{Kind: "transient", Detail: "retry limit reached", Summary: (&FailureSummary{
		Operation: operationOf(role), Tool: toolName, Outcome: outcomeRetryLimit,
		Cause:    "every attempt failed transiently; the last error decided nothing new",
		Evidence: []FailureEvidence{{Kind: "file", Reference: filepath.Join(dir, "invocation.json")}},
	}).bound()}
}

// These byte targets are observations, not model context limits. Exceeding
// one does not reject work; actual usage is recorded from agent events.
func promptBudget(prompt string, summary, planning bool) (string, int) {
	if planning {
		return "planner", 4 << 10
	}
	if summary {
		return "worker", 16 << 10
	}
	if strings.HasPrefix(prompt, "You are running a ") {
		return "review", 16 << 10
	}
	if strings.HasPrefix(prompt, "Analyze additional requirements") {
		return "import", 16 << 10
	}
	if strings.HasPrefix(prompt, "Bootstrap a development backlog") {
		return "bootstrap", 16 << 10
	}
	return "consultation", 16 << 10
}
func readBounded(path string, limit int64) ([]byte, error) {
	s, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if s.Size() > limit {
		return nil, fmt.Errorf("artifact exceeds %d bytes: %s", limit, path)
	}
	return os.ReadFile(path)
}

// readAgentLog retains the end of oversized logs, where agents report final
// results and failures. Log size alone must not reject a completed run.
func readAgentLog(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	s, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if s.Size() <= limit {
		return io.ReadAll(io.LimitReader(f, limit))
	}
	marker := []byte("{\"type\":\"looper.log_truncated\",\"message\":\"Event log truncated; only the tail is retained\"}\n")
	if limit <= int64(len(marker)) {
		return nil, fmt.Errorf("event log limit is too small for truncation marker")
	}
	keep := limit - int64(len(marker))
	raw, err := io.ReadAll(io.NewSectionReader(f, s.Size()-keep, keep))
	if err != nil {
		return nil, err
	}
	// The retained bytes can start in the middle of a JSON event. Discard
	// that fragment so the marker and remaining events stay on separate lines.
	if newline := bytes.IndexByte(raw, '\n'); newline >= 0 {
		raw = raw[newline+1:]
	} else {
		raw = nil
	}
	raw = append(marker, raw...)
	if err := atomicWrite(path, raw, 0600); err != nil {
		return nil, err
	}
	return raw, nil
}

func extractObject(b []byte) (json.RawMessage, error) {
	b = bytes.TrimSpace(b)
	var v map[string]json.RawMessage
	if json.Unmarshal(b, &v) == nil && v != nil {
		return b, nil
	}
	// Accept one complete JSON fence surrounded by prose. Never choose
	// between multiple blocks or salvage a fragment of malformed JSON.
	var candidate []byte
	var block bytes.Buffer
	inside, blocks, validFence := false, 0, false
	for _, line := range bytes.Split(b, []byte{'\n'}) {
		trimmed := strings.TrimSpace(string(line))
		if strings.HasPrefix(trimmed, "```") {
			if !inside {
				blocks++
				inside = true
				validFence = trimmed == "```" || strings.EqualFold(trimmed, "```json")
				block.Reset()
			} else if trimmed == "```" {
				inside = false
				if validFence {
					candidate = bytes.TrimSpace(append([]byte(nil), block.Bytes()...))
				}
			} else {
				return nil, fmt.Errorf("final output contains malformed code fences")
			}
			continue
		}
		if inside {
			block.Write(line)
			block.WriteByte('\n')
		}
	}
	if blocks == 1 && !inside && len(candidate) > 0 && json.Unmarshal(candidate, &v) == nil && v != nil {
		return candidate, nil
	}
	return nil, fmt.Errorf("final output must contain one JSON object")
}

// Classification reads only the process error and the extracted stream
// error. The whole session log cannot be trusted here: a timed-out test the
// agent was fixing, a matching file name, or a bare number in echoed output
// would turn a deterministic failure into hours of retries, and ordinary
// project text that mentions billing or quotas would end the run as a
// configuration failure. Bare status numbers need context even in the
// trusted inputs: a status word (http, status, error, code) must stand
// before the code with no digit between, because a digit run alone can be a
// count, a line number, or a duration. That guard also keeps the process
// error's own "exit status 1" from pairing with a code in the stream error.
// Configuration covers account and entitlement failures (expired credit,
// unsupported model for the account tier) that repeat identically until an
// operator intervenes.
var transientFailure = regexp.MustCompile(`(?i)\b(?:http|status|error|code)\b[^0-9\n]{0,16}\b(?:429|500|502|503|504|529)\b|request rejected\s*\(\s*429\s*\)|rate.?limit|too many requests|bad gateway|service unavailable|gateway timeout|overloaded|connection (?:reset|refused|dropped)|network (?:error|unreachable|timeout)|temporarily unavailable|econnreset|econnrefused|etimedout|socket hang up`)
var configurationFailure = regexp.MustCompile(`(?i)\b(?:http|status|error|code)\b[^0-9\n]{0,16}\b(?:401|403)\b|unauthorized|authentication|permission denied|invalid api key|credit balance|billing|quota|usage limit|not supported when using|model .{0,60} not supported`)

// Timed quota exhaustion (T125). A closed usage window reports itself as a
// plan limit that will reset: the subscription five-hour wording, or the
// observed "Request rejected (429)" rejection that carries a usage limit
// ("[1308] Usage limit reached for 5 hour. Your limit will reset at ...").
// These recur identically until the window reopens, so they are neither
// configuration an operator can fix nor ordinary execution failure. Quota
// text without a timed shape ("this account quota is exhausted", billing,
// credit) keeps the configuration class above: no reset exists, so an
// operator must act. A 429 rejection without a usage limit is a request-rate
// limit ("[1302] Rate limit reached for requests"), not a closed window: it
// stays transient, so the in-run backoff retries it and no pause or pause
// budget is spent on it.
var quotaFailure = regexp.MustCompile(`(?i)request rejected\s*\(\s*429\s*\)[^\n]{0,80}?usage limit|usage limit.{0,160}reset|limit will reset|five[\s-]?hour usage limit`)

func classifyFailure(s string) string {
	if quotaFailure.MatchString(s) {
		return failureQuota
	}
	if transientFailure.MatchString(s) {
		return "transient"
	}
	if configurationFailure.MatchString(s) {
		return "configuration"
	}
	return "execution"
}

// quotaRecoveryAction states the recovery action a timed quota failure
// carries in its diagnostic (T136): the window closed, the work is retained,
// and no in-run retry is scheduled. The controller resumes the retained work
// when the window reopens; past the operator's pause budget the action names
// the manual resume (rerun after the reset) and the requeue path. The
// provider's own reset wording stays in the cause; this line only renders the
// parsed reset on the controller's clock for quick reading. A zone-free
// provider stamp can differ from these digits: the parse resolves it on the
// provider's clock first (quotaZoneFreeReset).
func quotaRecoveryAction(retry time.Time) string {
	if retry.IsZero() {
		return "Provider quota window with no reset reported; work is retained and no in-run retry is scheduled. Looper waits the configured pause; rerun Looper after the window reopens or requeue the held task (looper requeue)."
	}
	return fmt.Sprintf("Provider quota window; work is retained and no in-run retry is scheduled. Looper resumes it at %s; past the pause budget, rerun Looper after the reset or requeue the held task (looper requeue).",
		retry.Local().Format("2006-01-02 15:04:05"))
}

// quotaResetTime extracts the provider's reset time from a timed quota
// message (T125). A reset cue governs the parse (T142): the stamp or clock
// time the provider tied to its reset wording wins, so an unrelated
// datetime the message carries beside it — an incident start, a request
// timestamp, a maintenance window — never overrides the reported reset.
// Zone-stamped values keep their zone. A zone-free stamp is printed on the
// provider's clock, whose zone the message does not name, so
// quotaZoneFreeReset resolves it. Bare clock times resolve on the local
// clock. A clock time already past beyond the
// tolerance names the next day; inside it the past value stands, and the
// pause falls back to the rate-limit wait (T145). The reported text stays
// untouched in the pause and the hold evidence: provider clocks have been
// observed to differ from controller clocks, so no outage duration is
// derived from this value.

// quotaResetPastTolerance bounds how far a reported reset clock may already
// have passed before the next-day reading applies (T145). The provider clock
// differs from the controller clock by seconds to minutes, and the failure
// text arrives moments after the provider wrote it, so a clock inside the
// tolerance names a window that just reopened: the pause applies its
// existing rate-limit fallback wait instead of parking the work for a day.
const quotaResetPastTolerance = 10 * time.Minute

// quotaResetCue matches one reset cue and the stamp or clock time it
// introduces on the same line within 32 characters — the same cue words the
// clock reading has always required. The lazy gap takes the value nearest
// the cue, and the stamp alternative answers first, so a full datetime at
// the cue wins over the clock digits inside it.
var quotaResetCue = regexp.MustCompile(`(?i)\b(?:reset|resume|retry|reopen)[^\n]{0,32}?(?:(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(?::\d{2})?(?:Z|[+-]\d{2}:?\d{2})?)|(\d{1,2}:\d{2}(?::\d{2})?\s?(?:am|pm)?))\b`)

// quotaResetStamp matches a full datetime anywhere, for the fallback that
// reads a message reporting a reset stamp without any cue wording.
var quotaResetStamp = regexp.MustCompile(`\b(\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}(?::\d{2})?(?:Z|[+-]\d{2}:?\d{2})?)\b`)

// quotaResetRelative reads a relative delay. Units join with or without a
// separator: "4h 57m", "4h, 57m", and the compact "4h57m58s" all carry the
// whole delay, so the joiner is `[,\s]*` — requiring a separator dropped every
// unit after the first in the compact spelling and woke the pause early.
var quotaResetRelative = regexp.MustCompile(`(?i)\b(?:in|after)\s+((?:\d+(?:\.\d+)?\s*(?:hours?|hrs?|h|minutes?|mins?|m|seconds?|secs?|s)[,\s]*)*(?:\d+(?:\.\d+)?\s*(?:hours?|hrs?|h|minutes?|mins?|m|seconds?|secs?|s))?)`)
var quotaResetUnit = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*(hours?|hrs?|h|minutes?|mins?|m|seconds?|secs?|s)`)

func quotaResetTime(s string, now time.Time) (time.Time, bool) {
	for _, m := range quotaResetCue.FindAllStringSubmatch(s, -1) {
		if t, ok := quotaStampTime(m[1]); ok {
			return quotaZoneFreeReset(t, m[1], s, now), true
		}
		if t, ok := quotaClockTime(m[2], now); ok {
			return t, true
		}
	}
	for _, m := range quotaResetRelative.FindAllStringSubmatch(s, -1) {
		delay := time.Duration(0)
		for _, part := range quotaResetUnit.FindAllStringSubmatch(m[1], -1) {
			value, err := strconv.ParseFloat(part[1], 64)
			if err != nil {
				continue
			}
			switch part[2][0] {
			case 'h':
				delay += time.Duration(value * float64(time.Hour))
			case 'm':
				delay += time.Duration(value * float64(time.Minute))
			case 's':
				delay += time.Duration(value * float64(time.Second))
			}
		}
		if delay > 0 {
			return now.Add(delay), true
		}
	}
	// Last resort for a message without a cued value: the first full
	// datetime, the reading the stamp branch always had (T125).
	for _, m := range quotaResetStamp.FindAllStringSubmatch(s, -1) {
		if t, ok := quotaStampTime(m[1]); ok {
			return quotaZoneFreeReset(t, m[1], s, now), true
		}
	}
	return time.Time{}, false
}

// quotaRequestID reads the request identifier a provider appends to its 429
// message. The observed identifier starts with the provider's clock in 14
// digits: "[2026113020355241bcc888fb2848bd]" is 2026-11-30 20:35:52.
var quotaRequestID = regexp.MustCompile(`\[(\d{14})[0-9A-Za-z]{0,64}\]`)

// quotaWindowLength reads the window length a message names: "Usage limit
// reached for 5 hour" names five hours.
var quotaWindowLength = regexp.MustCompile(`(?i)\blimit\b[^\n]{0,40}?\bfor\s+(\d{1,3})\s*(hours?|days?|weeks?)\b`)

// quotaZoneSpan bounds the difference between the provider's clock and the
// controller's: real zones run from UTC-12 to UTC+14, and the tolerance
// covers clock skew and delivery delay.
const quotaZoneSpan = 14*time.Hour + quotaResetPastTolerance

// quotaZoneFreeReset resolves a reset stamp that names no zone. A
// zone-stamped value returns unchanged. The provider prints the stamp on its
// own clock, and the observed provider prints UTC+8 while controllers run in
// other zones: the local reading ended each pause seven hours late in field
// use. Two readings avoid the zone:
//
//   - With a request identifier, the reset is a delay between two times the
//     provider printed on one clock: the stamp minus the identifier clock.
//     The identifier is used only when its clock lies inside the span of
//     real zones and the delay lies inside the window, because the provider
//     does not document its format.
//   - Without one, the local reading stands, bounded by the window length
//     the message names: a reset beyond the window, or one already past
//     beyond the tolerance, is a wrong reading and waits the full window.
//
// A message that names no window keeps the local reading.
func quotaZoneFreeReset(local time.Time, value, s string, now time.Time) time.Time {
	if !quotaStampZoneFree(value) {
		return local
	}
	window := quotaWindow(s)
	if delay, ok := quotaProviderDelay(value, s, now, window); ok {
		return now.Add(delay)
	}
	if window <= 0 {
		return local
	}
	if local.After(now.Add(window)) || local.Before(now.Add(-quotaResetPastTolerance)) {
		return now.Add(window)
	}
	return local
}

func quotaStampZoneFree(value string) bool {
	return !strings.HasSuffix(value, "Z") && !strings.ContainsAny(value[min(len(value), 10):], "+-")
}

// quotaProviderDelay reads the delay between the identifier clock and the
// reset stamp, both on the provider's clock.
func quotaProviderDelay(value, s string, now time.Time, window time.Duration) (time.Duration, bool) {
	m := quotaRequestID.FindStringSubmatch(s)
	if m == nil {
		return 0, false
	}
	sent, err := time.Parse("20060102150405", m[1])
	if err != nil {
		return 0, false
	}
	reset, ok := quotaStampOn(value, time.UTC)
	if !ok {
		return 0, false
	}
	// Both values parse as UTC digits, so the identifier minus now is the
	// provider's zone offset plus delivery delay.
	if offset := sent.Sub(now); offset < -quotaZoneSpan || offset > quotaZoneSpan {
		return 0, false
	}
	bound := window
	if bound <= 0 {
		bound = maxQuotaPause
	}
	delay := reset.Sub(sent)
	if delay < -quotaResetPastTolerance || delay > bound {
		return 0, false
	}
	return delay, true
}

func quotaWindow(s string) time.Duration {
	m := quotaWindowLength.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil || n <= 0 {
		return 0
	}
	switch strings.ToLower(m[2])[0] {
	case 'h':
		return time.Duration(n) * time.Hour
	case 'd':
		return time.Duration(n) * 24 * time.Hour
	default:
		return time.Duration(n) * 7 * 24 * time.Hour
	}
}

// quotaStampTime parses one full datetime stamp: a zone-stamped value keeps
// its zone; a zone-free value reads on the local clock, and
// quotaZoneFreeReset then corrects it (T125).
func quotaStampTime(value string) (time.Time, bool) {
	return quotaStampOn(value, time.Local)
}

func quotaStampOn(value string, loc *time.Location) (time.Time, bool) {
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t, true
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02T15:04", "2006-01-02 15:04"} {
		if t, err := time.ParseInLocation(layout, value, loc); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// quotaClockTime parses one clock time on the local clock; a time already
// past beyond the tolerance names the next day, and inside it the past
// value stands for the pause's fallback wait (T125, T145).
func quotaClockTime(value string, now time.Time) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	// time.Parse matches the AM/PM marker case-sensitively; providers
	// print both cases.
	value = strings.TrimSpace(value)
	if n := len(value); n > 2 {
		value = value[:n-2] + strings.ToUpper(value[n-2:])
	}
	for _, layout := range []string{time.Kitchen, "15:04", "15:04:05"} {
		t, err := time.Parse(layout, value)
		if err != nil {
			continue
		}
		date := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).
			Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute + time.Duration(t.Second())*time.Second)
		if !date.After(now) {
			if now.Sub(date) <= quotaResetPastTolerance {
				// A reset already past by seconds to minutes is
				// provider clock skew or delivery delay, not a window
				// that closes tomorrow (T145). The past value reaches
				// the pause, whose existing rate-limit fallback wait
				// reopens it imminently.
				return date, true
			}
			date = date.AddDate(0, 0, 1)
		}
		return date, true
	}
	return time.Time{}, false
}

// streamErrorMessage returns the agent's own failure text from the tail of an
// event stream, or "" when the stream records no error. Codex reports
// {"type":"error","message":...} and {"type":"turn.failed","error":{...}};
// Claude reports a result with is_error. Scanning backwards returns the
// failure that ended the turn when earlier errors were recovered.
func streamErrorMessage(raw []byte) string {
	lines := bytes.Split(tail(raw, 64<<10), []byte{'\n'})
	for i := len(lines) - 1; i >= 0; i-- {
		var o struct {
			Type    string `json:"type"`
			Message string `json:"message"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
			IsError bool   `json:"is_error"`
			Result  string `json:"result"`
		}
		if json.Unmarshal(lines[i], &o) != nil {
			continue
		}
		message := ""
		switch {
		case o.Type == "error":
			message = o.Message
		case o.Type == "turn.failed":
			message = o.Error.Message
		case o.Type == "result" && o.IsError:
			message = o.Result
		}
		if message != "" {
			return shortText(message, 300)
		}
	}
	return ""
}
func tail(b []byte, n int) []byte {
	if len(b) > n {
		return b[len(b)-n:]
	}
	return b
}
func resourceEnv(dir string) map[string]string {
	id := digest([]byte(dir))[:20]
	return map[string]string{"LOOPER_ATTEMPT_ID": id, "LOOPER_RESOURCE_PREFIX": "looper_" + id, "LOOPER_ARTIFACT_DIR": dir, "LOOPER_RESOURCE_CLEANUP_FILE": filepath.Join(dir, resourceCleanupFile)}
}

// workerPrompt renders one task's implementation prompt. base is the revision
// the worktree assembled from: the revision a worker can actually read, and
// therefore the one its reconciliation follow-ups name (T139).
func workerPrompt(b Backlog, t Task, c agentContext, base string) string {
	data, _ := json.MarshalIndent(t, "", "  ")
	sources, _ := json.Marshal(b.Sources)
	contract := string(data)
	if len(data) > 8<<10 {
		contract = "Read the complete task contract and acceptance criteria in " + c.Task
	}
	if len(sources) > 1024 {
		sources = []byte(`(listed in the accepted backlog snapshot)`)
	}
	goal := strings.Join(strings.Fields(b.Goal), " ")
	if len(goal) > 512 {
		// The inline budget would clip the goal mid-word. Refer to the
		// complete goal instead of presenting a truncated value as the goal.
		goal = "The complete goal does not fit in this prompt. Read the accepted backlog snapshot at " + c.Backlog + ", extract its goal field, and work from that complete goal. Do not print the entire backlog or treat this line as the goal."
	}
	p := fmt.Sprintf(`Complete task %s: %s.
You work autonomously in a private Git worktree. Read repository instructions and source files %s.
Project goal: %s
Task contract:
%s
Implement the outcome and exercise its acceptance criteria. Repair problems you can resolve locally.
Setup and verification must preserve the project files they receive; checks receive uncommitted candidate changes in a detached worktree, so do not require an empty Git status or infer candidate history from HEAD.
Include ignore rules for generated output. Remove tracked build artifacts when necessary.
Do not edit the backlog, other worktrees, shared Git refs, or repository configuration. Do not push.
Use LOOPER_RESOURCE_PREFIX for private databases and temporary resources. Bind servers to free ports.
Register cleanup for external resources in LOOPER_RESOURCE_CLEANUP_FILE before creating them. Make cleanup idempotent and check ownership before removal. Looper runs cleanup after this operation finishes; interrupted work retains resources for recovery.
Preserve cleanup already registered by setup. For Docker containers, set labels io.looper.resource-prefix=$LOOPER_RESOURCE_PREFIX and io.looper.artifact=$LOOPER_ARTIFACT_DIR. The Docker cleanup then finds each owned container. Keep shared services outside this cleanup.
Do not weaken acceptance criteria or remove failing tests to claim success.
If an external prerequisite is missing, report blocked with an explicit unblock condition.
Return JSON: task_id, status (done or blocked), summary, files (array), blockers (array),
followups (array of title, details, evidence, depends_on, priority, owner, key, existing_task_id, transition, revision), and unblock_when (string).
A followup may reconcile existing_task_id with transition "resume", "complete", or "reassign" and revision %s (this worktree's base revision).
Capture concrete missing work in followups; do not invent unrelated product goals.
%s
`, shortText(t.ID, 80), shortText(t.Title, 160), sources, goal, contract, base, findingInstructions)
	p += c.references()
	p += "Read requirements relevant to this task. Use the complete index to find constraints; unrelated tasks are context only.\n"
	if c.Feedback != "" {
		p += "\nRepair the task using the retained code and this evidence. Inspect existing edits before changing them.\nRead repair feedback: " + c.Feedback + "\nRead that feedback and the earlier attempt records it names for this failure before repeating an approach; you need not reread every log or rerun every command."
	}
	return p
}

func planPrompt(b Backlog, c agentContext) string {
	p := `Plan execution for Looper. Read repository instructions and the source_files in the accepted backlog snapshot.
This is an inspection-only planning step. Read files and search existing code and configuration.
Do not run builds, tests, benchmarks, dataset or corpus generators, package installation, or application commands.
Do not delegate work. Identify setup and verification commands from existing documentation, manifests, and scripts;
return those commands for later execution by workers and checks. Do not execute them to validate this plan.
Keep checks scoped to the current development round. Later-platform tasks retain their acceptance requirements but do not impose unavailable tools on current checks.
Focus on unfinished tasks; completed tasks provide context only. Do not change any files.
Return JSON with setup (shell command or empty string), verify (shell command),
and tasks [{task_id, write_paths: [relative file or directory prefixes], resources: [shared interface names]}].
Include each unfinished task. Use ["."] when the write scope is uncertain. Include generated files and wiring.
Setup must recreate ignored dependencies in each worktree. Never share mutable build output between worktrees.
Setup and verification must preserve the project files they receive.
Checks receive uncommitted candidate changes in a detached worktree.
Do not require an empty Git status or infer candidate history from HEAD.
Looper compares project trees to detect changes made by your commands.
Workers must implement ignore rules for generated output.
Checks must execute meaningful acceptance checks for the current implementation stage; a no-op is invalid.
Do not require commands implemented by later unfinished tasks. Preserve those commands in their task requirements and final review.
Checks run in a fresh integrated worktree. Verify product behavior without depending on Looper-private refs or worker commit history.
Commands receive LOOPER_RESOURCE_PREFIX unique to the operation and TMPDIR private to each process. Isolate databases and bind free ports.
Tasks sharing public interfaces or migration ordering need the same resource name, even if files differ.
Do not create tasks or change requirements. Use existing commands and lockfiles where available.`
	p += c.references()
	p += "\nUnfinished task index (read the snapshot for all tasks and dependencies):\n" + taskIndex(b, 1024)
	return p
}
