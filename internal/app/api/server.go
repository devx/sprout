package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/observability"
	providerhealth "github.com/opencenter/openCenter-sprout/internal/providers/health"
)

var errUnauthorized = errors.New("unauthorized")

type Verifier interface {
	Verify(ctx context.Context, token string) (auth.Claims, error)
}

type Config struct {
	Verifier          Verifier
	RegistrationToken string
	Metrics           *observability.Metrics
	ProviderHealth    []providerhealth.Report
}

type actorKey struct{}
type requestIDKey struct{}

func NewServer(service *controlplane.Service, cfg Config) http.Handler {
	router := chi.NewRouter()
	metrics := cfg.Metrics
	if metrics == nil {
		metrics = observability.NewMetrics()
	}
	router.Use(observabilityMiddleware(metrics))

	router.Get("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(metrics.RenderPrometheus()))
	})

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		status := "ok"
		code := http.StatusOK
		if providerhealth.AnyUnhealthy(cfg.ProviderHealth) {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}
		writeJSON(w, code, map[string]any{
			"status":    status,
			"version":   "0.1.0",
			"providers": cfg.ProviderHealth,
		})
	})

	router.Post("/v1/agents/registrations", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SiteID       string   `json:"siteId"`
			AgentName    string   `json:"agentName"`
			Version      string   `json:"version"`
			Capabilities []string `json:"capabilities"`
		}
		if !decodeJSON(w, r, &req) {
			return
		}
		item, err := service.RegisterAgent(r.Context(), r.Header.Get("X-Sprout-Registration-Token"), controlplane.RegisterAgentInput{
			SiteID:       req.SiteID,
			AgentName:    req.AgentName,
			Version:      req.Version,
			Capabilities: req.Capabilities,
		}, cfg.RegistrationToken)
		if err != nil {
			writeError(w, http.StatusUnauthorized, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
	})

	router.Group(func(r chi.Router) {
		r.Use(authMiddleware(service, cfg.Verifier))

		r.Get("/v1/sites", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListSites(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/sites", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name   string            `json:"name"`
				Slug   string            `json:"slug"`
				Labels map[string]string `json:"labels"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateSite(r.Context(), actorFromContext(r.Context()), controlplane.CreateSiteInput{
				Name:   req.Name,
				Slug:   req.Slug,
				Labels: req.Labels,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/sites/{siteId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetSite(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/sites/{siteId}/health", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetSiteHealth(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/networks", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListNetworks(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/networks", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				SiteID     string   `json:"siteId"`
				Name       string   `json:"name"`
				CIDR       string   `json:"cidr"`
				Gateway    string   `json:"gateway"`
				DNS        []string `json:"dns"`
				RangeStart string   `json:"rangeStart"`
				RangeEnd   string   `json:"rangeEnd"`
				VLANID     *int     `json:"vlanId"`
				Purpose    string   `json:"purpose"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateNetwork(r.Context(), actorFromContext(r.Context()), controlplane.CreateNetworkInput{
				SiteID:     req.SiteID,
				Name:       req.Name,
				CIDR:       req.CIDR,
				Gateway:    req.Gateway,
				DNS:        req.DNS,
				RangeStart: req.RangeStart,
				RangeEnd:   req.RangeEnd,
				VLANID:     req.VLANID,
				Purpose:    req.Purpose,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/networks/{networkId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetNetwork(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "networkId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/ip-allocations", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListIPAllocations(r.Context(), actorFromContext(r.Context()), controlplane.ListIPAllocationsInput{
				NetworkID: r.URL.Query().Get("networkId"),
				MachineID: r.URL.Query().Get("machineId"),
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/machine-allocations", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				SiteID       string            `json:"siteId"`
				Count        int               `json:"count"`
				Labels       map[string]string `json:"labels"`
				Architecture string            `json:"architecture"`
				MinMemoryMiB int               `json:"minMemoryMiB"`
				MinDiskBytes int64             `json:"minDiskBytes"`
				NetworkID    string            `json:"networkId"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			items, err := service.AllocateMachines(r.Context(), actorFromContext(r.Context()), controlplane.AllocateMachinesInput{
				SiteID:       req.SiteID,
				Count:        req.Count,
				Labels:       req.Labels,
				Architecture: req.Architecture,
				MinMemoryMiB: req.MinMemoryMiB,
				MinDiskBytes: req.MinDiskBytes,
				NetworkID:    req.NetworkID,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})

		r.Get("/v1/agents", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListAgents(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/agents/{agentId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetAgent(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "agentId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})

		r.Get("/v1/artifacts", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListArtifacts(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/artifacts", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Ref      string                     `json:"ref"`
				Name     string                     `json:"name"`
				Backend  string                     `json:"backend"`
				BaseURL  string                     `json:"baseUrl"`
				Bucket   string                     `json:"bucket"`
				Prefix   string                     `json:"prefix"`
				Upstream *provisioning.UpstreamSpec `json:"upstream"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateArtifact(r.Context(), actorFromContext(r.Context()), controlplane.CreateArtifactInput{
				Ref:      req.Ref,
				Name:     req.Name,
				Backend:  provisioning.ArtifactBackend(req.Backend),
				BaseURL:  req.BaseURL,
				Bucket:   req.Bucket,
				Prefix:   req.Prefix,
				Upstream: req.Upstream,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/artifacts/{artifactId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetArtifact(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "artifactId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})

		r.Get("/v1/image-presets", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListImagePresets(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("osFamily"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})

		r.Get("/v1/talos/versions", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListTalosVersions(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})

		r.Get("/v1/talos/extensions", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListTalosExtensions(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("version"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})

		r.Get("/v1/images", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListImages(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/images", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Ref          string `json:"ref"`
				Name         string `json:"name"`
				Architecture string `json:"architecture"`
				OSFamily     string `json:"osFamily"`
				ArtifactRef  string `json:"artifactRef"`
				KernelPath   string `json:"kernelPath"`
				InitrdPath   string `json:"initrdPath"`
				Stage2Path   string `json:"stage2Path"`
				KernelArgs   string `json:"kernelArgs"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateImage(r.Context(), actorFromContext(r.Context()), controlplane.CreateImageInput{
				Ref:          req.Ref,
				Name:         req.Name,
				Architecture: req.Architecture,
				OSFamily:     provisioning.OSFamily(req.OSFamily),
				ArtifactRef:  req.ArtifactRef,
				KernelPath:   req.KernelPath,
				InitrdPath:   req.InitrdPath,
				Stage2Path:   req.Stage2Path,
				KernelArgs:   req.KernelArgs,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/images/{imageId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetImage(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "imageId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})

		r.Get("/v1/profiles", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListProfiles(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/profiles", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Ref                 string `json:"ref"`
				Name                string `json:"name"`
				CloudConfigTemplate string `json:"cloudConfigTemplate"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateProfile(r.Context(), actorFromContext(r.Context()), controlplane.CreateProfileInput{
				Ref:                 req.Ref,
				Name:                req.Name,
				CloudConfigTemplate: req.CloudConfigTemplate,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/profiles/{profileId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetProfile(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "profileId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})

		r.Get("/v1/machines", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListMachines(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/machines", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				SiteID       string              `json:"siteId"`
				Hostname     string              `json:"hostname"`
				SerialNumber string              `json:"serialNumber"`
				AssetTag     string              `json:"assetTag"`
				Architecture string              `json:"architecture"`
				Labels       map[string]string   `json:"labels"`
				Interfaces   []machine.Interface `json:"interfaces"`
				BMC          *machine.BMC        `json:"bmc"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateMachine(r.Context(), actorFromContext(r.Context()), controlplane.CreateMachineInput{
				SiteID:            req.SiteID,
				Hostname:          req.Hostname,
				SerialNumber:      req.SerialNumber,
				AssetTag:          req.AssetTag,
				Architecture:      req.Architecture,
				Labels:            req.Labels,
				Interfaces:        req.Interfaces,
				ReplaceInterfaces: req.Interfaces != nil,
				BMC:               req.BMC,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/machines/{machineId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetMachine(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "machineId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Patch("/v1/machines/{machineId}", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Hostname   string              `json:"hostname"`
				AssetTag   string              `json:"assetTag"`
				Labels     map[string]string   `json:"labels"`
				Interfaces []machine.Interface `json:"interfaces"`
				BMC        *machine.BMC        `json:"bmc"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.UpdateMachine(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "machineId"), controlplane.CreateMachineInput{
				Hostname:          req.Hostname,
				AssetTag:          req.AssetTag,
				Labels:            req.Labels,
				Interfaces:        req.Interfaces,
				ReplaceInterfaces: req.Interfaces != nil,
				BMC:               req.BMC,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})

		r.Post("/v1/machines/{machineId}/actions/commission", workflowHandler(service, workflow.TypeCommission))
		r.Post("/v1/machines/{machineId}/actions/provision", workflowHandler(service, workflow.TypeProvision))
		r.Post("/v1/machines/{machineId}/actions/image", workflowHandler(service, workflow.TypeImage))
		r.Post("/v1/machines/{machineId}/actions/power-on", workflowHandler(service, workflow.TypePowerOn))
		r.Post("/v1/machines/{machineId}/actions/power-off", workflowHandler(service, workflow.TypePowerOff))
		r.Post("/v1/machines/{machineId}/actions/power-cycle", workflowHandler(service, workflow.TypePowerCycle))
		r.Post("/v1/machines/{machineId}/actions/boot-source", workflowHandler(service, workflow.TypeBootSource))
		r.Post("/v1/machines/{machineId}/actions/release", workflowHandler(service, workflow.TypeRelease))

		r.Get("/v1/workflows", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListWorkflows(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("machineId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/workflows/{workflowId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetWorkflowAuthorized(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "workflowId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/workflows/{workflowId}/events", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListWorkflowEvents(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "workflowId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/discoveries", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListDiscoveries(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/discoveries/{discoveryId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetDiscovery(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "discoveryId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Post("/v1/discoveries/{discoveryId}/actions/accept", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.AcceptDiscovery(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "discoveryId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/audit-events", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListAuditEvents(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/day2-actions", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListDay2Actions(r.Context(), actorFromContext(r.Context()))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/action-executions", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListActionExecutions(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("machineId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/action-executions", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				MachineID  string `json:"machineId"`
				Action     string `json:"action"`
				Reason     string `json:"reason"`
				ApprovalID string `json:"approvalId"`
				Command    string `json:"command"`
				ImageRef   string `json:"imageRef"`
				ProfileRef string `json:"profileRef"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.ExecuteAction(r.Context(), actorFromContext(r.Context()), controlplane.ExecuteActionInput{
				MachineID:  req.MachineID,
				Action:     day2.ActionName(req.Action),
				Reason:     req.Reason,
				ApprovalID: req.ApprovalID,
				Command:    req.Command,
				ImageRef:   req.ImageRef,
				ProfileRef: req.ProfileRef,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/action-executions/{executionId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetActionExecution(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "executionId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/action-executions/{executionId}/evidence", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListEvidence(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "executionId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/approvals", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListApprovals(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("machineId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/approvals", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				MachineID string `json:"machineId"`
				Action    string `json:"action"`
				Decision  string `json:"decision"`
				Reason    string `json:"reason"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateApproval(r.Context(), actorFromContext(r.Context()), controlplane.CreateApprovalInput{
				MachineID: req.MachineID,
				Action:    day2.ActionName(req.Action),
				Decision:  approval.Decision(req.Decision),
				Reason:    req.Reason,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/policy-decisions", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListPolicyDecisions(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("machineId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Get("/v1/sync-jobs", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListSyncJobs(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/sync-jobs", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				SiteID      string `json:"siteId"`
				ArtifactRef string `json:"artifactRef"`
				Mode        string `json:"mode"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateSyncJob(r.Context(), actorFromContext(r.Context()), controlplane.CreateSyncJobInput{
				SiteID:      req.SiteID,
				ArtifactRef: req.ArtifactRef,
				Mode:        syncjob.Mode(req.Mode),
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/sync-jobs/{jobId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetSyncJob(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "jobId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Get("/v1/integration-jobs", func(w http.ResponseWriter, r *http.Request) {
			items, err := service.ListIntegrationJobs(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("siteId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"items": items})
		})
		r.Post("/v1/integration-jobs", func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Name      string `json:"name"`
				SiteID    string `json:"siteId"`
				MachineID string `json:"machineId"`
				Kind      string `json:"kind"`
				Provider  string `json:"provider"`
				Endpoint  string `json:"endpoint"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateIntegrationJob(r.Context(), actorFromContext(r.Context()), controlplane.CreateIntegrationJobInput{
				Name:      req.Name,
				SiteID:    req.SiteID,
				MachineID: req.MachineID,
				Kind:      integrationjob.Kind(req.Kind),
				Provider:  integrationjob.Provider(req.Provider),
				Endpoint:  req.Endpoint,
			})
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusCreated, item)
		})
		r.Get("/v1/integration-jobs/{jobId}", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.GetIntegrationJob(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "jobId"))
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusOK, item)
		})
		r.Post("/v1/integration-jobs/{jobId}/actions/run", func(w http.ResponseWriter, r *http.Request) {
			item, err := service.RunIntegrationJob(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "jobId"))
			if item.Kind != "" {
				metrics.RecordIntegrationJobRun(string(item.Kind), string(item.Provider), string(item.Status))
			}
			if err != nil {
				writeControlPlaneError(w, err)
				return
			}
			writeJSON(w, http.StatusAccepted, item)
		})
	})

	return router
}

func authMiddleware(service *controlplane.Service, verifier Verifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if len(header) < len("Bearer ")+1 || header[:7] != "Bearer " {
				writeError(w, http.StatusUnauthorized, errUnauthorized)
				return
			}
			claims, err := verifier.Verify(r.Context(), header[7:])
			if err != nil {
				writeError(w, http.StatusUnauthorized, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), actorKey{}, service.ResolveActor(claims))))
		})
	}
}

func workflowHandler(service *controlplane.Service, kind workflow.Type) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RequestedBy string `json:"requestedBy"`
			Reason      string `json:"reason"`
			ImageRef    string `json:"imageRef"`
			ProfileRef  string `json:"profileRef"`
			NetworkID   string `json:"networkId"`
			BootSource  string `json:"bootSource"`
			MediaURL    string `json:"mediaUrl"`
		}
		if r.ContentLength > 0 {
			if !decodeJSON(w, r, &req) {
				return
			}
		}
		item, err := service.StartWorkflow(r.Context(), actorFromContext(r.Context()), controlplane.StartWorkflowInput{
			MachineID:  chi.URLParam(r, "machineId"),
			Type:       kind,
			Reason:     req.Reason,
			ImageRef:   req.ImageRef,
			ProfileRef: req.ProfileRef,
			NetworkID:  req.NetworkID,
			BootSource: machine.BootSource(req.BootSource),
			MediaURL:   req.MediaURL,
		})
		if err != nil {
			writeControlPlaneError(w, err)
			return
		}
		writeJSON(w, http.StatusAccepted, item)
	}
}

func actorFromContext(ctx context.Context) controlplane.Actor {
	value, _ := ctx.Value(actorKey{}).(controlplane.Actor)
	return value
}

func requestIDFromContext(ctx context.Context) string {
	value, _ := ctx.Value(requestIDKey{}).(string)
	return value
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}
	return true
}

func writeControlPlaneError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, controlplane.ErrForbidden):
		writeError(w, http.StatusForbidden, err)
	default:
		writeError(w, http.StatusBadRequest, err)
	}
}

func writeError(w http.ResponseWriter, code int, err error) {
	writeJSON(w, code, map[string]string{
		"code":    http.StatusText(code),
		"message": err.Error(),
	})
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func observabilityMiddleware(metrics *observability.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestID := uuid.NewString()
			ctx := context.WithValue(r.Context(), requestIDKey{}, requestID)
			w.Header().Set("X-Request-Id", requestID)

			recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			startedAt := time.Now()
			next.ServeHTTP(recorder, r.WithContext(ctx))

			pattern := r.URL.Path
			if routeContext := chi.RouteContext(ctx); routeContext != nil {
				if routePattern := routeContext.RoutePattern(); routePattern != "" {
					pattern = routePattern
				}
			}
			metrics.RecordHTTPRequest(r.Method, pattern, recorder.status)
			slog.Info("http request completed",
				"request_id", requestIDFromContext(ctx),
				"method", r.Method,
				"path", pattern,
				"status", recorder.status,
				"duration_ms", time.Since(startedAt).Milliseconds(),
			)
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
