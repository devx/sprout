package messaging

const workflowStatusSubject = "sprout.v1.workflow.status"

func SiteAssignmentSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".assignments"
}

func SiteHeartbeatSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".heartbeats"
}

func SiteDiscoverySubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".discoveries"
}

func WorkflowStatusSubject() string {
	return workflowStatusSubject
}
