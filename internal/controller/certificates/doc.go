// Package certificates owns the PM12 Cloudflare & certificate autonomy
// boundary.
//
// It defines the CloudflareProvider entity persisted by the store/cloudflare
// repository. The provider payload (token/zone) is opaque JSON that the
// repository stores without parsing; this package never imports a Cloudflare
// client or interprets configuration fields.
package certificates
