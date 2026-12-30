package services

// HealthStatus is the payload returned by GET /health.
type HealthStatus struct {
	Status string `json:"status"`
}

// CheckHealth reports that the service is running.
func CheckHealth() HealthStatus {
	return HealthStatus{Status: "ok"}
}
