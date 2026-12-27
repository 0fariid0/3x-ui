package xray

import (
	"context"
	"fmt"
	statsService "github.com/xtls/xray-core/app/stats/command"
	"google.golang.org/grpc"
	"time"
)

// WaitForStats verifies the local control channel without consuming counters.
func (p *Process) WaitForStats(timeout time.Duration) error {
	port := p.GetAPIPort()
	if port <= 0 {
		return nil
	}
	var api XrayAPI
	if err := api.Init(port); err != nil {
		return err
	}
	defer api.Close()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := (*api.StatsServiceClient).QueryStats(ctx, &statsService.QueryStatsRequest{Pattern: "__fara_readiness__"}, grpc.WaitForReady(true))
	if err != nil {
		return fmt.Errorf("Xray stats API not ready on port %d: %w", port, err)
	}
	return nil
}
