package health

type Status string

const (
	StatusHealthy       Status = "healthy"
	StatusNotConfigured Status = "not_configured"
	StatusUnhealthy     Status = "unhealthy"
)

type Report struct {
	Name    string `json:"name"`
	Mode    string `json:"mode"`
	Status  Status `json:"status"`
	Message string `json:"message,omitempty"`
}

func AnyUnhealthy(items []Report) bool {
	for _, item := range items {
		if item.Status == StatusUnhealthy {
			return true
		}
	}
	return false
}
