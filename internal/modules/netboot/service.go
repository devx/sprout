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
	metadataURL := strings.TrimRight(s.cfg.MetadataBaseURL, "/") + "/machines/" + m.ID + "/autoinstall"

	return fmt.Sprintf(`#!ipxe
dhcp
kernel %s ip=dhcp autoinstall ds=nocloud-net;s=%s/
initrd %s
boot
`, kernelURL, metadataURL, initrdURL), nil
}

func (s Service) RenderAutoinstallForProvisioning(m machine.Machine, image provisioning.Image, profile provisioning.Profile) (string, error) {
	if m.Hostname == "" {
		return "", fmt.Errorf("hostname is required")
	}
	template := profile.CloudConfigTemplate
	if template == "" {
		return s.RenderAutoinstall(m, image.Ref)
	}
	document := strings.ReplaceAll(template, "{{ hostname }}", m.Hostname)
	document = strings.ReplaceAll(document, "{{ imageRef }}", image.Ref)
	return document, nil
}
