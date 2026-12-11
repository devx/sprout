package provisioning

import "time"

type ArtifactBackend string

const (
	ArtifactBackendFilesystem ArtifactBackend = "filesystem"
	ArtifactBackendS3         ArtifactBackend = "s3"
)

type OSFamily string

const (
	OSFamilyUbuntu OSFamily = "ubuntu"
	OSFamilyTalos  OSFamily = "talos"
	OSFamilyFedora OSFamily = "fedora"
	OSFamilyNixOS  OSFamily = "nixos"
)

// UpstreamSpec describes how a site agent fetches and verifies PXE artifacts from an upstream distribution.
type UpstreamSpec struct {
	OSFamily             OSFamily `json:"osFamily"`
	Version              string   `json:"version"`
	Architecture         string   `json:"architecture,omitempty"`
	BaseURL              string   `json:"baseUrl,omitempty"`
	TalosSchematic       string   `json:"talosSchematic,omitempty"`
	TalosExtensions      []string `json:"talosExtensions,omitempty"`
	TalosExtraKernelArgs []string `json:"talosExtraKernelArgs,omitempty"`
	NixOSSource          string   `json:"nixosSource,omitempty"`
	IncludeStage2        bool     `json:"includeStage2,omitempty"`
}

type Artifact struct {
	ID        string          `json:"id"`
	Ref       string          `json:"ref"`
	Name      string          `json:"name"`
	Backend   ArtifactBackend `json:"backend"`
	BaseURL   string          `json:"baseUrl"`
	Bucket    string          `json:"bucket,omitempty"`
	Prefix    string          `json:"prefix,omitempty"`
	Upstream  *UpstreamSpec   `json:"upstream,omitempty"`
	CreatedAt time.Time       `json:"createdAt"`
	UpdatedAt time.Time       `json:"updatedAt"`
}

type Image struct {
	ID           string    `json:"id"`
	Ref          string    `json:"ref"`
	Name         string    `json:"name"`
	Architecture string    `json:"architecture"`
	OSFamily     OSFamily  `json:"osFamily,omitempty"`
	ArtifactRef  string    `json:"artifactRef"`
	KernelPath   string    `json:"kernelPath"`
	InitrdPath   string    `json:"initrdPath"`
	Stage2Path   string    `json:"stage2Path,omitempty"`
	KernelArgs   string    `json:"kernelArgs,omitempty"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// ImagePreset describes a curated OS artifact/image configuration supported by Sprout.
type ImagePreset struct {
	ID                 string       `json:"id"`
	OSFamily           OSFamily     `json:"osFamily"`
	Version            string       `json:"version"`
	Architecture       string       `json:"architecture"`
	Name               string       `json:"name"`
	DefaultPrefix      string       `json:"defaultPrefix"`
	KernelPath         string       `json:"kernelPath"`
	InitrdPath         string       `json:"initrdPath"`
	Stage2Path         string       `json:"stage2Path,omitempty"`
	RecommendedCmdline string       `json:"recommendedCmdline"`
	Upstream           UpstreamSpec `json:"upstream"`
}

type Profile struct {
	ID                  string    `json:"id"`
	Ref                 string    `json:"ref"`
	Name                string    `json:"name"`
	CloudConfigTemplate string    `json:"cloudConfigTemplate"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}
