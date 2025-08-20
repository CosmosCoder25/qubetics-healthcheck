package models

// HealthCheckRequest defines the input payload for node health check
type HealthCheckRequest struct {
	RPCEndpoint     string `json:"rpc_endpoint" validate:"required,url"`
	ReferenceRPC    string `json:"reference_rpc" validate:"required,url"`
	LagTolerance    int    `json:"lag_tolerance" validate:"gte=0"`
	CheckSyncStatus bool   `json:"check_sync_status"`
}

// HealthCheckResponse defines the structured output response
type HealthCheckResponse struct {
	CatchingUp      bool   `json:"catching_up"`
	LagTolerance    int    `json:"lag_tolerance"`
	ReferenceHeight int64  `json:"reference_height"`
	TargetHeight    int64  `json:"target_height"`
	Status          string `json:"status"`
	Reason          string `json:"reason,omitempty"`
}
