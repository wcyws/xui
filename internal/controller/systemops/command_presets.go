package systemops

import (
	"context"
	"crypto/rand"
	"strings"
	"time"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// CommandPreset is Controller-owned text. Loading it does not authorize execution.
type CommandPreset struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Command   string    `json:"command"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CommandPresetStore interface {
	List(context.Context) ([]CommandPreset, error)
	Create(context.Context, CommandPreset) (CommandPreset, error)
	Update(context.Context, CommandPreset) (CommandPreset, error)
	Delete(context.Context, string) error
}

type CommandPresetService struct {
	store CommandPresetStore
}

func NewCommandPresetService(store CommandPresetStore) *CommandPresetService {
	return &CommandPresetService{store: store}
}

func (s *CommandPresetService) available() error {
	if s == nil || s.store == nil {
		return derrors.New(derrors.CodeUnavailable, "command preset library is unavailable")
	}
	return nil
}

func validPresetText(name, command string) error {
	if strings.TrimSpace(name) == "" || !ValidCustomCommand(command) {
		return derrors.New(derrors.CodeInvalid, "name and command must be nonblank, and command must not contain NUL")
	}
	return nil
}

func (s *CommandPresetService) List(ctx context.Context) ([]CommandPreset, error) {
	if err := s.available(); err != nil {
		return nil, err
	}
	return s.store.List(ctx)
}

func (s *CommandPresetService) Create(ctx context.Context, name, command string) (CommandPreset, error) {
	if err := validPresetText(name, command); err != nil {
		return CommandPreset{}, err
	}
	if err := s.available(); err != nil {
		return CommandPreset{}, err
	}
	return s.store.Create(ctx, CommandPreset{ID: rand.Text(), Name: name, Command: command})
}

func (s *CommandPresetService) Update(ctx context.Context, id, name, command string) (CommandPreset, error) {
	if err := validPresetText(name, command); err != nil {
		return CommandPreset{}, err
	}
	if err := s.available(); err != nil {
		return CommandPreset{}, err
	}
	return s.store.Update(ctx, CommandPreset{ID: id, Name: name, Command: command})
}

func (s *CommandPresetService) Delete(ctx context.Context, id string) error {
	if err := s.available(); err != nil {
		return err
	}
	return s.store.Delete(ctx, id)
}
