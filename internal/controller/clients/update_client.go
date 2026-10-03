package clients

import (
	"context"
	"database/sql"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

// ClientUpdateTransactor owns the single identity-and-binding transaction.
type ClientUpdateTransactor interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

// ClientUpdateRepository reads and saves through the caller's same transaction.
type ClientUpdateRepository interface {
	GetTx(context.Context, *sql.Tx, string) (GlobalClient, error)
	UpdateTx(context.Context, *sql.Tx, GlobalClient) (GlobalClient, error)
	ListBindingsByClientTx(context.Context, *sql.Tx, string) ([]NodeClientBinding, error)
}

type ClientUpdater struct {
	transactor ClientUpdateTransactor
	repository ClientUpdateRepository
}

func NewClientUpdater(transactor ClientUpdateTransactor, repository ClientUpdateRepository) *ClientUpdater {
	return &ClientUpdater{transactor: transactor, repository: repository}
}

// UpdateClient merges present fields, saves, and reads all bindings before commit.
func (s *ClientUpdater) UpdateClient(ctx context.Context, clientID string, patch ClientPatch) (ClientUpdate, error) {
	if ctx == nil || clientID == "" || strings.TrimSpace(clientID) != clientID {
		return ClientUpdate{}, derrors.New(derrors.CodeInvalid, "client update input is invalid")
	}
	present := false
	for _, value := range []*string{patch.Name, patch.Email, patch.VLESSUUID, patch.HY2Auth} {
		if value == nil {
			continue
		}
		present = true
		if *value == "" || strings.TrimSpace(*value) != *value {
			return ClientUpdate{}, derrors.New(derrors.CodeInvalid, "client identity fields must be nonempty without surrounding whitespace")
		}
	}
	if !present {
		return ClientUpdate{}, derrors.New(derrors.CodeInvalid, "client update requires an identity field")
	}
	if s == nil || s.transactor == nil || s.repository == nil {
		return ClientUpdate{}, derrors.New(derrors.CodeUnavailable, "client updater is unavailable")
	}
	var result ClientUpdate
	err := s.transactor.WithTx(ctx, func(tx *sql.Tx) error {
		current, err := s.repository.GetTx(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if patch.Name != nil {
			current.Name = *patch.Name
		}
		if patch.Email != nil {
			current.Email = *patch.Email
		}
		if patch.VLESSUUID != nil {
			current.VLESSUUID = *patch.VLESSUUID
		}
		if patch.HY2Auth != nil {
			current.HY2Auth = *patch.HY2Auth
		}
		updated, err := s.repository.UpdateTx(ctx, tx, current)
		if err != nil {
			return err
		}
		bindings, err := s.repository.ListBindingsByClientTx(ctx, tx, clientID)
		if err != nil {
			return err
		}
		nodes := make([]string, 0, len(bindings))
		for _, binding := range bindings {
			nodes = append(nodes, binding.NodeID)
		}
		result = ClientUpdate{Client: updated, AffectedNodeIDs: nodes}
		return nil
	})
	if err != nil {
		return ClientUpdate{}, derrors.Wrap(err, derrors.CodeInternal, "client update transaction failed")
	}
	return result, nil
}
