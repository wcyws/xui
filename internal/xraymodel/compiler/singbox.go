package compiler

import (
	"encoding/json"
	"net"
	"strconv"
	"strings"

	derr "github.com/wcyws/xui/internal/contracts/errors"
	"github.com/wcyws/xui/internal/xraymodel"
	"github.com/wcyws/xui/internal/xraymodel/ir"
	"github.com/wcyws/xui/internal/xraymodel/security"
	"github.com/wcyws/xui/internal/xraymodel/transport"
)

const (
	SingBoxCoreType = "sing-box"
	// SingBoxTargetVersion is the original default and management version.
	SingBoxTargetVersion = "1.14.4"
	singBoxOperation     = "compiler.CompileSingBox"
)

// CompileSingBox renders the ordinary VLESS RAW, WebSocket or gRPC
// (each with None or TLS), Hysteria2/TLS and direct arms of a BuildNodeIR result.
// The Draft caller qualifies the target version and checks the saved arms
// before building the IR, including settings the shared model could discard.
func CompileSingBox(node xraymodel.NodeIR, identities []ClientStatIdentity, targetVersion, apiAddress string) (CompiledNode, error) {
	if len(node.Inbounds) != 1 || len(node.Outbounds) != 1 {
		return CompiledNode{}, derr.Invalid("sing-box requires one inbound and one outbound", singBoxOperation)
	}
	in, out := node.Inbounds[0], node.Outbounds[0]
	hy2 := in.Protocol == ir.ProtocolHysteria2
	nativeType := "vless"
	if hy2 {
		nativeType = "hysteria2"
	}
	if in.Decryption != "" && in.Decryption != "none" {
		return CompiledNode{}, singBoxInboundField(in.ID, "protocol_config.decryption", "VLESS encryption is unsupported for sing-box")
	}
	if len(in.Clients) == 0 {
		if hy2 {
			return CompiledNode{}, singBoxInboundField(in.ID, "clients", "sing-box requires an enabled Hysteria2 binding")
		}
		return CompiledNode{}, singBoxInboundField(in.ID, "clients", "sing-box requires an enabled VLESS binding")
	}
	host, port, err := parseLocalAPIAddress(apiAddress)
	if err != nil {
		return CompiledNode{}, derr.Invalid("sing-box requires an explicit loopback host:port (core.api_address)", singBoxOperation,
			"path", "core.api_address").WithWrap(err)
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))

	names, err := indexClientStatIdentities(identities)
	if err != nil {
		return CompiledNode{}, err
	}
	nodeID := node.Resolved.NodeID
	trace := TraceMap{
		"node":     {nodeID: {""}},
		"inbound":  {in.ID: {"/inbounds/0"}},
		"outbound": {out.ID: {"/outbounds/0"}},
		"client":   {},
	}
	users := make([]any, 0, len(in.Clients))
	clientIDs := make([]string, 0, len(in.Clients))
	clientIdentities := make([]ClientIdentity, 0, len(in.Clients))
	uuidSet := make(map[string]struct{}, len(in.Clients))
	for i, client := range in.Clients {
		if client.Flow != "" {
			return CompiledNode{}, singBoxInboundField(in.ID, "protocol_config.flow", "VLESS flow is unsupported for sing-box")
		}
		name := names[client.ID]
		if name == "" {
			return CompiledNode{}, singBoxInboundField(in.ID, "clients", "client statistics identity is missing")
		}
		if hy2 {
			// BuildNodeIR projects the original, separately managed HY2Auth.
			users = append(users, map[string]any{"name": name, "password": client.Hysteria2Auth})
		} else {
			// sing-box authenticates by the parsed UUID, so two spellings of the
			// same UUID must not select different stable Client IDs.
			uuid := strings.ToLower(client.UUID)
			if _, exists := uuidSet[uuid]; exists {
				return CompiledNode{}, singBoxInboundField(in.ID, "clients", "VLESS UUID is shared by multiple bindings")
			}
			uuidSet[uuid] = struct{}{}
			users = append(users, map[string]any{"name": name, "uuid": client.UUID})
		}
		clientIDs = append(clientIDs, client.ID)
		// CoreEmail is the existing preview field for the emitted user name.
		clientIdentities = append(clientIdentities, ClientIdentity{ClientID: client.ID, CoreEmail: name})
		trace["client"][client.ID] = []string{"/inbounds/0/users/" + strconv.Itoa(i)}
	}

	nativeInbound := map[string]any{
		"type": nativeType, "tag": in.Tag, "listen": in.Listen,
		"listen_port": json.Number(strconv.Itoa(in.Port)), "users": users,
	}
	switch in.Transport.Kind {
	case transport.KindWS:
		nativeInbound["transport"] = map[string]any{"type": "ws", "path": in.Transport.WS.Path}
	case transport.KindGRPC:
		nativeInbound["transport"] = map[string]any{"type": "grpc", "service_name": in.Transport.GRPC.ServiceName}
	}
	if hy2 {
		// The shared Hysteria zero/default timeout is 60 seconds, whereas
		// the pinned sing-box default is 5 minutes. The Draft guard accepts
		// only the ordinary 0/60 values.
		nativeInbound["udp_timeout"] = "60s"
	}
	if in.Security.Kind == security.KindTLS {
		cert := in.Security.TLS.Certificates[0] // The Draft guard requires one fixed TLS pair.
		nativeInbound["tls"] = map[string]any{"enabled": true, "certificate_path": cert.CertificateFile, "key_path": cert.KeyFile}
	}
	direct := map[string]any{"type": "direct", "tag": out.Tag}
	if source := out.SendThrough; source != "" {
		// The Draft guard requires a concrete, unzoned, non-mapped IP.
		// Keep its original spelling and leave the other family unset.
		if net.ParseIP(source).To4() != nil {
			direct["inet4_bind_address"] = source
		} else {
			direct["inet6_bind_address"] = source
		}
	}
	config := map[string]any{
		"inbounds":  []any{nativeInbound},
		"outbounds": []any{direct},
		"route":     map[string]any{"final": out.Tag},
		"experimental": map[string]any{
			"clash_api": map[string]any{"external_controller": address},
		},
	}
	if strategy := out.Freedom.DomainStrategy; strategy != "" {
		// The explicit resolver must reference a registered DNS server. Use
		// the same local transport as the Core's implicit default, not a new
		// DNS service; leave the unset configuration byte-for-byte unchanged.
		config["dns"] = map[string]any{"servers": []any{map[string]any{"type": "local", "tag": "local"}}}
		direct["domain_resolver"] = map[string]any{"server": "local", "strategy": strategy}
	}
	jsonBytes, err := RenderCanonicalJSON(config)
	if err != nil {
		return CompiledNode{}, derr.New(derr.CodeInternal, "sing-box config rendering failed").WithOp(singBoxOperation).WithWrap(err)
	}
	return CompiledNode{
		NodeID:             nodeID,
		CoreType:           SingBoxCoreType,
		TargetVersion:      targetVersion,
		APIAddress:         address,
		Config:             config,
		JSON:               jsonBytes,
		ClientIdentities:   clientIdentities,
		InboundBindings:    []InboundBinding{{InboundID: in.ID, Tag: in.Tag, Protocol: nativeType, ClientIDs: clientIDs}},
		OutboundIdentities: []OutboundIdentity{{OutboundID: out.ID, Tag: out.Tag, Protocol: "direct"}},
		Warnings:           cloneWarnings(node.Warnings),
		Validation:         cloneValidationReport(node.Validation),
		Trace:              trace,
	}, nil
}

func singBoxInboundField(id, field, message string) error {
	path := "inbounds[0]." + field
	return derr.Invalid(message+" ("+path+")", singBoxOperation,
		"path", path, "object_type", "inbound", "object_id", id)
}
