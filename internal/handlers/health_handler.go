package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/CosmosCoder25/qubetics-healthcheck/internal/models"
)

// fetch latest block height and sync status from a Tendermint RPC node
func getStatus(rpc string) (int64, bool, error) {
	resp, err := http.Get(fmt.Sprintf("%s/status", rpc))
	if err != nil {
		return 0, false, err
	}
	defer resp.Body.Close()

	var result struct {
		Result struct {
			SyncInfo struct {
				LatestBlockHeight string `json:"latest_block_height"`
				CatchingUp        bool   `json:"catching_up"`
			} `json:"sync_info"`
		} `json:"result"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, false, err
	}

	var height int64
	fmt.Sscanf(result.Result.SyncInfo.LatestBlockHeight, "%d", &height)
	return height, result.Result.SyncInfo.CatchingUp, nil
}

// HealthCheckHandler checks node health and returns structured JSON
func HealthCheckHandler(req models.HealthCheckRequest) models.HealthCheckResponse {
	// Get target node status
	nodeHeight, catchingUp, err := getStatus(req.RPCEndpoint)
	if err != nil {
		return models.HealthCheckResponse{
			CatchingUp:   true,
			LagTolerance: req.LagTolerance,
			Status:       "error",
			Reason:       "Node unreachable",
		}
	}

	// Get reference node status
	refHeight, _, err := getStatus(req.ReferenceRPC)
	if err != nil {
		return models.HealthCheckResponse{
			CatchingUp:   true,
			LagTolerance: req.LagTolerance,
			Status:       "error",
			Reason:       "Reference node unreachable",
		}
	}

	// Default status
	status := "ok"
	reason := ""

	// Compare block heights
	if (refHeight - nodeHeight) > int64(req.LagTolerance) {
		status = "lagging"
		reason = fmt.Sprintf("Node lagging by %d blocks", refHeight-nodeHeight)
	}

	// Check catching up state if requested
	if req.CheckSyncStatus && catchingUp {
		status = "syncing"
		reason = "Node is still syncing"
	}

	return models.HealthCheckResponse{
		CatchingUp:      catchingUp,
		LagTolerance:    req.LagTolerance,
		ReferenceHeight: refHeight,
		TargetHeight:    nodeHeight,
		Status:          status,
		Reason:          reason,
	}
}
