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

func TestRenderProvisioningIPXESupportsTalosFedoraUbuntuStage2AndNixOS(t *testing.T) {
	svc := NewService(Config{
		BootBaseURL:     "http://boot.site.example.com",
		MetadataBaseURL: "http://metadata.site.example.com",
	})
	host := machine.Machine{ID: "machine-1", Hostname: "node-01"}

	talosScript, err := svc.RenderIPXEForProvisioning(host, provisioning.Image{
		Ref:        "talos-1.9.5",
		OSFamily:   provisioning.OSFamilyTalos,
		KernelPath: "vmlinuz",
		InitrdPath: "initramfs.xz",
	}, provisioning.Artifact{
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://boot.site.example.com/artifacts",
		Prefix:  "talos/v1.9.5/x86_64",
	})
	if err != nil {
		t.Fatalf("render talos ipxe: %v", err)
	}
	if !strings.Contains(talosScript, "talos.platform=metal") || !strings.Contains(talosScript, "talos.config=http://metadata.site.example.com/machines/machine-1/autoinstall") {
		t.Fatalf("unexpected talos ipxe script: %s", talosScript)
	}

	fedoraScript, err := svc.RenderIPXEForProvisioning(host, provisioning.Image{
		Ref:        "fedora-44",
		OSFamily:   provisioning.OSFamilyFedora,
		KernelPath: "vmlinuz",
		InitrdPath: "initrd.img",
		Stage2Path: "install.img",
	}, provisioning.Artifact{
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://boot.site.example.com/artifacts",
		Prefix:  "fedora/44/x86_64",
	})
	if err != nil {
		t.Fatalf("render fedora ipxe: %v", err)
	}
	if !strings.Contains(fedoraScript, "inst.ks=http://metadata.site.example.com/machines/machine-1/autoinstall") ||
		!strings.Contains(fedoraScript, "inst.stage2=http://boot.site.example.com/artifacts/fedora/44/x86_64/install.img") {
		t.Fatalf("unexpected fedora ipxe script: %s", fedoraScript)
	}

	ubuntuScript, err := svc.RenderIPXEForProvisioning(host, provisioning.Image{
		Ref:        "ubuntu-26.04",
		OSFamily:   provisioning.OSFamilyUbuntu,
		KernelPath: "vmlinuz",
		InitrdPath: "initrd",
		Stage2Path: "live-server.iso",
	}, provisioning.Artifact{
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://boot.site.example.com/artifacts",
		Prefix:  "ubuntu/26.04/x86_64",
	})
	if err != nil {
		t.Fatalf("render ubuntu stage2 ipxe: %v", err)
	}
	if !strings.Contains(ubuntuScript, "url=http://boot.site.example.com/artifacts/ubuntu/26.04/x86_64/live-server.iso") {
		t.Fatalf("expected stage2 url in ubuntu ipxe script: %s", ubuntuScript)
	}

	nixosScript, err := svc.RenderIPXEForProvisioning(host, provisioning.Image{
		Ref:        "nixos-unstable",
		OSFamily:   provisioning.OSFamilyNixOS,
		KernelPath: "bzImage",
		InitrdPath: "initrd",
		KernelArgs: "init=/nix/store/abc-nixos/init initrd=initrd loglevel=4",
	}, provisioning.Artifact{
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://boot.site.example.com/artifacts",
		Prefix:  "nixos/nixos-unstable/x86_64",
	})
	if err != nil {
		t.Fatalf("render nixos ipxe: %v", err)
	}
	if !strings.Contains(nixosScript, "init=/nix/store/abc-nixos/init") {
		t.Fatalf("expected nix store init arg in nixos ipxe script: %s", nixosScript)
	}

	talosDoc, err := svc.RenderAutoinstallForProvisioning(host, provisioning.Image{
		Ref:      "talos-1.9.5",
		OSFamily: provisioning.OSFamilyTalos,
	}, provisioning.Profile{})
	if err != nil || !strings.Contains(talosDoc, "version: v1alpha1") || !strings.Contains(talosDoc, "hostname: node-01") {
		t.Fatalf("unexpected talos default doc: %q err=%v", talosDoc, err)
	}

	fedoraDoc, err := svc.RenderAutoinstallForProvisioning(host, provisioning.Image{
		Ref:      "fedora-44",
		OSFamily: provisioning.OSFamilyFedora,
	}, provisioning.Profile{})
	if err != nil || !strings.Contains(fedoraDoc, "--hostname=node-01") || !strings.Contains(fedoraDoc, "%packages") {
		t.Fatalf("unexpected fedora kickstart doc: %q err=%v", fedoraDoc, err)
	}

	metaDoc, err := svc.RenderMetaData(host)
	if err != nil || !strings.Contains(metaDoc, "instance-id: machine-1") || !strings.Contains(metaDoc, "local-hostname: node-01") {
		t.Fatalf("unexpected metadata doc: %q err=%v", metaDoc, err)
	}
}
