package clients_test

import (
	"context"
	"errors"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

func TestClientUpdaterRejectsInvalidPatchAndUnavailableDependencies(t *testing.T) {
	blank := ""
	padded := " padded"
	valid := "valid"
	updater := client.NewClientUpdater(nil, nil)
	for _, patch := range []client.ClientPatch{{}, {Name: &blank}, {HY2Auth: &padded}} {
		_, err := updater.UpdateClient(context.Background(), "client", patch)
		if !errors.Is(err, derrors.ErrInvalid) {
			t.Fatal("invalid identity patch accepted")
		}
	}
	_, err := updater.UpdateClient(context.Background(), "client", client.ClientPatch{Email: &valid})
	if !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatal("missing dependencies not classified unavailable")
	}
}
