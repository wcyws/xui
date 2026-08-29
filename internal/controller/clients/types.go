// Package clients owns the PM04 global client persistence entity.
package clients

import "time"

// GlobalClient is the caller-owned global client identity persisted by the
// Controller. Protocol credentials and the Xray statistics identity are
// intentionally separate from the display fields and stable client ID.
type GlobalClient struct {
	ID                   string
	Name                 string
	Email                string
	VLESSUUID            string
	HY2Auth              string
	XrayUserStatIdentity string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
