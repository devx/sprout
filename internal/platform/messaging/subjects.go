package messaging

const workflowStatusSubject = "sprout.v1.workflow.status"
const artifactSyncStatusSubject = "sprout.v1.artifact-sync.status"

func SiteAssignmentSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".assignments"
}

func SiteAgentAssignmentSubject(siteSlug, agentID string) string {
	return "sprout.v1.site." + siteSlug + ".agents." + agentID + ".assignments"
}

func SiteHeartbeatSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".heartbeats"
}

func SiteDiscoverySubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".discoveries"
}

func SiteArtifactSyncSubject(siteSlug, agentID string) string {
	return "sprout.v1.site." + siteSlug + ".agents." + agentID + ".sync"
}

func WorkflowStatusSubject() string {
	return workflowStatusSubject
}

func ArtifactSyncStatusSubject() string {
	return artifactSyncStatusSubject
}
