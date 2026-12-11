package netboot

import (
	"fmt"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/modules/artifacts"
)

type Config struct {
	BootBaseURL     string
	MetadataBaseURL string
}

type Service struct {
	cfg Config
}

func NewService(cfg Config) Service {
	return Service{cfg: cfg}
}

func (s Service) RenderIPXE(m machine.Machine, imageRef string) (string, error) {
	if imageRef == "" {
		return "", fmt.Errorf("image ref is required")
	}
	kernelURL := strings.TrimRight(s.cfg.BootBaseURL, "/") + "/" + imageRef + "/vmlinuz"
	initrdURL := strings.TrimRight(s.cfg.BootBaseURL, "/") + "/" + imageRef + "/initrd"
	metadataURL := strings.TrimRight(s.cfg.MetadataBaseURL, "/") + "/machines/" + m.ID + "/autoinstall"

	return fmt.Sprintf(`#!ipxe
dhcp
kernel %s ip=dhcp autoinstall ds=nocloud-net;s=%s/
initrd %s
boot
`, kernelURL, metadataURL, initrdURL), nil
}

func (s Service) RenderAutoinstall(m machine.Machine, imageRef string) (string, error) {
	if m.Hostname == "" {
		return "", fmt.Errorf("hostname is required")
	}
	return fmt.Sprintf(`#cloud-config
autoinstall:
  version: 1
  identity:
    hostname: %s
    username: ubuntu
    password: "$6$rounds=4096$sprout$demo"
  late-commands:
    - echo "%s" > /target/etc/sprout-image
`, m.Hostname, imageRef), nil
}

func (s Service) RenderIPXEForProvisioning(m machine.Machine, image provisioning.Image, source provisioning.Artifact) (string, error) {
	kernelURL, err := artifacts.ResolveURL(source, image.KernelPath)
	if err != nil {
		return "", err
	}
	initrdURL, err := artifacts.ResolveURL(source, image.InitrdPath)
	if err != nil {
		return "", err
	}
	var stage2URL string
	if strings.TrimSpace(image.Stage2Path) != "" {
		stage2URL, err = artifacts.ResolveURL(source, image.Stage2Path)
		if err != nil {
			return "", err
		}
	}

	osFamily := image.OSFamily
	if osFamily == "" && source.Upstream != nil {
		osFamily = source.Upstream.OSFamily
	}

	metadataURL := strings.TrimRight(s.cfg.MetadataBaseURL, "/") + "/machines/" + m.ID + "/autoinstall"
	cmdline := buildKernelCmdline(osFamily, image.KernelArgs, metadataURL, stage2URL)

	return fmt.Sprintf(`#!ipxe
dhcp
kernel %s %s
initrd %s
boot
`, kernelURL, cmdline, initrdURL), nil
}

func buildKernelCmdline(osFamily provisioning.OSFamily, extraArgs, metadataURL, stage2URL string) string {
	extra := strings.TrimSpace(extraArgs)
	switch provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(osFamily)))) {
	case provisioning.OSFamilyTalos:
		parts := []string{
			"talos.platform=metal",
			"console=tty0",
			"slab_nomerge",
			"pti=on",
			"consoleblank=0",
			"printk.devkmsg=on",
			"selinux=1",
			"module.sig_enforce=1",
			"proc_mem.force_override=never",
		}
		if extra != "" {
			parts = []string{extra}
		}
		if !strings.Contains(strings.Join(parts, " "), "talos.config=") {
			parts = append(parts, "talos.config="+metadataURL)
		}
		return strings.Join(parts, " ")
	case provisioning.OSFamilyFedora:
		parts := []string{"ip=dhcp", "inst.ks=" + metadataURL}
		if stage2URL != "" {
			parts = append(parts, "inst.stage2="+stage2URL)
		}
		if extra != "" {
			parts = append(parts, extra)
		}
		return strings.Join(parts, " ")
	case provisioning.OSFamilyNixOS:
		if extra != "" {
			return extra
		}
		return "initrd=initrd loglevel=4"
	default:
		parts := []string{"ip=dhcp"}
		if stage2URL != "" {
			parts = append(parts, "url="+stage2URL)
		}
		parts = append(parts, fmt.Sprintf("autoinstall ds=nocloud-net;s=%s/", metadataURL))
		if extra != "" {
			parts = append(parts, extra)
		}
		return strings.Join(parts, " ")
	}
}

func (s Service) RenderAutoinstallForProvisioning(m machine.Machine, image provisioning.Image, profile provisioning.Profile) (string, error) {
	if m.Hostname == "" {
		return "", fmt.Errorf("hostname is required")
	}
	template := profile.CloudConfigTemplate
	if template == "" {
		return renderDefaultBootMetadata(m, image)
	}
	document := strings.ReplaceAll(template, "{{ hostname }}", m.Hostname)
	document = strings.ReplaceAll(document, "{{ imageRef }}", image.Ref)
	document = strings.ReplaceAll(document, "{{ machineId }}", m.ID)
	document = strings.ReplaceAll(document, "{{ osFamily }}", string(image.OSFamily))
	return document, nil
}

func (s Service) RenderMetaData(m machine.Machine) (string, error) {
	hostname := strings.TrimSpace(m.Hostname)
	if hostname == "" {
		hostname = m.ID
	}
	if m.ID == "" {
		return "", fmt.Errorf("machine id is required")
	}
	return fmt.Sprintf("instance-id: %s\nlocal-hostname: %s\n", m.ID, hostname), nil
}

func renderDefaultBootMetadata(m machine.Machine, image provisioning.Image) (string, error) {
	switch provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(image.OSFamily)))) {
	case provisioning.OSFamilyTalos:
		return fmt.Sprintf(`version: v1alpha1
machine:
  type: worker
  network:
    hostname: %s
`, m.Hostname), nil
	case provisioning.OSFamilyFedora:
		return fmt.Sprintf(`# Fedora Kickstart generated by Sprout for %s
lang en_US.UTF-8
keyboard us
timezone UTC --utc
network --bootproto=dhcp --hostname=%s --activate
zerombr
clearpart --all --initlabel
autopart
reboot
%%packages
@^server-product-environment
%%end
`, image.Ref, m.Hostname), nil
	default:
		return Service{}.RenderAutoinstall(m, image.Ref)
	}
}
