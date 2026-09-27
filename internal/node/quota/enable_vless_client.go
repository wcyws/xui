package quota

import (
	"context"
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray"
)

// VLESSClientEnableTarget identifies one VLESS user in one running inbound.
// The caller supplies the authentication and statistics identity from that
// inbound's actual configuration.
type VLESSClientEnableTarget struct {
	InboundTag string
	User       xray.VLESSUser
}

// EnableVLESSClient adds each explicitly supplied user in order. A failure
// leaves earlier successful additions in place and stops later targets.
func EnableVLESSClient(ctx context.Context, provider *xray.UserProvider, targets []VLESSClientEnableTarget) error {
	if len(targets) == 0 {
		return errors.New("quota: EnableVLESSClient: no inbound targets")
	}

	for _, target := range targets {
		if err := provider.AddVLESSUser(ctx, target.InboundTag, target.User); err != nil {
			return fmt.Errorf("quota: EnableVLESSClient inbound_tag=%q: %w", target.InboundTag, err)
		}
	}
	return nil
}
