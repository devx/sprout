package controlplane

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/modules/integrations"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
)

func (s *Service) CreateIntegrationJob(ctx context.Context, actor Actor, input CreateIntegrationJobInput) (integrationjob.Job, error) {
	if err := s.requireSitePermission(actor, input.SiteID, auth.PermissionOperate); err != nil {
		return integrationjob.Job{}, err
	}
	if err := s.validateIntegrationJobInput(ctx, input); err != nil {
		return integrationjob.Job{}, err
	}

	now := time.Now().UTC()
	item := integrationjob.Job{
		ID:        uuid.NewString(),
		Name:      input.Name,
		SiteID:    input.SiteID,
		MachineID: input.MachineID,
		Kind:      input.Kind,
		Provider:  input.Provider,
		Endpoint:  input.Endpoint,
		Status:    integrationjob.StatusReady,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateIntegrationJob(ctx, item); err != nil {
		return integrationjob.Job{}, err
	}

	s.writeAudit(ctx, actor, "integration-job", item.ID, "integration-job.created", "succeeded", map[string]string{
		"siteId":   item.SiteID,
		"kind":     string(item.Kind),
		"provider": string(item.Provider),
	})
	return item, nil
}

func (s *Service) ListIntegrationJobs(ctx context.Context, actor Actor, siteID string) ([]integrationjob.Job, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListIntegrationJobs(ctx, siteID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListIntegrationJobs(ctx, "")
}

func (s *Service) GetIntegrationJob(ctx context.Context, actor Actor, id string) (integrationjob.Job, error) {
	item, err := s.repo.GetIntegrationJob(ctx, id)
	if err != nil {
		return integrationjob.Job{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return integrationjob.Job{}, err
	}
	return item, nil
}

func (s *Service) RunIntegrationJob(ctx context.Context, actor Actor, id string) (integrationjob.Job, error) {
	item, err := s.repo.GetIntegrationJob(ctx, id)
	if err != nil {
		return integrationjob.Job{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionOperate); err != nil {
		return integrationjob.Job{}, err
	}

	startedAt := time.Now().UTC()
	item.Status = integrationjob.StatusRunning
	item.LastRunAt = &startedAt
	item.UpdatedAt = startedAt
	if err := s.repo.UpdateIntegrationJob(ctx, item); err != nil {
		return integrationjob.Job{}, err
	}

	resultSummary, runErr := s.executeIntegrationJob(ctx, item)
	finishedAt := time.Now().UTC()
	item.ResultSummary = resultSummary
	item.UpdatedAt = finishedAt
	if runErr != nil {
		item.Status = integrationjob.StatusFailed
		if item.ResultSummary == "" {
			item.ResultSummary = runErr.Error()
		}
	} else {
		item.Status = integrationjob.StatusSucceeded
	}
	if err := s.repo.UpdateIntegrationJob(ctx, item); err != nil {
		return integrationjob.Job{}, err
	}

	outcome := "succeeded"
	if runErr != nil {
		outcome = "failed"
	}
	s.writeAudit(ctx, actor, "integration-job", item.ID, "integration-job.run", outcome, map[string]string{
		"siteId":        item.SiteID,
		"kind":          string(item.Kind),
		"provider":      string(item.Provider),
		"resultSummary": item.ResultSummary,
	})
	return item, runErr
}

func (s *Service) validateIntegrationJobInput(ctx context.Context, input CreateIntegrationJobInput) error {
	if input.Name == "" {
		return fmt.Errorf("integration job name is required")
	}
	if input.SiteID == "" {
		return fmt.Errorf("site id is required")
	}
	if input.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if _, err := s.repo.GetSite(ctx, input.SiteID); err != nil {
		return err
	}
	if input.MachineID != "" {
		item, err := s.repo.GetMachine(ctx, input.MachineID)
		if err != nil {
			return err
		}
		if item.SiteID != input.SiteID {
			return fmt.Errorf("machine %s does not belong to site %s", input.MachineID, input.SiteID)
		}
	}

	switch input.Kind {
	case integrationjob.KindMetadataExport:
		if input.Provider != integrationjob.ProviderWebhook && input.Provider != integrationjob.ProviderOpenMetadata {
			return fmt.Errorf("metadata export requires webhook or openmetadata provider")
		}
	case integrationjob.KindInventoryImport:
		if input.Provider != integrationjob.ProviderHTTP {
			return fmt.Errorf("inventory import requires http provider")
		}
	default:
		return fmt.Errorf("unsupported integration job kind %q", input.Kind)
	}
	return nil
}

func (s *Service) executeIntegrationJob(ctx context.Context, item integrationjob.Job) (string, error) {
	switch item.Kind {
	case integrationjob.KindMetadataExport:
		return s.executeMetadataExport(ctx, item)
	case integrationjob.KindInventoryImport:
		return s.executeInventoryImport(ctx, item)
	default:
		return "", fmt.Errorf("unsupported integration job kind %q", item.Kind)
	}
}

func (s *Service) executeMetadataExport(ctx context.Context, item integrationjob.Job) (string, error) {
	siteRecord, err := s.repo.GetSite(ctx, item.SiteID)
	if err != nil {
		return "", err
	}
	machines, err := s.repo.ListMachines(ctx, item.SiteID)
	if err != nil {
		return "", err
	}
	if item.MachineID != "" {
		filtered := make([]machine.Machine, 0, len(machines))
		for _, machineRecord := range machines {
			if machineRecord.ID == item.MachineID {
				filtered = append(filtered, machineRecord)
			}
		}
		machines = filtered
	}

	client := s.httpClient()
	switch item.Provider {
	case integrationjob.ProviderWebhook:
		err = integrations.ExportWebhook(ctx, client, item.Endpoint, integrations.MetadataEnvelope{
			JobID:      item.ID,
			Kind:       string(item.Kind),
			Provider:   string(item.Provider),
			ExportedAt: time.Now().UTC(),
			Site:       siteRecord,
			Machines:   machines,
		})
	case integrationjob.ProviderOpenMetadata:
		err = integrations.ExportOpenMetadata(ctx, client, item.Endpoint, siteRecord, machines)
	default:
		err = fmt.Errorf("unsupported metadata export provider %q", item.Provider)
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("exported %d machines", len(machines)), nil
}

func (s *Service) executeInventoryImport(ctx context.Context, item integrationjob.Job) (string, error) {
	records, err := integrations.ImportInventoryHTTP(ctx, s.httpClient(), item.Endpoint)
	if err != nil {
		return "", err
	}
	existing, err := s.repo.ListMachines(ctx, item.SiteID)
	if err != nil {
		return "", err
	}

	created := 0
	updated := 0
	for _, record := range records {
		match := findImportedMachine(existing, record)
		if match == nil {
			now := time.Now().UTC()
			newMachine := machine.Machine{
				ID:             uuid.NewString(),
				SiteID:         item.SiteID,
				Hostname:       record.Hostname,
				SerialNumber:   record.SerialNumber,
				AssetTag:       record.AssetTag,
				Architecture:   record.Architecture,
				LifecycleState: machine.StateDiscovered,
				PowerState:     machine.PowerStateUnknown,
				Labels:         cloneMap(record.Labels),
				Interfaces:     append([]machine.Interface(nil), record.Interfaces...),
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if newMachine.Labels == nil {
				newMachine.Labels = map[string]string{}
			}
			if err := s.repo.CreateMachine(ctx, newMachine); err != nil {
				return "", err
			}
			existing = append(existing, newMachine)
			created++
			continue
		}

		if record.Hostname != "" {
			match.Hostname = record.Hostname
		}
		if record.SerialNumber != "" {
			match.SerialNumber = record.SerialNumber
		}
		if record.AssetTag != "" {
			match.AssetTag = record.AssetTag
		}
		if record.Architecture != "" {
			match.Architecture = record.Architecture
		}
		if len(record.Labels) > 0 {
			match.Labels = cloneMap(record.Labels)
		}
		if record.Interfaces != nil {
			match.Interfaces = append([]machine.Interface(nil), record.Interfaces...)
		}
		match.UpdatedAt = time.Now().UTC()
		if err := s.repo.UpdateMachine(ctx, *match); err != nil {
			return "", err
		}
		updated++
	}
	return fmt.Sprintf("imported %d records (%d created, %d updated)", len(records), created, updated), nil
}

func (s *Service) httpClient() *http.Client {
	if s.cfg.HTTPClient != nil {
		return s.cfg.HTTPClient
	}
	return http.DefaultClient
}

func findImportedMachine(items []machine.Machine, record integrations.InventoryRecord) *machine.Machine {
	for idx := range items {
		if record.SerialNumber != "" && items[idx].SerialNumber == record.SerialNumber {
			return &items[idx]
		}
	}
	for idx := range items {
		if record.Hostname != "" && items[idx].Hostname == record.Hostname {
			return &items[idx]
		}
	}
	return nil
}
