package tasks

import (
	"context"
	"unicode/utf8"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
)

type FeedbackRepository interface {
	SetPhase(context.Context, string, string, int) error
	AppendLog(context.Context, contracttask.TaskLog) (int64, error)
}

// Feedback writes through the producer's existing caller-owned repository.
type Feedback struct {
	repository FeedbackRepository
}

func NewFeedback(repository FeedbackRepository) *Feedback {
	return &Feedback{repository: repository}
}

func (f *Feedback) SetPhase(ctx context.Context, taskID, phase string, progress int) error {
	if f == nil || isNilLike(f.repository) {
		return derrors.Unavailable("task feedback is unavailable", "tasks.SetPhase")
	}
	return f.repository.SetPhase(ctx, taskID, phase, progress)
}

// AppendLog validates the entire message before writing UTF-8-sized chunks.
// On a later failure, the returned sequence identifies the committed prefix.
func (f *Feedback) AppendLog(ctx context.Context, taskID string, stream contracttask.LogStream, source, message string) (int64, error) {
	log := contracttask.TaskLog{TaskID: taskID, Stream: stream, Source: source, Message: message}
	if ctx == nil || !log.ValidInput(contracttask.MaxLogInputBytes) {
		return 0, derrors.Invalid("task log input is invalid", "tasks.AppendLog")
	}
	if f == nil || isNilLike(f.repository) {
		return 0, derrors.Unavailable("task feedback is unavailable", "tasks.AppendLog")
	}
	var last int64
	for {
		end := min(len(message), contracttask.MaxLogMessageBytes)
		if end < len(message) {
			for !utf8.RuneStart(message[end]) {
				end--
			}
		}
		log.Message = message[:end]
		sequence, err := f.repository.AppendLog(ctx, log)
		if err != nil {
			return last, err
		}
		last = sequence
		if end == len(message) {
			return last, nil
		}
		message = message[end:]
	}
}
