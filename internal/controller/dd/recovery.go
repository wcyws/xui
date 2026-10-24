package dd

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/wcyws/xui/internal/controller/backup"
	"github.com/wcyws/xui/internal/controller/bootstrap"
	"github.com/wcyws/xui/internal/node/events"
)

// FinalCapture is private Controller material. It records original facts, not
// permission to execute freeze, an installer, bootstrap or restore on restart.
type FinalCapture struct {
	OperationID string                  `json:"operation_id"`
	NodeID      string                  `json:"node_id"`
	EarlyPath   string                  `json:"early_path"`
	Early       ManagementPlan          `json:"early"`
	Attempted   bool                    `json:"freeze_attempted"`
	Receipt     backup.NodeFreezeResult `json:"receipt"`
	PackagePath string                  `json:"package_path,omitempty"`
	Management  *ManagementPlan         `json:"management,omitempty"`
}

func finalCaptureDirectory(directory, id string) (string, error) {
	if _, err := events.RestoreDirectory("unused", id); err != nil {
		return "", err
	}
	return filepath.Join(directory, "node-dd", id), nil
}

// CaptureFinalPackage is the synchronous first execution under a fresh DD
// admission. An exclusive private directory prevents a second freeze using
// the same ID. Ordinary GET and explicit retrieval use different entry points.
func CaptureFinalPackage(ctx context.Context, nodeID, operationID, earlyPath, directory string, options bootstrap.Options, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (out FinalCapture, err error) {
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	early, err := BuildManagementPlan(ctx, nodeID, options, earlyPath, directory, resolver)
	if err != nil {
		return out, err
	}
	if err = os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		return out, err
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return out, errors.New("original final capture already exists; only read or retrieve it")
	}
	out = FinalCapture{OperationID: operationID, NodeID: nodeID, Early: early, EarlyPath: filepath.Join(dir, "early.tar.gz")}
	if err = events.CopyPrivate(ctx, earlyPath, out.EarlyPath, 0600); err != nil {
		return out, err
	}
	if err = events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	_, err = recovery.FreezeNode(ctx, nodeID, operationID, out.EarlyPath, func(receipt backup.NodeFreezeResult) error {
		out.Attempted, out.Receipt = true, receipt
		return events.WriteJSON(filepath.Join(dir, "capture.json"), out)
	})
	if err != nil {
		return out, err
	}
	return retrieveFinalCapture(ctx, out, dir, resolver, recovery)
}

// ReadFinalCapture reads the original private plan. It cannot make any Node
// request or turn a persisted attempt into new execution permission.
func ReadFinalCapture(directory, operationID string) (out FinalCapture, err error) {
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	if err = events.ReadJSON(filepath.Join(dir, "capture.json"), &out); err != nil {
		return out, err
	}
	if out.OperationID != operationID {
		return FinalCapture{}, errors.New("original DD capture association differs")
	}
	return out, nil
}

// RetrieveFinalPackage is for an explicit continuation after a lost response or
// transfer. It only reads the exact CLI receipt and downloads that same original
// archive; it never calls capture/prepare/import or advances installation.
func RetrieveFinalPackage(ctx context.Context, directory, operationID string, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (FinalCapture, error) {
	out, err := ReadFinalCapture(directory, operationID)
	if err != nil {
		return out, err
	}
	if !out.Attempted {
		return out, errors.New("no original freeze attempt to observe")
	}
	dir, err := finalCaptureDirectory(directory, operationID)
	if err != nil {
		return out, err
	}
	return retrieveFinalCapture(ctx, out, dir, resolver, recovery)
}

func retrieveFinalCapture(ctx context.Context, out FinalCapture, dir string, resolver bootstrap.ReleaseResolver, recovery *backup.NodeRecoveryService) (FinalCapture, error) {
	receipt, err := recovery.ReadNodeFreeze(ctx, out.NodeID, out.OperationID, out.Early.PackageSHA256)
	if err != nil {
		return out, err
	}
	out.Receipt = receipt
	if err := events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	if err := receipt.ValidateFrozen(); err != nil {
		return out, err
	}
	if out.PackagePath == "" {
		attempt, err := os.MkdirTemp(dir, ".download-")
		if err != nil {
			return out, err
		}
		// Retain partial transfer originals on failure. An explicit continuation
		// can retrieve the same Node archive into a new private transfer attempt.
		path := filepath.Join(attempt, "node-state.tar.gz")
		if err := recovery.DownloadFrozenNode(ctx, receipt, path); err != nil {
			return out, err
		}
		out.PackagePath = path
	}
	final, err := BuildManagementPlan(ctx, out.NodeID, out.Early.Bootstrap.Options, out.PackagePath, dir, resolver)
	if err != nil {
		return out, err
	}
	if final.PackageSHA256 != receipt.PackageSHA256 || final.Bootstrap.ID != out.Early.Bootstrap.ID || receipt.CutAt == nil || receipt.CoreStoppedAt == nil || !final.Manifest.CutAt.Equal(*receipt.CutAt) || !final.Manifest.CoreStoppedAt.Equal(*receipt.CoreStoppedAt) {
		return out, errors.New("final DD package, cut or exact management source differs")
	}
	out.Management = &final
	if err := events.WriteJSON(filepath.Join(dir, "capture.json"), out); err != nil {
		return out, err
	}
	return out, nil
}
