package messaging

const workflowStatusSubject = "sprout.v1.workflow.status"

func SiteAssignmentSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".assignments"
}

func SiteHeartbeatSubject(siteSlug string) string {
	return "sprout.v1.site." + siteSlug + ".heartbeats"
}

func WorkflowStatusSubject() string {
	return workflowStatusSubject
}
