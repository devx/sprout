package provisioning

import "time"

type ArtifactBackend string

const (
	ArtifactBackendFilesystem ArtifactBackend = "filesystem"
	ArtifactBackendS3         ArtifactBackend = "s3"
)

type Artifact struct {
	ID        string          `json:"id"`
	Ref       string          `json:"ref"`
	Name      string          `json:"name"`
	Backend   ArtifactBackend `json:"backend"`
	BaseURL   string          `json:"baseUrl"`
	Bucket    string          `json:"bucket,omitempty"`
	Prefix    string          `json:"prefix,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type Image struct {
	ID           string    `json:"id"`
	Ref          string    `json:"ref"`
	Name         string    `json:"name"`
	Architecture string    `json:"architecture"`
	ArtifactRef  string    `json:"artifactRef"`
	KernelPath   string    `json:"kernelPath"`
	InitrdPath   string    `json:"initrdPath"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type Profile struct {
	ID                  string    `json:"id"`
	Ref                 string    `json:"ref"`
	Name                string    `json:"name"`
	CloudConfigTemplate string    `json:"cloudConfigTemplate"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}
