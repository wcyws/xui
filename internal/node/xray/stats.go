package xray

import (
	"context"
	"fmt"

	"github.com/wcyws/xui/internal/node/xray/stats/command"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// RawStat is one raw Xray statistic returned by the Stats API.
type RawStat struct {
	Name  string
	Value int64
}

// StatsProvider queries the Xray Stats API at its explicitly supplied endpoint.
// The endpoint is intentionally owned by the caller; this provider does not
// read Agent configuration or add runtime wiring.
type StatsProvider struct {
	endpoint string
}

// NewStatsProvider returns a production provider for the supplied Xray gRPC
// endpoint.
func NewStatsProvider(endpoint string) *StatsProvider {
	return &StatsProvider{endpoint: endpoint}
}

// QueryStats forwards pattern and reset to Xray and maps its raw response.
// Query failures return no statistics and retain the underlying cause.
func (p *StatsProvider) QueryStats(ctx context.Context, pattern string, reset bool) ([]RawStat, error) {
	conn, err := grpc.DialContext(
		ctx,
		p.endpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		return nil, statsQueryError(p.endpoint, "dial", err)
	}
	defer conn.Close()

	response, err := command.NewStatsServiceClient(conn).QueryStats(
		ctx,
		&command.QueryStatsRequest{Pattern: pattern, Reset_: reset},
	)
	if err != nil {
		return nil, statsQueryError(p.endpoint, "query", err)
	}

	stats := make([]RawStat, len(response.GetStat()))
	for i, stat := range response.GetStat() {
		stats[i] = RawStat{Name: stat.GetName(), Value: stat.GetValue()}
	}
	return stats, nil
}

func statsQueryError(endpoint, phase string, cause error) error {
	return fmt.Errorf(
		"xray stats: module=xray function=QueryStats endpoint=%q phase=%s: %w",
		endpoint,
		phase,
		cause,
	)
}
