package clients_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	client "github.com/wcyws/xui/internal/controller/clients"
)

func TestClientDeleterInvalidAndUnavailable(t *testing.T) {
	deleter := client.NewClientDeleter(nil, nil)
	for _, id := range []string{"", " padded"} {
		report, err := deleter.DeleteClient(context.Background(), id)
		if !errors.Is(err, derrors.ErrInvalid) || !reflect.DeepEqual(report, client.DeleteReport{}) {
			t.Fatal("invalid delete input accepted")
		}
	}
	if _, err := deleter.DeleteClient(context.Background(), "target"); !errors.Is(err, derrors.ErrUnavailable) {
		t.Fatal("absent dependencies are not unavailable")
	}
}
