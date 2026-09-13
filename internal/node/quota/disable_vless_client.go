// Package quota contains Node-local traffic and quota enforcement operations.
package quota

import (
	"context"
	"errors"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray"
)

// VLESSClientBinding identifies one Core user and the exact VLESS inbounds
// from which the caller wants that user removed.
type VLESSClientBinding struct {
	Email       string
	InboundTags []string
}

// DisableVLESSClient removes the bound VLESS user from each explicitly
// supplied inbound, in order. A failed removal stops the operation and leaves
// earlier successful removals in place.
func DisableVLESSClient(ctx context.Context, provider *xray.UserProvider, binding VLESSClientBinding) error {
	if len(binding.InboundTags) == 0 {
		return errors.New("quota: DisableVLESSClient: no inbound targets")
	}

	for _, inboundTag := range binding.InboundTags {
		if err := provider.RemoveVLESSUser(ctx, inboundTag, binding.Email); err != nil {
			return fmt.Errorf("quota: DisableVLESSClient inbound_tag=%q: %w", inboundTag, err)
		}
	}
	return nil
}
