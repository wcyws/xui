package sshtransport

import (
	"context"
	"testing"
)

func TestConnectionManagerUploadPublicSeam(t *testing.T) {
	manager := NewConnectionManager(nil, nil, nil, 0)

	_, _ = manager.Upload(context.Background(), "node-upload-red", "local", "remote")
}
