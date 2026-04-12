package observability

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

type Metrics struct {
	mu                 sync.Mutex
	httpRequests       map[string]int
	integrationJobRuns map[string]int
}

func NewMetrics() *Metrics {
	return &Metrics{
		httpRequests:       map[string]int{},
		integrationJobRuns: map[string]int{},
	}
}

func (m *Metrics) RecordHTTPRequest(method, path string, status int) {
	if m == nil {
		return
	}
	key := fmt.Sprintf(`method="%s",path="%s",status="%d"`, method, path, status)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.httpRequests[key]++
}

func (m *Metrics) RecordIntegrationJobRun(kind, provider, status string) {
	if m == nil {
		return
	}
	key := fmt.Sprintf(`kind="%s",provider="%s",status="%s"`, kind, provider, status)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.integrationJobRuns[key]++
}

func (m *Metrics) RenderPrometheus() string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	var builder strings.Builder
	builder.WriteString("# TYPE sprout_http_requests_total counter\n")
	httpKeys := orderedKeys(m.httpRequests)
	for _, key := range httpKeys {
		builder.WriteString(fmt.Sprintf("sprout_http_requests_total{%s} %d\n", key, m.httpRequests[key]))
	}
	builder.WriteString("# TYPE sprout_integration_job_runs_total counter\n")
	runKeys := orderedKeys(m.integrationJobRuns)
	for _, key := range runKeys {
		builder.WriteString(fmt.Sprintf("sprout_integration_job_runs_total{%s} %d\n", key, m.integrationJobRuns[key]))
	}
	return builder.String()
}

func orderedKeys(values map[string]int) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
