package controlplane

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

type CreateSyncJobInput struct {
	SiteID      string
	ArtifactRef string
	Mode        syncjob.Mode
}

func (s *Service) CreateSyncJob(ctx context.Context, actor Actor, input CreateSyncJobInput) (syncjob.Job, error) {
	if err := s.requireSitePermission(actor, input.SiteID, auth.PermissionOperate); err != nil {
		return syncjob.Job{}, err
	}
	siteRecord, err := s.repo.GetSite(ctx, input.SiteID)
	if err != nil {
		return syncjob.Job{}, err
	}
	artifact, err := s.repo.GetArtifactByRef(ctx, input.ArtifactRef)
	if err != nil {
		return syncjob.Job{}, fmt.Errorf("unknown artifact %q", input.ArtifactRef)
	}
	agent, err := s.selectAgentForCapability(ctx, input.SiteID, "artifact-sync")
	if err != nil {
		return syncjob.Job{}, err
	}

	now := time.Now().UTC()
	leaseExpiresAt := now.Add(workflowLeaseTTL)
	item := syncjob.Job{
		ID:              uuid.NewString(),
		SiteID:          input.SiteID,
		ArtifactRef:     input.ArtifactRef,
		Mode:            input.Mode,
		Status:          syncjob.StatusPending,
		AssignedAgentID: agent.ID,
		LeaseExpiresAt:  &leaseExpiresAt,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateSyncJob(ctx, item); err != nil {
		return syncjob.Job{}, err
	}

	payload, err := messaging.EncodeEnvelope(messaging.NewEnvelope("artifact.sync.request", messaging.EnvelopeMetadata{
		CorrelationID:  item.ID,
		IdempotencyKey: item.ID,
		SiteID:         item.SiteID,
		AgentID:        agent.ID,
	}, messaging.ArtifactSyncRequest{
		JobID:       item.ID,
		SiteID:      item.SiteID,
		AgentID:     agent.ID,
		ArtifactRef: item.ArtifactRef,
		Mode:        item.Mode,
		Artifact:    &artifact,
	}))
	if err != nil {
		return syncjob.Job{}, err
	}
	if err := s.repo.AddOutbox(ctx, store.OutboxMessage{
		ID:        uuid.NewString(),
		Subject:   messaging.SiteArtifactSyncSubject(siteRecord.Slug, agent.ID),
		Payload:   payload,
		CreatedAt: now,
	}); err != nil {
		return syncjob.Job{}, err
	}

	s.writeAudit(ctx, actor, "sync-job", item.ID, "sync-job.created", "succeeded", map[string]string{
		"siteId":      item.SiteID,
		"artifactRef": item.ArtifactRef,
		"mode":        string(item.Mode),
	})
	return item, nil
}

func (s *Service) ListSyncJobs(ctx context.Context, actor Actor, siteID string) ([]syncjob.Job, error) {
	if siteID != "" {
		if err := s.requireSitePermission(actor, siteID, auth.PermissionRead); err != nil {
			return nil, err
		}
		return s.repo.ListSyncJobs(ctx, siteID)
	}
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListSyncJobs(ctx, "")
}

func (s *Service) GetSyncJob(ctx context.Context, actor Actor, jobID string) (syncjob.Job, error) {
	item, err := s.repo.GetSyncJob(ctx, jobID)
	if err != nil {
		return syncjob.Job{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return syncjob.Job{}, err
	}
	return item, nil
}

func (s *Service) HandleArtifactSyncStatus(ctx context.Context, update messaging.ArtifactSyncStatus) error {
	item, err := s.repo.GetSyncJob(ctx, update.JobID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	item.Status = update.Status
	item.ResultSummary = update.ResultSummary
	item.UpdatedAt = now
	if update.Status == syncjob.StatusSucceeded || update.Status == syncjob.StatusFailed {
		item.LeaseExpiresAt = nil
	} else {
		leaseExpiresAt := now.Add(workflowLeaseTTL)
		item.LeaseExpiresAt = &leaseExpiresAt
	}
	return s.repo.UpdateSyncJob(ctx, item)
}

func (s *Service) selectAgentForCapability(ctx context.Context, siteID, capability string) (site.Agent, error) {
	agents, err := s.repo.ListAgents(ctx, siteID)
	if err != nil {
		return site.Agent{}, err
	}
	var selected *site.Agent
	for _, agent := range agents {
		for _, supported := range agent.Capabilities {
			if supported == capability {
				candidate := agent
				if selected == nil || candidate.LastHeartbeatAt.After(selected.LastHeartbeatAt) {
					selected = &candidate
				}
			}
		}
	}
	if selected == nil {
		return site.Agent{}, fmt.Errorf("no capable agent registered for capability %s", capability)
	}
	return *selected, nil
}
