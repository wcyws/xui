package sshtransport

import (
	"context"
	"errors"
	"io"
	"os"
	"time"

	"github.com/pkg/sftp"
	domainerrors "github.com/wcyws/xui/internal/contracts/errors"
)

const (
	uploadOperation = "sshtransport.Upload"
	uploadEvent     = "SSH_UPLOAD"

	uploadPhaseConnection   = "connection"
	uploadPhaseCancellation = "cancellation"
	uploadPhaseLocalOpen    = "local_open"
	uploadPhaseLocalClose   = "local_close"
	uploadPhaseSFTPClient   = "sftp_client"
	uploadPhaseRemoteCreate = "remote_create"
	uploadPhaseCopy         = "copy"
	uploadPhaseRemoteClose  = "remote_close"
)

// CodeSSHUpload identifies a failure while uploading one local file over SFTP.
const CodeSSHUpload domainerrors.Code = "SSH_UPLOAD"

// TransferResult describes one upload attempt.
type TransferResult struct {
	Bytes          int64
	Duration       time.Duration
	BytesPerSecond float64
}

// Upload copies localPath to the exact remotePath through the authenticated
// pooled SSH connection for nodeID. The pooled SSH connection remains owned by
// the ConnectionManager; this call owns only its SFTP client and file handles.
func (m *ConnectionManager) Upload(
	ctx context.Context,
	nodeID, localPath, remotePath string,
) (result TransferResult, err error) {
	started := time.Now()
	defer func() {
		if err == nil {
			if cause := uploadContextCause(ctx); cause != nil {
				err = newUploadError(uploadPhaseCancellation, nodeID, cause)
			}
		}
		result.Duration = time.Since(started)
		if result.Bytes > 0 && result.Duration > 0 {
			result.BytesPerSecond = float64(result.Bytes) / result.Duration.Seconds()
		}
	}()

	connection, err := m.GetConnection(ctx, nodeID)
	if err != nil {
		return result, err
	}
	if cause := uploadContextCause(ctx); cause != nil {
		return result, newUploadError(uploadPhaseCancellation, nodeID, cause)
	}
	if connection == nil || connection.client == nil {
		return result, newUploadError(
			uploadPhaseConnection,
			nodeID,
			errors.New("pooled SSH connection is unavailable"),
		)
	}

	local, err := os.Open(localPath)
	if err != nil {
		return result, newUploadError(uploadPhaseLocalOpen, nodeID, err)
	}
	defer func() {
		closeErr := local.Close()
		if err == nil && closeErr != nil {
			err = newUploadError(uploadPhaseLocalClose, nodeID, closeErr)
		}
	}()

	client, err := sftp.NewClient(connection.client)
	if err != nil {
		return result, newUploadError(uploadPhaseSFTPClient, nodeID, err)
	}

	stopCancellation := make(chan struct{})
	cancellationStopped := make(chan struct{})
	go func() {
		defer close(cancellationStopped)
		select {
		case <-ctx.Done():
			_ = client.Close()
		case <-stopCancellation:
		}
	}()
	defer func() {
		close(stopCancellation)
		<-cancellationStopped
		_ = client.Close()
	}()

	remote, err := client.Create(remotePath)
	if err != nil {
		if cause := uploadContextCause(ctx); cause != nil {
			return result, newUploadError(uploadPhaseRemoteCreate, nodeID, cause)
		}
		return result, newUploadError(uploadPhaseRemoteCreate, nodeID, err)
	}

	// The context reader deliberately hides *os.File's optimizations. Select
	// the fixed library's bounded concurrent copy explicitly so each packet
	// does not wait for a separate round trip. Bytes remains bytes read, even
	// when a later write or Close fails.
	result.Bytes, err = remote.ReadFromWithConcurrency(uploadContextReader{ctx: ctx, reader: local}, 32)
	remoteCloseErr := remote.Close()
	if cause := uploadContextCause(ctx); cause != nil {
		return result, newUploadError(uploadPhaseCopy, nodeID, cause)
	}
	if err != nil {
		return result, newUploadError(uploadPhaseCopy, nodeID, err)
	}
	if remoteCloseErr != nil {
		return result, newUploadError(uploadPhaseRemoteClose, nodeID, remoteCloseErr)
	}

	return result, nil
}

type uploadContextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r uploadContextReader) Read(p []byte) (int, error) {
	if cause := uploadContextCause(r.ctx); cause != nil {
		return 0, cause
	}

	n, err := r.reader.Read(p)
	if cause := uploadContextCause(r.ctx); cause != nil {
		return n, cause
	}
	return n, err
}

func uploadContextCause(ctx context.Context) error {
	if ctx == nil || ctx.Err() == nil {
		return nil
	}
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return ctx.Err()
}

type uploadCause struct {
	cause   error
	message string
}

func (c uploadCause) Error() string {
	return c.message
}

func (c uploadCause) Unwrap() error {
	return c.cause
}

func safeUploadCause(cause error) error {
	if cause == nil {
		return nil
	}
	return uploadCause{cause: cause, message: "SSH upload operation failed"}
}

func newUploadError(phase, nodeID string, cause error) *domainerrors.DomainError {
	return &domainerrors.DomainError{
		Code:    CodeSSHUpload,
		Message: "SSH upload failed",
		Op:      uploadOperation,
		Context: []domainerrors.KeyValue{
			{Key: "event", Value: uploadEvent},
			{Key: "phase", Value: phase},
			{Key: "node_id", Value: nodeID},
		},
		Err: safeUploadCause(cause),
	}
}
