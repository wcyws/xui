package clients

import (
	"context"
	"database/sql"
	"strings"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
)

type ClientDeleteTransactor interface {
	WithTx(context.Context, func(*sql.Tx) error) error
}

type ClientDeleteRepository interface {
	ListBindingsByClientTx(context.Context, *sql.Tx, string) ([]NodeClientBinding, error)
	DeleteTx(context.Context, *sql.Tx, string) error
}

type ClientDeleter struct {
	transactor ClientDeleteTransactor
	repository ClientDeleteRepository
}

func NewClientDeleter(transactor ClientDeleteTransactor, repository ClientDeleteRepository) *ClientDeleter {
	return &ClientDeleter{transactor: transactor, repository: repository}
}

// DeleteClient captures the full binding scope and deletes in one transaction.
// No report leaves this service until the owner has successfully committed.
func (s *ClientDeleter) DeleteClient(ctx context.Context, clientID string) (DeleteReport, error) {
	if ctx == nil || clientID == "" || strings.TrimSpace(clientID) != clientID {
		return DeleteReport{}, derrors.New(derrors.CodeInvalid, "client delete input is invalid")
	}
	if s == nil || s.transactor == nil || s.repository == nil {
		return DeleteReport{}, derrors.New(derrors.CodeUnavailable, "client deleter is unavailable")
	}
	var report DeleteReport
	err := s.transactor.WithTx(ctx, func(tx *sql.Tx) error {
		bindings, err := s.repository.ListBindingsByClientTx(ctx, tx, clientID)
		if err != nil {
			return err
		}
		if err := s.repository.DeleteTx(ctx, tx, clientID); err != nil {
			return err
		}
		nodes := make([]string, 0, len(bindings))
		for _, binding := range bindings {
			nodes = append(nodes, binding.NodeID)
		}
		report = DeleteReport{ClientID: clientID, AffectedNodeIDs: nodes}
		return nil
	})
	if err != nil {
		return DeleteReport{}, derrors.Wrap(err, derrors.CodeInternal, "client delete transaction failed")
	}
	return report, nil
}
