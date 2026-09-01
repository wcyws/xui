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
	downloadOperation = "sshtransport.Download"
	downloadEvent     = "SSH_DOWNLOAD"

	downloadPhaseConnection   = "connection"
	downloadPhaseCancellation = "cancellation"
	downloadPhaseSFTPClient   = "sftp_client"
	downloadPhaseRemoteOpen   = "remote_open"
	downloadPhaseLocalOpen    = "local_open"
	downloadPhaseCopy         = "copy"
	downloadPhaseRemoteClose  = "remote_close"
	downloadPhaseLocalClose   = "local_close"
)

// CodeSSHDownload identifies a failure while downloading one remote file over SFTP.
const CodeSSHDownload domainerrors.Code = "SSH_DOWNLOAD"

// Download copies remotePath to the exact localPath through the authenticated
// pooled SSH connection for nodeID. The pooled SSH connection remains owned by
// the ConnectionManager; this call owns only its SFTP client and file handles.
func (m *ConnectionManager) Download(
	ctx context.Context,
	nodeID, remotePath, localPath string,
) (result TransferResult, err error) {
	started := time.Now()
	defer func() {
		if err == nil {
			if cause := downloadContextCause(ctx); cause != nil {
				err = newDownloadError(downloadPhaseCancellation, nodeID, cause)
			}
		}
		result.Duration = time.Since(started)
		if result.Bytes > 0 && result.Duration > 0 {
			result.BytesPerSecond = float64(result.Bytes) / result.Duration.Seconds()
		}
	}()

	connection, err := m.GetConnection(ctx, nodeID)
	if err != nil {
		if cause := downloadContextCause(ctx); cause != nil && errors.Is(err, cause) {
			return result, newDownloadError(downloadPhaseCancellation, nodeID, cause)
		}
		return result, err
	}
	if cause := downloadContextCause(ctx); cause != nil {
		return result, newDownloadError(downloadPhaseCancellation, nodeID, cause)
	}
	if connection == nil || connection.client == nil {
		return result, newDownloadError(
			downloadPhaseConnection,
			nodeID,
			errors.New("pooled SSH connection is unavailable"),
		)
	}

	client, err := sftp.NewClient(connection.client)
	if err != nil {
		return result, newDownloadError(downloadPhaseSFTPClient, nodeID, err)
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

	remote, err := client.Open(remotePath)
	if err != nil {
		if cause := downloadContextCause(ctx); cause != nil {
			return result, newDownloadError(downloadPhaseRemoteOpen, nodeID, cause)
		}
		return result, newDownloadError(downloadPhaseRemoteOpen, nodeID, err)
	}
	defer func() {
		closeErr := remote.Close()
		if err == nil && closeErr != nil {
			err = newDownloadError(downloadPhaseRemoteClose, nodeID, closeErr)
		}
	}()

	if cause := downloadContextCause(ctx); cause != nil {
		return result, newDownloadError(downloadPhaseCancellation, nodeID, cause)
	}

	local, err := os.Create(localPath)
	if err != nil {
		return result, newDownloadError(downloadPhaseLocalOpen, nodeID, err)
	}
	defer func() {
		closeErr := local.Close()
		if err == nil && closeErr != nil {
			err = newDownloadError(downloadPhaseLocalClose, nodeID, closeErr)
		}
	}()

	result.Bytes, err = io.Copy(local, downloadContextReader{ctx: ctx, reader: remote})
	if cause := downloadContextCause(ctx); cause != nil {
		return result, newDownloadError(downloadPhaseCopy, nodeID, cause)
	}
	if err != nil {
		return result, newDownloadError(downloadPhaseCopy, nodeID, err)
	}

	return result, nil
}

type downloadContextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r downloadContextReader) Read(p []byte) (int, error) {
	if cause := downloadContextCause(r.ctx); cause != nil {
		return 0, cause
	}

	n, err := r.reader.Read(p)
	if cause := downloadContextCause(r.ctx); cause != nil {
		return n, cause
	}
	return n, err
}

func downloadContextCause(ctx context.Context) error {
	if ctx == nil || ctx.Err() == nil {
		return nil
	}
	if cause := context.Cause(ctx); cause != nil {
		return cause
	}
	return ctx.Err()
}

type downloadCause struct {
	cause   error
	message string
}

func (c downloadCause) Error() string {
	return c.message
}

func (c downloadCause) Unwrap() error {
	return c.cause
}

func safeDownloadCause(cause error) error {
	if cause == nil {
		return nil
	}
	return downloadCause{cause: cause, message: "SSH download operation failed"}
}

func newDownloadError(phase, nodeID string, cause error) *domainerrors.DomainError {
	return &domainerrors.DomainError{
		Code:    CodeSSHDownload,
		Message: "SSH download failed",
		Op:      downloadOperation,
		Context: []domainerrors.KeyValue{
			{Key: "event", Value: downloadEvent},
			{Key: "phase", Value: phase},
			{Key: "node_id", Value: nodeID},
		},
		Err: safeDownloadCause(cause),
	}
}
