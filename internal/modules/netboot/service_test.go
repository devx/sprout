package netboot

import (
	"strings"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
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
