package services

import (
	"encoding/json"
	"net/http"
	"time"
)

type HealthStatus struct {
	Status string `json:"status"`
	Height string `json:"latest_block_height,omitempty"`
}

// CheckNodeHealth calls Tendermint RPC /status to verify health
func CheckNodeHealth(nodeURL string) (*HealthStatus, error) {
	client := http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(nodeURL + "/status")
	if err != nil {
		return &HealthStatus{Status: "unreachable"}, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return &HealthStatus{Status: "invalid response"}, err
	}

	// Extract latest block height (if available)
	syncInfo := result["result"].(map[string]interface{})["sync_info"].(map[string]interface{})
	height := syncInfo["latest_block_height"].(string)

	return &HealthStatus{Status: "ok", Height: height}, nil
}
