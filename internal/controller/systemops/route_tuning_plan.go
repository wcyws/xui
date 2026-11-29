package systemops

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	derrors "github.com/wcyws/xui/internal/contracts/errors"
	domainnodes "github.com/wcyws/xui/internal/controller/nodes"
)

const RouteTuningPersistencePath = "/etc/sysctl.d/99-xui-route-tuning.conf"

const (
	routeQdisc      = "net.core.default_qdisc"
	routeCongestion = "net.ipv4.tcp_congestion_control"
	routeWmem       = "net.ipv4.tcp_wmem"
	routeRmem       = "net.ipv4.tcp_rmem"
	routeWmemMax    = "net.core.wmem_max"
	routeRmemMax    = "net.core.rmem_max"
	routeLowat      = "net.ipv4.tcp_notsent_lowat"
	routeMTU        = "net.ipv4.tcp_mtu_probing"
	routeIdle       = "net.ipv4.tcp_slow_start_after_idle"
)

var routeTuningKeys = [...]string{routeQdisc, routeCongestion, routeWmem, routeRmem, routeWmemMax, routeRmemMax, routeLowat, routeMTU, routeIdle}

type RouteTuningWindow struct {
	Kind  string `json:"kind"`
	Bytes int64  `json:"bytes,omitempty"`
}

type RouteTuningHop struct {
	RTTMillis   float64  `json:"rtt_ms"`
	LossPercent *float64 `json:"loss_percent"`
}

type RouteTuningNode struct {
	NodeID     string  `json:"node_id"`
	PortMbps   float64 `json:"port_mbps"`
	MemoryMiB  int64   `json:"memory_mib"`
	Congestion string  `json:"congestion"`
}

type RouteTuningInput struct {
	Mode       string            `json:"mode"`
	ClientMbps float64           `json:"client_mbps"`
	Window     RouteTuningWindow `json:"client_window"`
	FirstHop   RouteTuningHop    `json:"first_hop"`
	SecondHop  *RouteTuningHop   `json:"second_hop,omitempty"`
	Relay      *RouteTuningNode  `json:"relay,omitempty"`
	Server     RouteTuningNode   `json:"server"`
}

type RouteTuningLink struct {
	Direction       string   `json:"direction"`
	Mbps            float64  `json:"mbps"`
	BandwidthLimits []string `json:"bandwidth_limits"`
	RTTMillis       float64  `json:"rtt_ms"`
	LossPercent     float64  `json:"loss_percent"`
	BDPBytes        int64    `json:"bdp_bytes"`
}

type RouteTuningBuffer struct {
	Link     string `json:"link"`
	BDPBytes int64  `json:"bdp_bytes"`
	MaxBytes int64  `json:"max_bytes"`
	Limit    string `json:"limit"`
}

type RouteTuningTarget struct {
	NodeID   string             `json:"node_id"`
	Alias    string             `json:"alias"`
	Address  string             `json:"address"`
	Role     string             `json:"role"`
	Send     *RouteTuningBuffer `json:"send"`
	Receive  *RouteTuningBuffer `json:"receive"`
	Settings map[string]string  `json:"settings"`
}

type RouteTuningPlan struct {
	ID              string              `json:"preview_id"`
	Mode            string              `json:"mode"`
	Window          RouteTuningWindow   `json:"client_window"`
	WindowMaxMbps   *float64            `json:"window_max_mbps"`
	Links           []RouteTuningLink   `json:"links"`
	Targets         []RouteTuningTarget `json:"targets"`
	PersistencePath string              `json:"persistence_path"`
}

type routePlan struct {
	RouteTuningPlan
	nodes map[string]domainnodes.Node
}

func (s *NetworkTuningService) PreviewRouteTuning(ctx context.Context, input RouteTuningInput) (RouteTuningPlan, error) {
	plan, err := s.routeTuningPlan(ctx, input)
	return plan.RouteTuningPlan, err
}

func (s *NetworkTuningService) routeTuningPlan(ctx context.Context, input RouteTuningInput) (routePlan, error) {
	if s == nil || s.nodes == nil {
		return routePlan{}, derrors.New(derrors.CodeUnavailable, "route tuning is unavailable")
	}
	if !validRouteMbps(input.ClientMbps) || !input.Window.valid() || !input.FirstHop.valid() || !input.Server.valid() {
		return routePlan{}, invalidRoute("complete the client, first link and server inputs")
	}
	switch input.Mode {
	case "direct":
		if input.Relay != nil || input.SecondHop != nil {
			return routePlan{}, invalidRoute("a direct route has only one link and one server")
		}
	case "proxy", "dnat":
		if input.Relay == nil || !input.Relay.valid() || input.Relay.NodeID == input.Server.NodeID || input.SecondHop == nil || !input.SecondHop.valid() {
			return routePlan{}, invalidRoute("a forwarded route requires two links and two distinct saved nodes")
		}
	default:
		return routePlan{}, invalidRoute("select direct, program forwarding or DNAT")
	}

	server, err := s.nodes.Get(ctx, input.Server.NodeID)
	if err != nil {
		return routePlan{}, err
	}
	nodes := map[string]domainnodes.Node{server.ID: server}
	plan := RouteTuningPlan{Mode: input.Mode, Window: input.Window, PersistencePath: RouteTuningPersistencePath}
	first := routeLink("client_to_server", input.FirstHop, routeRate{"client", input.ClientMbps}, routeRate{"server", input.Server.PortMbps})
	clientLink := first
	if input.Relay == nil {
		plan.Links = []RouteTuningLink{first}
		plan.Targets = []RouteTuningTarget{routeTarget(server, "server", input.Server, first, first)}
	} else {
		relay, err := s.nodes.Get(ctx, input.Relay.NodeID)
		if err != nil {
			return routePlan{}, err
		}
		if domainnodes.NodeEndpoint(relay) == domainnodes.NodeEndpoint(server) {
			return routePlan{}, invalidRoute("中转机和落地机必须使用不同的 SSH 端点")
		}
		nodes[relay.ID] = relay
		c, r, t := routeRate{"client", input.ClientMbps}, routeRate{"relay", input.Relay.PortMbps}, routeRate{"server", input.Server.PortMbps}
		first = routeLink("client_to_relay", input.FirstHop, c, r)
		second := routeLink("relay_to_server", *input.SecondHop, r, t)
		clientLink = first
		plan.Links = []RouteTuningLink{first, second}
		if input.Mode == "proxy" {
			plan.Targets = []RouteTuningTarget{routeTarget(relay, "relay", *input.Relay, first, second), routeTarget(server, "server", input.Server, second, second)}
		} else {
			loss := 100 * (1 - (1-first.LossPercent/100)*(1-second.LossPercent/100))
			combined := RouteTuningHop{RTTMillis: first.RTTMillis + second.RTTMillis, LossPercent: &loss}
			clientLink = routeLink("end_to_end", combined, c, r, t)
			plan.Links = append(plan.Links, clientLink)
			plan.Targets = []RouteTuningTarget{routeTarget(relay, "relay", *input.Relay, RouteTuningLink{}, RouteTuningLink{}), routeTarget(server, "server", input.Server, clientLink, clientLink)}
		}
	}
	for _, link := range plan.Links {
		if link.BDPBytes < 0 {
			return routePlan{}, invalidRoute("link BDP is outside the supported numeric range")
		}
	}
	if input.Window.Kind == "exact" {
		rate := float64(input.Window.Bytes) / (125 * clientLink.RTTMillis)
		if math.IsInf(rate, 0) {
			return routePlan{}, invalidRoute("receive window and RTT are outside the supported numeric range")
		}
		plan.WindowMaxMbps = &rate
	}
	// A deterministic review identifier detects changed inputs or persisted targets.
	// It carries no execution authority and requires no stored preview or SSH read.
	plan.ID, err = routeReviewID(struct {
		Input RouteTuningInput
		Nodes map[string]domainnodes.Node
		Plan  RouteTuningPlan
	}{input, nodes, plan})
	return routePlan{RouteTuningPlan: plan, nodes: nodes}, err
}

func routeReviewID(value any) (string, error) {
	raw, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(raw)
	return hex.EncodeToString(digest[:]), nil
}

func invalidRoute(message string) error { return derrors.New(derrors.CodeInvalid, message) }

const maxRouteInteger = 1<<53 - 1

func validRouteMbps(x float64) bool { return x > 0 && !math.IsInf(x, 0) }

func (w RouteTuningWindow) valid() bool {
	switch w.Kind {
	case "exact":
		return w.Bytes > 0 && w.Bytes <= maxRouteInteger
	case "small", "large", "unlimited", "unknown":
		return w.Bytes == 0
	}
	return false
}

func (h RouteTuningHop) valid() bool {
	return h.RTTMillis > 0 && !math.IsInf(h.RTTMillis, 0) && h.LossPercent != nil && *h.LossPercent >= 0 && *h.LossPercent <= 100
}

func (n RouteTuningNode) valid() bool {
	return n.NodeID != "" && validRouteMbps(n.PortMbps) && n.MemoryMiB >= 128 && n.MemoryMiB <= maxRouteInteger && (n.Congestion == "bbr" || n.Congestion == "cubic")
}

type routeRate struct {
	source string
	mbps   float64
}

func routeLink(direction string, hop RouteTuningHop, rates ...routeRate) RouteTuningLink {
	link := RouteTuningLink{Direction: direction, RTTMillis: hop.RTTMillis, LossPercent: *hop.LossPercent, Mbps: rates[0].mbps}
	for _, rate := range rates[1:] {
		link.Mbps = min(link.Mbps, rate.mbps)
	}
	for _, rate := range rates {
		if rate.mbps == link.Mbps {
			link.BandwidthLimits = append(link.BandwidthLimits, rate.source)
		}
	}
	link.BDPBytes = routeBDP(link.Mbps, link.RTTMillis)
	return link
}

func routeTarget(node domainnodes.Node, role string, input RouteTuningNode, send, receive RouteTuningLink) RouteTuningTarget {
	target := RouteTuningTarget{NodeID: node.ID, Alias: node.Alias, Address: domainnodes.NodeEndpoint(node), Role: role}
	if send.Direction == "" {
		return target
	}
	sendMax := routeBufferMax(send, input.MemoryMiB)
	recvMax := routeBufferMax(receive, input.MemoryMiB)
	target.Send, target.Receive = &sendMax, &recvMax
	target.Settings = map[string]string{
		routeQdisc: "fq", routeCongestion: input.Congestion,
		routeWmem: fmt.Sprintf("4096 16384 %d", sendMax.MaxBytes), routeRmem: fmt.Sprintf("4096 131072 %d", recvMax.MaxBytes),
		routeWmemMax: strconv.FormatInt(sendMax.MaxBytes, 10), routeRmemMax: strconv.FormatInt(recvMax.MaxBytes, 10),
		routeLowat: "131072", routeMTU: "1", routeIdle: "0",
	}
	return target
}
