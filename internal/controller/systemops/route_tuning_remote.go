package systemops

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
	"github.com/wcyws/xui/internal/controller/sshtransport"
)

const routeTuningMarker = "# XUI route TCP tuning (managed)"

var routeKeyList = strings.Join(routeTuningKeys[:], " ")

const routeFilePath = "p='" + RouteTuningPersistencePath + "'\n"

// Output the exact bytes only for an owned regular file.
const routeReadFile = routeFilePath + `if [ ! -d /etc/sysctl.d ] || [ ! -x /etc/sysctl.d ] || [ ! -r /etc/sysctl.d ]; then
  printf '%s\n' 'persistence_state=unavailable'
  exit 73
elif [ -L "$p" ]; then
  printf '%s\n' 'persistence_state=symlink'
  exit 73
elif [ -e "$p" ]; then
  if [ ! -f "$p" ]; then
    printf '%s\n' 'persistence_state=nonregular'
    exit 73
  fi
  first=$(head -n 1 "$p") || exit $?
  if [ "$first" != '` + routeTuningMarker + `' ]; then
    printf '%s\n' 'persistence_state=unowned'
    exit 73
  fi
  content=$(base64 -w0 "$p") || exit $?
  printf '%s\n' 'persistence_state=owned' "persistence_content=$content"
else
  printf '%s\n' 'persistence_state=absent'
fi
`

// compare_file is called immediately before changing the managed file. The
// expected and replacement bytes travel as base64 lines on stdin.
const routeCompareFile = routeFilePath + `compare_file() {
  if [ -L "$p" ]; then return 1; fi
  if [ "$expected_state" = absent ]; then
    [ -d /etc/sysctl.d ] && [ -r /etc/sysctl.d ] && [ -x /etc/sysctl.d ] && [ ! -e "$p" ]
  else
    [ -f "$p" ] && current=$(base64 -w0 "$p") && [ "$current" = "$expected_content" ]
  fi
}
IFS= read -r expected_state && IFS= read -r expected_content || exit 73
compare_file || { printf '%s\n' 'Managed file changed since the before observation.' >&2; exit 74; }
`

const routeWriteFile = routeCompareFile + `IFS= read -r desired_state && IFS= read -r desired_content || exit 73
if [ "$desired_state" = absent ]; then
  if [ "$expected_state" = owned ]; then rm -- "$p"; fi
  exit $?
fi
if [ "$expected_state" = owned ] && [ "$expected_content" = "$desired_content" ]; then exit 0; fi
tmp=$(mktemp -- "$p.XXXXXXXX") || exit $?
trap 'rm -f -- "$tmp"' EXIT
printf '%s' "$desired_content" | base64 -d > "$tmp" || exit $?
if [ "$expected_state" = owned ]; then
  chmod --reference="$p" -- "$tmp" || exit $?
else
  chmod 0644 -- "$tmp" || exit $?
fi
compare_file || { printf '%s\n' 'Managed file changed since the before observation.' >&2; exit 74; }
if [ "$expected_state" = absent ]; then
  ln -T -- "$tmp" "$p"
else
  mv -fT -- "$tmp" "$p"
fi`

func (s *NetworkTuningService) executeRouteTuning(ctx context.Context, t contracttask.Task, execution *routeExecution) error {
	result, original := &execution.result, execution.original
	_, reader, runner, err := s.routeDependencies()
	if err != nil {
		result.Outcome, result.ErrorCode = "failed", "route.unavailable"
		return err
	}
	if original != nil {
		apply, err := reader.Get(ctx, result.OriginalTaskID)
		if err == nil && (apply.Kind != execution.source.Kind || apply.Status != execution.source.Status ||
			apply.NodeID == nil || *apply.NodeID != result.NodeID || !bytes.Equal(apply.Payload, execution.source.Payload)) {
			err = errors.New("original route application record changed")
		}
		if err == nil {
			err = s.checkLaterRouteTuning(ctx, result.NodeID, apply, &t)
		}
		if err != nil {
			result.Outcome, result.ErrorCode = "failed", "route.restore_history_changed"
			return err
		}
	}

	var feedbackErr error
	run := func(stage, command string, input []byte) (sshtransport.CommandResult, *int, error) {
		r, exit, err, logErr := s.runTuningStageWith(ctx, t.ID, stage, func(sink sshtransport.StreamSink) (sshtransport.CommandResult, error) {
			r, err := runner.RunConfirmed(ctx, result.NodeID, execution.trust, command, input)
			_ = sink(sshtransport.StreamStdout, r.Stdout)
			_ = sink(sshtransport.StreamStderr, r.Stderr)
			return r, err
		})
		result.Stages = append(result.Stages, TuningStage{Name: stage, ExitCode: exit})
		feedbackErr = errors.Join(feedbackErr, logErr)
		return r, exit, err
	}
	fail := func(outcome, code string, errs ...error) error {
		result.Outcome, result.ErrorCode = outcome, code
		return errors.Join(errors.New(code), feedbackErr, errors.Join(errs...))
	}
	before, beforeExit, beforeErr := run("observe_before", routeObserveCommand()+routeReadFile+`exit "$rc"`, nil)
	result.Before = routeObservation(before.Stdout, beforeExit)
	result.Persistence.Before = routeObservedFile(before.Stdout)
	var trustRequired *domainnodes.SSHTrustRequired
	code, _ := derrors.CodeOf(beforeErr)
	switch {
	case errors.As(beforeErr, &trustRequired) || code == derrors.CodeConflict:
		return fail("failed", "route.ssh_trust_changed", beforeErr)
	case beforeExit == nil:
		return fail("unknown", "route.before_unconfirmed", beforeErr)
	case !routeExitOK(beforeExit) || result.Before == nil || !result.Before.Complete || !routeUsableFile(result.Persistence.Before):
		return fail("failed", "route.before_unavailable", beforeErr)
	}
	desiredFile := routeFileForSettings(result.Settings)
	if original != nil {
		if !routeCurrentBelongsToApply(result, original) {
			return fail("failed", "route.current_state_conflict")
		}
		desiredFile = original.Persistence.Before
	}

	check, supportExit, supportErr := run("check_support", routeSupportCommand(result.Settings), nil)
	if !routeExitOK(supportExit) {
		switch string(check.Stdout) {
		case "congestion_unavailable\n":
			return fail("failed", "route.congestion_unavailable", supportErr)
		case "qdisc_unavailable\n":
			return fail("failed", "route.qdisc_unavailable", supportErr)
		default:
			return fail("unknown", "route.support_unconfirmed", supportErr)
		}
	}

	// A restart must recover the last durable before facts and whether a
	// command could have started, without rebuilding permission to run it.
	result.RuntimeAttempted = true
	if err := errors.Join(feedbackErr, s.persistRoute(ctx, t.ID, result, "observe_before")); err != nil {
		result.RuntimeAttempted = false
		return fail("failed", "route.feedback_failed", err)
	}
	_, exit, applyErr := run("write_runtime", routeWriteRuntime(result.Before.Values, result.Settings), routeFileInput(result.Persistence.Before))
	result.ExitCode = exit
	if ctx.Err() != nil {
		return fail("unknown", "route.runtime_unconfirmed", applyErr)
	}
	after, afterExit, afterErr := run("observe_after", routeObserveCommand()+`exit "$rc"`, nil)
	result.After = routeObservation(after.Stdout, afterExit)
	if exit != nil && *exit == 74 {
		result.RuntimeAttempted = false
		return fail("failed", "route.current_state_conflict", applyErr, afterErr)
	}
	if exit == nil || result.After == nil || !result.After.Complete {
		return fail("unknown", "route.runtime_unconfirmed", applyErr, afterErr)
	}
	if !routeExitOK(exit) || !routeMatches(result.After.Values, result.Settings) {
		outcome := "failed"
		if !routeMatches(result.After.Values, result.Before.Values) {
			outcome = "partial"
		}
		return fail(outcome, "route.runtime_failed", applyErr, afterErr)
	}

	result.FileAttempted = true
	result.Persistence.Status = "unknown"
	if err := errors.Join(feedbackErr, s.persistRoute(ctx, t.ID, result, "observe_after")); err != nil {
		result.FileAttempted = false
		result.Persistence.Status = "not_attempted"
		return fail("partial", "route.feedback_failed", err)
	}
	_, fileExit, fileErr := run("write_persistence", routeWriteFile, routeFileInput(result.Persistence.Before, desiredFile))
	if ctx.Err() != nil {
		return fail("unknown", "route.persistence_unconfirmed", fileErr)
	}
	file, readExit, readErr := run("read_persistence", "export LC_ALL=C\n"+routeReadFile, nil)
	result.Persistence.After = routeObservedFile(file.Stdout)
	if fileExit == nil || readExit == nil || result.Persistence.After == nil {
		return fail("unknown", "route.persistence_unconfirmed", fileErr, readErr)
	}
	if !routeExitOK(fileExit) || !routeExitOK(readExit) || !routeSameFile(result.Persistence.After, desiredFile) {
		result.Persistence.Status = "failed"
		code := "route.persistence_failed"
		if *fileExit == 74 {
			code = "route.current_state_conflict"
		}
		return fail("partial", code, fileErr, readErr)
	}

	result.Persistence.Status = "verified"
	result.Outcome, result.ErrorCode = "applied", ""
	if original != nil {
		result.Outcome = "restored"
	}
	if feedbackErr != nil {
		result.ErrorCode = "route.feedback_failed"
	}
	return feedbackErr
}

func routeExitOK(exit *int) bool { return exit != nil && *exit == 0 }

func routeCurrentBelongsToApply(current, original *RouteTuningPayload) bool {
	for _, key := range routeTuningKeys {
		value := current.Before.Values[key]
		if routeSameValue(value, original.Before.Values[key]) {
			continue
		}
		if !routeSameValue(value, original.Settings[key]) ||
			original.After == nil || !routeSameValue(value, original.After.Values[key]) {
			return false
		}
	}
	file := current.Persistence.Before
	return routeSameFile(file, original.Persistence.Before) ||
		original.FileAttempted && routeSameFile(file, original.Persistence.After) && routeSameFile(file, routeFileForSettings(original.Settings))
}

func routeObserveCommand() string {
	return "export LC_ALL=C\nrc=0\nprintf 'kernel_release='\nuname -r || rc=$?\nsysctl " + routeKeyList + " || rc=$?\n"
}

func routeSupportCommand(settings TuningValues) string {
	return fmt.Sprintf(`export LC_ALL=C
available=$(sysctl -n net.ipv4.tcp_available_congestion_control) || exit $?
case " $available " in
  *' %[1]s '*) ;;
  *) printf 'congestion_unavailable\n'; printf 'Selected congestion control is unavailable: %[1]s\n' >&2; exit 73 ;;
esac
current=$(sysctl -n net.core.default_qdisc) || exit $?
case '%[2]s' in
  "$current"|pfifo_fast|pfifo|bfifo|pfifo_head_drop|mq|noqueue) exit 0 ;;
esac
if [ ! -d '/sys/module/sch_%[2]s' ] && ! modinfo -F filename 'sch_%[2]s' >/dev/null 2>&1; then
  printf 'qdisc_unavailable\n'
  printf 'Support for the selected default qdisc could not be confirmed: %[2]s\n' >&2
  exit 73
fi
`, *settings[routeCongestion], *settings[routeQdisc])
}

func routeWriteRuntime(before, settings TuningValues) string {
	var expected, assign []string
	for _, key := range routeTuningKeys {
		expected = append(expected, key+" = "+*before[key])
		assign = append(assign, "'"+key+"="+strings.Join(strings.Fields(*settings[key]), " ")+"'")
	}
	return "export LC_ALL=C\n" + routeCompareFile + "current=$(sysctl " + routeKeyList + ") || exit $?\n" +
		"if [ \"$current\" != '" + strings.Join(expected, "\n") + "' ]; then\n" +
		"  printf '%s\\n' 'Runtime values changed since the before observation.' >&2; exit 74\nfi\n" +
		"sysctl -w " + assign[0] + " && sysctl -w " + strings.Join(assign[1:], " ")
}

func routeObservation(stdout []byte, exit *int) *TuningObservation {
	observation := tuningObservationFor(stdout, exit, routeTuningKeys[:])
	if observation != nil {
		observation.Complete = observation.Complete && routeCompleteValues(observation.Values)
	}
	return observation
}

func routeCompleteValues(values TuningValues) bool {
	if len(values) != len(routeTuningKeys) {
		return false
	}
	for _, key := range routeTuningKeys {
		if values[key] == nil || !routeValidValue(key, *values[key]) {
			return false
		}
	}
	return true
}

func routeValidValue(key, value string) bool {
	if key == routeQdisc || key == routeCongestion {
		return value != "" && strings.IndexFunc(value, func(r rune) bool {
			return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-')
		}) == -1
	}
	fields := strings.Fields(value)
	// sysctl vectors are printed with tabs or spaces. Reject other characters
	// before carrying an observed value into a fixed shell command.
	if strings.IndexFunc(value, func(r rune) bool {
		return !(r >= '0' && r <= '9' || r == '-' || r == ' ' || r == '\t')
	}) != -1 {
		return false
	}
	count := 1
	if key == routeWmem || key == routeRmem {
		count = 3
	}
	if len(fields) != count {
		return false
	}
	for _, part := range fields {
		if _, err := strconv.ParseInt(part, 10, 64); err != nil {
			return false
		}
	}
	return true
}

func routeFileForSettings(settings TuningValues) *RouteTuningFile {
	lines := []string{routeTuningMarker}
	for _, key := range routeTuningKeys {
		lines = append(lines, key+" = "+strings.Join(strings.Fields(*settings[key]), " "))
	}
	return &RouteTuningFile{State: "owned", Content: []byte(strings.Join(lines, "\n") + "\n")}
}

func routeObservedFile(stdout []byte) *RouteTuningFile {
	var state, content string
	for _, line := range strings.Split(string(stdout), "\n") {
		if value, ok := strings.CutPrefix(line, "persistence_state="); ok {
			state = value
		}
		if value, ok := strings.CutPrefix(line, "persistence_content="); ok {
			content = value
		}
	}
	if state == "" {
		return nil
	}
	if state != "owned" {
		return &RouteTuningFile{State: state}
	}
	decoded, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return nil
	}
	return &RouteTuningFile{State: state, Content: decoded}
}

func routeFileInput(files ...*RouteTuningFile) []byte {
	var input strings.Builder
	for _, file := range files {
		input.WriteString(file.State)
		input.WriteByte('\n')
		input.WriteString(base64.StdEncoding.EncodeToString(file.Content))
		input.WriteByte('\n')
	}
	return []byte(input.String())
}
