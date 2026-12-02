package deployment

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/drafts"
)

// PushReview describes the exact Core component and target that the administrator confirms.
type PushReview struct {
	NodeID        string          `json:"node_id"`
	CoreType      string          `json:"core_type"`
	TargetVersion string          `json:"target_version"`
	JSON          json.RawMessage `json:"json"`
	Digest        string          `json:"digest,omitempty"`
}

func reviewFrozen(f drafts.FrozenCompilation) (PushReview, error) {
	c := f.Compiled
	review := PushReview{NodeID: c.NodeID, CoreType: c.CoreType, TargetVersion: c.TargetVersion, JSON: c.JSON}
	data, err := json.Marshal(review)
	if err != nil {
		return PushReview{}, err
	}
	sum := sha256.Sum256(data)
	review.Digest = hex.EncodeToString(sum[:])
	return review, nil
}

func (s *Service) ReviewPush(ctx context.Context, nodeID string) (PushReview, error) {
	f, err := s.compiler.CompileFrozen(ctx, nodeID)
	if err != nil {
		return PushReview{}, err
	}
	return reviewFrozen(f)
}

func (s *Service) ConfirmPush(ctx context.Context, nodeID, digest string) (contracttask.Task, error) {
	f, err := s.compiler.CompileFrozen(ctx, nodeID)
	if err != nil {
		return contracttask.Task{}, err
	}
	review, err := reviewFrozen(f)
	if err != nil {
		return contracttask.Task{}, err
	}
	if review.Digest != digest {
		return contracttask.Task{}, derrors.Conflict("配置已变化，请重新核对。", "deployment.ConfirmPush")
	}
	plan, err := s.PrepareFrozenDeployment(ctx, f)
	if err != nil {
		return contracttask.Task{}, err
	}
	return s.enqueuePrepared(ctx, plan)
}
