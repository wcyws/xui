package systemops

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"text/template"
	"time"
	"unicode/utf8"

	"github.com/wcyws/xui/internal/contracts/command"
	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contract "github.com/wcyws/xui/internal/contracts/systemops"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/credentials"
	"github.com/wcyws/xui/internal/controller/sshtransport"
	"github.com/wcyws/xui/internal/controller/tasks"
	"golang.org/x/crypto/ssh"
)

const CommandTemplateTaskKind = "node.command.template"
const commandTemplateCLI = "/usr/local/bin/xnode system command --json"
const httpsStatusCommand = `curl -q --globoff --config - --basic --request GET --proto '=https' --silent --output /dev/null --write-out '%{http_code}\n' --connect-timeout 10 --max-time 30 2>/dev/null
rc=$?
if [ "$rc" -ne 0 ]; then printf 'HTTPS request exited %s\n' "$rc" >&2; fi
exit "$rc"`

type CommandTemplateParameter struct {
	Name     string `json:"name"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
	Secret   bool   `json:"secret"`
	Help     string `json:"help"`
}
type CommandTemplate struct {
	ID           string                     `json:"id"`
	Version      string                     `json:"version"`
	Name         string                     `json:"name"`
	Parameters   []CommandTemplateParameter `json:"parameters"`
	Effect       string                     `json:"effect"`
	OutputPolicy string                     `json:"output_policy"`
}
type CommandTemplateCatalog struct {
	Templates []CommandTemplate `json:"templates"`
}
type CommandTemplatePublic struct {
	NodeID          string            `json:"node_id"`
	TemplateID      string            `json:"template_id"`
	TemplateVersion string            `json:"template_version"`
	Params          map[string]string `json:"params"`
	DisplayCommand  string            `json:"display_command"`
	DisplayStdin    string            `json:"display_stdin"`
	Effect          string            `json:"effect"`
	OutputPolicy    string            `json:"output_policy"`
}
type CommandTemplatePreview struct {
	CommandTemplatePublic
	SSHUsername string `json:"ssh_username"`
}
type CommandTemplateResult struct {
	CommandTemplatePublic
	Outcome        string `json:"outcome"`
	ExitCode       *int   `json:"exit_code"`
	OutputComplete bool   `json:"output_complete"`
	ErrorCode      string `json:"error_code"`
}
type CommandTemplateRunner interface {
	Run(context.Context, string, string, []byte) (sshtransport.CommandResult, error)
}
type commandTemplateAdmission struct {
	preview CommandTemplatePublic
	command string
	stdin   []byte
}
type CommandTemplateService struct {
	nodes       AptNodeReader
	credentials credentials.CredentialGetter
	runner      CommandTemplateRunner
	creator     *tasks.TaskCreator
	store       AptTaskStore
	dispatcher  *tasks.Dispatcher
	admission   sync.Map
}

func NewCommandTemplateService(nodes AptNodeReader, getter credentials.CredentialGetter, runner CommandTemplateRunner, creator *tasks.TaskCreator, store AptTaskStore, dispatcher *tasks.Dispatcher) *CommandTemplateService {
	return &CommandTemplateService{nodes: nodes, credentials: getter, runner: runner, creator: creator, store: store, dispatcher: dispatcher}
}

// CommandTemplateVersion returns the version accepted for new requests.
func CommandTemplateVersion(id string) string {
	switch id {
	case "journal-unit":
		return "1"
	case "https-basic-status":
		return "2"
	default:
		return ""
	}
}

func (*CommandTemplateService) ListCommandTemplates(context.Context) (CommandTemplateCatalog, error) {
	return CommandTemplateCatalog{Templates: []CommandTemplate{
		{ID: "journal-unit", Version: CommandTemplateVersion("journal-unit"), Name: "读取准确服务日志", Parameters: []CommandTemplateParameter{
			{Name: "unit", Label: "准确服务 ID", Type: "string", Required: true, Help: "完整 .service ID；不接受路径、通配或空实例。"},
			{Name: "lines", Label: "日志条数", Type: "integer", Required: true, Help: "十进制字符串 1–200，无前导零。"},
		}, Effect: "只读所选 Node 的准确服务日志；不安装、重启、清理或修改 Core/Draft。经当前 SSH 账号交给 root Agent 非交互执行。", OutputPolicy: "原 stdout/stderr 和实际进程退出；无日志不证明服务存在或运行。"},
		{ID: "https-basic-status", Version: CommandTemplateVersion("https-basic-status"), Name: "读取 HTTPS 状态", Parameters: []CommandTemplateParameter{
			{Name: "url", Label: "HTTPS URL", Type: "string", Required: true, Help: "公开绝对 HTTPS URL，有 host、无 userinfo；按原值消费。"},
			{Name: "username", Label: "公开用户名", Type: "string", Required: true, Help: "非空 UTF-8；无冒号或 ASCII 控制字符。"},
			{Name: "password", Label: "一次性密码", Type: "string", Required: true, Secret: true, Help: "非空 UTF-8；无 ASCII 控制字符，保留引号、反斜杠和空格。"},
		}, Effect: "请求由所选 Node 发往所示公开 HTTPS URL，Basic 凭据交给该目标。正常 TLS 验证，不跟随重定向；连接/总时限 10/30 秒。经当前 SSH 账号交给 root Agent 非交互执行。", OutputPolicy: "只显示 HTTP 状态和真实进程退出；正文/headers 不显示，401 与 curl exit 0 分列。"},
	}}, nil
}

var commandTemplateLines = regexp.MustCompile(`^[1-9][0-9]*$`)

func templateParameterNames(id string) []string {
	switch id {
	case "journal-unit":
		return []string{"unit", "lines"}
	case "https-basic-status":
		return []string{"url", "username", "password"}
	}
	return nil
}
func ValidateCommandTemplateParams(id string, params map[string]string) error {
	names := templateParameterNames(id)
	invalid := derrors.New(derrors.CodeInvalid, "template parameters are invalid")
	if names == nil || len(params) != len(names) {
		return invalid
	}
	for _, name := range names {
		value, exists := params[name]
		if !exists || !utf8.ValidString(value) {
			return invalid
		}
	}
	if id == "journal-unit" {
		if !(CleanupSelection{Services: []string{params["unit"]}, Packages: []CleanupPackageID{}}).Valid() || !commandTemplateLines.MatchString(params["lines"]) {
			return invalid
		}
		n, err := strconv.Atoi(params["lines"])
		if err != nil || n > 200 {
			return invalid
		}
	} else {
		u, err := url.Parse(params["url"])
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(params["url"], "\x00\r\n") {
			return invalid
		}
		for _, name := range []string{"username", "password"} {
			if params[name] == "" {
				return invalid
			}
			for _, r := range params[name] {
				if r < 0x20 || r == 0x7f {
					return invalid
				}
			}
		}
		if strings.Contains(params["username"], ":") {
			return invalid
		}
	}
	return nil
}

func renderCommandTemplate(id string, params map[string]string) (string, []byte, error) {
	text := `journalctl --no-pager --output=cat --unit={{quote .unit}} --lines={{.lines}}`
	if id == "https-basic-status" {
		text = "url = \"{{config .url}}\"\nuser = \"{{config .username}}:{{config .password}}\"\n"
	}
	t, err := template.New(id).Option("missingkey=error").Funcs(template.FuncMap{
		"quote":  cleanupQuote,
		"config": func(s string) string { return strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(s) },
	}).Parse(text)
	if err != nil {
		return "", nil, err
	}
	var output bytes.Buffer
	if err := t.Execute(&output, params); err != nil {
		return "", nil, errors.New("template rendering failed")
	}
	if id == "https-basic-status" {
		return httpsStatusCommand, output.Bytes(), nil
	}
	return output.String(), []byte{}, nil
}

func (s *CommandTemplateService) prepare(ctx context.Context, nodeID, id, version string, params map[string]string) (commandTemplateAdmission, string, error) {
	var a commandTemplateAdmission
	if version == "" || version != CommandTemplateVersion(id) {
		return a, "", derrors.New(derrors.CodeInvalid, "template version does not match")
	}
	if err := ValidateCommandTemplateParams(id, params); err != nil {
		return a, "", err
	}
	if s == nil || s.nodes == nil {
		return a, "", derrors.New(derrors.CodeUnavailable, "command templates are unavailable")
	}
	node, err := s.nodes.Get(ctx, nodeID)
	if err != nil {
		return a, "", err
	}
	public := make(map[string]string, len(params))
	for name, value := range params {
		if name != "password" {
			public[name] = value
		}
	}
	// Project before rendering; never search-and-replace execution material.
	display := make(map[string]string, len(params))
	for name, value := range public {
		display[name] = value
	}
	if id == "https-basic-status" {
		display["password"] = "<secret>"
	}
	displayCommand, displayStdin, err := renderCommandTemplate(id, display)
	if err != nil {
		return a, "", err
	}
	command, stdin, err := renderCommandTemplate(id, params)
	if err != nil {
		return a, "", err
	}
	catalog, _ := s.ListCommandTemplates(ctx)
	for _, item := range catalog.Templates {
		if item.ID == id {
			a = commandTemplateAdmission{preview: CommandTemplatePublic{nodeID, id, version, public, displayCommand, string(displayStdin), item.Effect, item.OutputPolicy}, command: command, stdin: append([]byte{}, stdin...)}
		}
	}
	return a, node.CredentialID, nil
}
func (s *CommandTemplateService) PreviewCommandTemplate(ctx context.Context, nodeID, id, version string, params map[string]string) (CommandTemplatePreview, error) {
	a, credentialID, err := s.prepare(ctx, nodeID, id, version, params)
	if err != nil {
		return CommandTemplatePreview{}, err
	}
	if s.credentials == nil {
		return CommandTemplatePreview{}, derrors.New(derrors.CodeUnavailable, "template SSH account is unavailable")
	}
	entity, err := s.credentials.Get(ctx, credentialID)
	if err != nil {
		return CommandTemplatePreview{}, err
	}
	// Get reads the opaque persisted secret too. Only Username is projected;
	// no codec/auth resolver or execution is involved in this preview.
	if entity.Username == "" || strings.TrimSpace(entity.Username) != entity.Username || !utf8.ValidString(entity.Username) {
		return CommandTemplatePreview{}, derrors.New(derrors.CodeInvalid, "template SSH account is unavailable")
	}
	return CommandTemplatePreview{CommandTemplatePublic: a.preview, SSHUsername: entity.Username}, nil
}
func (s *CommandTemplateService) RunCommandTemplate(ctx context.Context, nodeID, id, version string, params map[string]string) (contracttask.Task, error) {
	a, _, err := s.prepare(ctx, nodeID, id, version, params)
	if err != nil {
		return contracttask.Task{}, err
	}
	if s.runner == nil || s.creator == nil || s.store == nil || s.dispatcher == nil {
		return contracttask.Task{}, derrors.New(derrors.CodeUnavailable, "command template runtime is unavailable")
	}
	raw, err := json.Marshal(CommandTemplateResult{CommandTemplatePublic: a.preview, Outcome: "queued"})
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.dispatcher.Enqueue(func() (contracttask.Task, error) {
		t, err := s.creator.CreateTask(ctx, CommandTemplateTaskKind, &nodeID, raw)
		if err == nil {
			s.admission.Store(t.ID, a)
		}
		return t, err
	})
}

func (s *CommandTemplateService) HandleTask(ctx context.Context, t contracttask.Task) error {
	input, admitted := s.admission.LoadAndDelete(t.ID)
	if !admitted {
		return errors.New("command template was not accepted by this process")
	}
	a := input.(commandTemplateAdmission)
	r := CommandTemplateResult{CommandTemplatePublic: a.preview, Outcome: "unknown", ErrorCode: "command.exit_unknown"}
	feedback := tasks.NewFeedback(s.store)
	cause := feedback.SetPhase(ctx, t.ID, "command_running", 0)
	if cause == nil {
		_, cause = feedback.AppendLog(ctx, t.ID, contracttask.StreamSystem, contracttask.SourceCommandTemplate, "Starting the confirmed template once through the root Agent. Output follows the template policy; the response is unary.")
	}
	var nodeResult *contract.CommandResult
	if cause == nil {
		stdin, err := json.Marshal(contract.CommandRequest{NodeID: a.preview.NodeID, TaskID: t.ID, Command: a.command, Stdin: a.stdin})
		if err != nil {
			return err
		}
		wire, runErr := s.runner.Run(ctx, a.preview.NodeID, commandTemplateCLI, stdin)
		data, decodeErr := decodeTemplateWire(wire.Stdout, a.preview.NodeID, t.ID)
		cause = errors.Join(runErr, decodeErr)
		if decodeErr == nil {
			nodeResult = &data
			var exit *ssh.ExitError
			unaryReceived := runErr == nil || errors.As(runErr, &exit) && exit.ExitStatus() >= 0 && exit.Signal() == ""
			if unaryReceived && data.ExitCode != nil {
				r.ExitCode = data.ExitCode
				r.Outcome, r.ErrorCode = "completed", ""
				if *data.ExitCode != 0 {
					r.Outcome, r.ErrorCode = "failed", "command.nonzero_exit"
				}
			} else if unaryReceived && !data.Started {
				r.Outcome, r.ErrorCode = "failed", data.ErrorCode
			}
		}
	} else {
		r.ErrorCode = "command.feedback_failed"
	}
	finalCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	var feedbackErr error
	if nodeResult != nil {
		output := newCustomCommandOutput(func(stream contracttask.LogStream, message string) error {
			_, err := feedback.AppendLog(finalCtx, t.ID, stream, contracttask.SourceCommandTemplate, message)
			return err
		})
		feedbackErr = output.Write(sshtransport.StreamStdout, nodeResult.Stdout)
		if feedbackErr == nil {
			feedbackErr = output.Write(sshtransport.StreamStderr, nodeResult.Stderr)
		}
		if feedbackErr == nil {
			feedbackErr = output.Finish()
		}
		r.OutputComplete = nodeResult.OutputComplete && r.ExitCode != nil && feedbackErr == nil
	}
	_, logErr := feedback.AppendLog(finalCtx, t.ID, contracttask.StreamSystem, contracttask.SourceCommandTemplate, "Template result: "+r.Outcome+". No automatic retry; process exit does not establish system or authentication readiness.")
	feedbackErr = errors.Join(feedbackErr, logErr)
	if feedbackErr != nil {
		r.OutputComplete, r.ErrorCode = false, "command.feedback_failed"
	}
	if r.Outcome != "completed" {
		cause = errors.Join(cause, errors.New("command template did not complete successfully"))
	}
	return errors.Join(cause, feedbackErr, s.persist(finalCtx, t.ID, r))
}

func decodeTemplateWire(raw []byte, nodeID, taskID string) (contract.CommandResult, error) {
	invalid := errors.New("system command response is invalid or mismatched")
	if len(raw) == 0 || raw[len(raw)-1] != '\n' || bytes.IndexByte(raw, '\n') != len(raw)-1 {
		return contract.CommandResult{}, invalid
	}
	var envelope struct {
		Type      string          `json:"type"`
		RequestID string          `json:"request_id"`
		OK        *bool           `json:"ok"`
		Data      json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &envelope) != nil || envelope.Type != command.ResponseType || !strings.HasPrefix(envelope.RequestID, "xnode-") || envelope.OK == nil {
		return contract.CommandResult{}, invalid
	}
	r, err := contract.DecodeCommandResult(envelope.Data)
	if err != nil || r.NodeID != nodeID || r.TaskID != taskID || r.ExitCode != nil && (*envelope.OK != (*r.ExitCode == 0)) || r.ExitCode == nil && *envelope.OK || !r.Started && r.ErrorCode == "" {
		return contract.CommandResult{}, invalid
	}
	return r, nil
}

func (s *CommandTemplateService) persist(ctx context.Context, id string, r CommandTemplateResult) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return s.store.UpdatePayload(ctx, id, raw, r.Outcome, 0)
}
func (s *CommandTemplateService) RecoverInterrupted(ctx context.Context) error {
	previous, err := s.store.List(ctx, contracttask.TaskFilter{Kind: CommandTemplateTaskKind})
	if err != nil {
		return err
	}
	for _, t := range previous {
		if t.Status != contracttask.StatusQueued && t.Status != contracttask.StatusRunning {
			continue
		}
		var r CommandTemplateResult
		if err := json.Unmarshal(t.Payload, &r); err != nil {
			return err
		}
		r.Outcome, r.ErrorCode, r.ExitCode, r.OutputComplete = "unknown", "command.process_interrupted", nil, false
		if err := s.persist(ctx, t.ID, r); err != nil {
			return err
		}
		if _, err := s.store.UpdateStatus(ctx, t.ID, contracttask.StatusFailed, "unknown", 0); err != nil {
			return err
		}
	}
	return nil
}
