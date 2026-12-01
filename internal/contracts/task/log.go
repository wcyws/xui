package task

import (
	"time"
	"unicode/utf8"
)

type LogStream string

const (
	StreamStdout LogStream = "stdout"
	StreamStderr LogStream = "stderr"
	StreamSystem LogStream = "system"

	SourceRunner          = "task.runner"
	SourceNodePush        = "node.push"
	SourceCoreInstall     = "node.core.install"
	SourceAptUpdate       = "node.apt.update"
	SourceKernelInstall   = "node.kernel.install"
	SourceKernelDefault   = "node.kernel.default"
	SourceNodeReboot      = "node.reboot"
	SourceSystemUpgrade   = "node.system.upgrade"
	SourceCommandTemplate = "node.command.template"
	SourceCustomCommand   = "node.custom.command"
	SourceNetworkTuning   = "node.network.tuning"
	SourceProviderCleanup = "node.provider.cleanup"

	MaxLogMessageBytes = 4096
	MaxLogInputBytes   = 65536
	LogBatchSize       = 256
)

// TaskLog is an independent, append-only record. The repository supplies its
// task-local sequence and UTC creation time only after a successful write.
type TaskLog struct {
	TaskID    string    `json:"task_id"`
	Sequence  int64     `json:"sequence"`
	Stream    LogStream `json:"stream"`
	Source    string    `json:"source"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

// ValidInput checks the frozen log input, without normalizing opaque IDs.
func (l TaskLog) ValidInput(messageLimit int) bool {
	return l.TaskID != "" && utf8.ValidString(l.TaskID) &&
		(l.Stream == StreamStdout || l.Stream == StreamStderr || l.Stream == StreamSystem) &&
		(l.Source == SourceRunner || l.Source == SourceNodePush || l.Source == SourceCoreInstall || l.Source == SourceAptUpdate || l.Source == SourceKernelInstall || l.Source == SourceKernelDefault || l.Source == SourceNodeReboot || l.Source == SourceSystemUpgrade || l.Source == SourceCustomCommand || l.Source == SourceCommandTemplate || l.Source == SourceNetworkTuning || l.Source == SourceProviderCleanup) &&
		utf8.ValidString(l.Message) && len(l.Message) <= messageLimit
}
