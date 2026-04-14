package hwtest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/providers/health"
)

type External struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewExternal(baseURL, token string, client *http.Client) *External {
	if client == nil {
		client = http.DefaultClient
	}
	return &External{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		client:  client,
	}
}

func (e *External) RunSuite(ctx context.Context, req Request) (corehwtest.Result, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return corehwtest.Result{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, e.baseURL+"/suites/run", bytes.NewReader(body))
	if err != nil {
		return corehwtest.Result{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if e.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+e.token)
	}
	resp, err := e.client.Do(httpReq)
	if err != nil {
		return corehwtest.Result{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= http.StatusBadRequest {
		return corehwtest.Result{}, fmt.Errorf("external hwtest provider returned %s", resp.Status)
	}
	var result corehwtest.Result
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return corehwtest.Result{}, err
	}
	return result, nil
}

func (e *External) Health() health.Report {
	report := health.Report{Name: "hwtest", Mode: "external", Status: health.StatusHealthy}
	if e.baseURL == "" {
		report.Status = health.StatusUnhealthy
		report.Message = "SPROUT_HWTEST_EXTERNAL_URL is not set"
	}
	return report
}
