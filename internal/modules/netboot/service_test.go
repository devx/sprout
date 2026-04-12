package netboot

import (
	"strings"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
)

func TestRenderIPXEIncludesKernelAndMetadataURL(t *testing.T) {
	svc := NewService(Config{
		BootBaseURL:     "http://boot.site.example.com",
		MetadataBaseURL: "http://metadata.site.example.com",
	})

	script, err := svc.RenderIPXE(machine.Machine{
		ID:       "machine-1",
		Hostname: "node-01",
	}, "ubuntu-24.04")
	if err != nil {
		t.Fatalf("render ipxe: %v", err)
	}

	if !strings.Contains(script, "http://boot.site.example.com/ubuntu-24.04/vmlinuz") {
		t.Fatalf("expected kernel url in script: %s", script)
	}
	if !strings.Contains(script, "http://metadata.site.example.com/machines/machine-1/autoinstall") {
		t.Fatalf("expected metadata url in script: %s", script)
	}
}

func TestRenderAutoinstallIncludesIdentityAndImageRef(t *testing.T) {
	svc := NewService(Config{
		BootBaseURL:     "http://boot.site.example.com",
		MetadataBaseURL: "http://metadata.site.example.com",
	})

	doc, err := svc.RenderAutoinstall(machine.Machine{
		ID:       "machine-1",
		Hostname: "node-01",
	}, "ubuntu-24.04")
	if err != nil {
		t.Fatalf("render autoinstall: %v", err)
	}

	if !strings.Contains(doc, "hostname: node-01") {
		t.Fatalf("expected hostname in autoinstall: %s", doc)
	}
	if !strings.Contains(doc, "ubuntu-24.04") {
		t.Fatalf("expected image ref in autoinstall: %s", doc)
	}
}

func TestRenderProvisioningAssetsUsesArtifactSourceAndProfileTemplate(t *testing.T) {
	svc := NewService(Config{
		BootBaseURL:     "http://boot.site.example.com",
		MetadataBaseURL: "http://metadata.site.example.com",
	})

	script, err := svc.RenderIPXEForProvisioning(machine.Machine{
		ID:       "machine-1",
		Hostname: "node-01",
	}, provisioning.Image{
		Ref:        "ubuntu-24.04",
		KernelPath: "vmlinuz",
		InitrdPath: "initrd",
	}, provisioning.Artifact{
		Backend: provisioning.ArtifactBackendS3,
		BaseURL: "https://s3.example.com",
		Bucket:  "sprout-images",
		Prefix:  "ubuntu/24.04",
	})
	if err != nil {
		t.Fatalf("render provisioning ipxe: %v", err)
	}

	if !strings.Contains(script, "https://s3.example.com/sprout-images/ubuntu/24.04/vmlinuz") {
		t.Fatalf("expected s3 kernel url in script: %s", script)
	}

	doc, err := svc.RenderAutoinstallForProvisioning(machine.Machine{
		ID:       "machine-1",
		Hostname: "node-01",
	}, provisioning.Image{
		Ref: "ubuntu-24.04",
	}, provisioning.Profile{
		Ref:                 "default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\nwrite_files:\n  - path: /etc/sprout-image\n    content: {{ imageRef }}\n",
	})
	if err != nil {
		t.Fatalf("render provisioning autoinstall: %v", err)
	}

	if !strings.Contains(doc, "hostname: node-01") {
		t.Fatalf("expected hostname in rendered profile: %s", doc)
	}
	if !strings.Contains(doc, "content: ubuntu-24.04") {
		t.Fatalf("expected image ref in rendered profile: %s", doc)
	}
}
