package controlplane

import (
	"context"

	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
)

func (s *Service) allowedForSite(actor Actor, siteID string, permission auth.Permission) bool {
	if auth.Allowed(actor.Role, permission) {
		return true
	}
	role, ok := actor.SiteRoles[siteID]
	return ok && auth.Allowed(role, permission)
}

func (s *Service) requireSitePermission(actor Actor, siteID string, permission auth.Permission) error {
	if !s.allowedForSite(actor, siteID, permission) {
		return ErrForbidden
	}
	return nil
}

func (s *Service) filterSitesByActor(actor Actor, items []site.Site) []site.Site {
	if auth.Allowed(actor.Role, auth.PermissionRead) {
		return items
	}
	filtered := make([]site.Site, 0, len(items))
	for _, item := range items {
		if s.allowedForSite(actor, item.ID, auth.PermissionRead) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (s *Service) filterDiscoveriesByActor(actor Actor, items []discovery.Record) []discovery.Record {
	if auth.Allowed(actor.Role, auth.PermissionRead) {
		return items
	}
	filtered := make([]discovery.Record, 0, len(items))
	for _, item := range items {
		if s.allowedForSite(actor, item.SiteID, auth.PermissionRead) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (s *Service) filterActionExecutionsByActor(actor Actor, items []day2.Execution) []day2.Execution {
	if auth.Allowed(actor.Role, auth.PermissionRead) {
		return items
	}
	filtered := make([]day2.Execution, 0, len(items))
	for _, item := range items {
		if s.allowedForSite(actor, item.SiteID, auth.PermissionRead) {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (s *Service) getWorkflowAuthorized(ctx context.Context, actor Actor, workflowID string) (workflow.Run, error) {
	item, err := s.repo.GetWorkflow(ctx, workflowID)
	if err != nil {
		return workflow.Run{}, err
	}
	if err := s.requireSitePermission(actor, item.SiteID, auth.PermissionRead); err != nil {
		return workflow.Run{}, err
	}
	return item, nil
}

func (s *Service) GetWorkflowAuthorized(ctx context.Context, actor Actor, workflowID string) (workflow.Run, error) {
	return s.getWorkflowAuthorized(ctx, actor, workflowID)
}
