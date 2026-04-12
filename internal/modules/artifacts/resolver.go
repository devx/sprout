package artifacts

import (
	"fmt"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
)

type Backend = provisioning.ArtifactBackend

const (
	BackendFilesystem = provisioning.ArtifactBackendFilesystem
	BackendS3         = provisioning.ArtifactBackendS3
)

type Source = provisioning.Artifact

func ResolveURL(source Source, objectPath string) (string, error) {
	if objectPath == "" {
		return "", fmt.Errorf("object path is required")
	}
	switch source.Backend {
	case BackendFilesystem:
		return joinURL(source.BaseURL, source.Prefix, objectPath), nil
	case BackendS3:
		if source.Bucket == "" {
			return "", fmt.Errorf("bucket is required for s3 artifacts")
		}
		return joinURL(source.BaseURL, source.Bucket, source.Prefix, objectPath), nil
	default:
		return "", fmt.Errorf("unsupported artifact backend %s", source.Backend)
	}
}

func joinURL(parts ...string) string {
	out := []string{}
	for idx, part := range parts {
		if part == "" {
			continue
		}
		if idx == 0 {
			out = append(out, strings.TrimRight(part, "/"))
			continue
		}
		out = append(out, strings.Trim(part, "/"))
	}
	return strings.Join(out, "/")
}
