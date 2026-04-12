package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
)

var errUnauthorized = errors.New("unauthorized")

type Verifier interface {
	Verify(ctx context.Context, token string) (auth.Claims, error)
}

type Config struct {
	Verifier          Verifier
	RegistrationToken string
}

type actorKey struct{}

func NewServer(service *controlplane.Service, cfg Config) http.Handler {
	router := chi.NewRouter()

	router.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{
			"status":  "ok",
			"version": "0.1.0",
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
				Ref     string `json:"ref"`
				Name    string `json:"name"`
				Backend string `json:"backend"`
				BaseURL string `json:"baseUrl"`
				Bucket  string `json:"bucket"`
				Prefix  string `json:"prefix"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateArtifact(r.Context(), actorFromContext(r.Context()), controlplane.CreateArtifactInput{
				Ref:     req.Ref,
				Name:    req.Name,
				Backend: provisioning.ArtifactBackend(req.Backend),
				BaseURL: req.BaseURL,
				Bucket:  req.Bucket,
				Prefix:  req.Prefix,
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
				ArtifactRef  string `json:"artifactRef"`
				KernelPath   string `json:"kernelPath"`
				InitrdPath   string `json:"initrdPath"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateImage(r.Context(), actorFromContext(r.Context()), controlplane.CreateImageInput{
				Ref:          req.Ref,
				Name:         req.Name,
				Architecture: req.Architecture,
				ArtifactRef:  req.ArtifactRef,
				KernelPath:   req.KernelPath,
				InitrdPath:   req.InitrdPath,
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
				SiteID       string            `json:"siteId"`
				Hostname     string            `json:"hostname"`
				SerialNumber string            `json:"serialNumber"`
				AssetTag     string            `json:"assetTag"`
				Architecture string            `json:"architecture"`
				Labels       map[string]string `json:"labels"`
				BMC          *machine.BMC      `json:"bmc"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.CreateMachine(r.Context(), actorFromContext(r.Context()), controlplane.CreateMachineInput{
				SiteID:       req.SiteID,
				Hostname:     req.Hostname,
				SerialNumber: req.SerialNumber,
				AssetTag:     req.AssetTag,
				Architecture: req.Architecture,
				Labels:       req.Labels,
				BMC:          req.BMC,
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
				Hostname string            `json:"hostname"`
				AssetTag string            `json:"assetTag"`
				Labels   map[string]string `json:"labels"`
				BMC      *machine.BMC      `json:"bmc"`
			}
			if !decodeJSON(w, r, &req) {
				return
			}
			item, err := service.UpdateMachine(r.Context(), actorFromContext(r.Context()), chi.URLParam(r, "machineId"), controlplane.CreateMachineInput{
				Hostname: req.Hostname,
				AssetTag: req.AssetTag,
				Labels:   req.Labels,
				BMC:      req.BMC,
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
			item, err := service.GetWorkflow(r.Context(), chi.URLParam(r, "workflowId"))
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
