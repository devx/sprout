package evidence

import "time"

type Record struct {
	ID          string    `json:"id"`
	ExecutionID string    `json:"executionId"`
	URI         string    `json:"uri"`
	Kind        string    `json:"kind"`
	CreatedAt   time.Time `json:"createdAt"`
}
