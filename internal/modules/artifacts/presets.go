package artifacts

import (
	"fmt"
	"strings"

	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
)

// NormalizeArch converts common architecture aliases into Sprout's canonical names ("x86_64" or "aarch64").
func NormalizeArch(arch string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(arch)) {
	case "", "x86_64", "amd64":
		return "x86_64", nil
	case "aarch64", "arm64":
		return "aarch64", nil
	default:
		return "", fmt.Errorf("unsupported architecture %q", arch)
	}
}

// ValidateOSFamily verifies that an OS family is one of the supported PXE distributions.
func ValidateOSFamily(family provisioning.OSFamily) error {
	switch provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(family)))) {
	case provisioning.OSFamilyTalos,
		provisioning.OSFamilyFedora,
		provisioning.OSFamilyUbuntu,
		provisioning.OSFamilyNixOS:
		return nil
	default:
		return fmt.Errorf("unsupported osFamily %q", family)
	}
}

// ValidateUpstreamSpec checks an UpstreamSpec for required fields and valid values.
func ValidateUpstreamSpec(spec *provisioning.UpstreamSpec) error {
	if spec == nil {
		return nil
	}
	if err := ValidateOSFamily(spec.OSFamily); err != nil {
		return err
	}
	if strings.TrimSpace(spec.Version) == "" {
		return fmt.Errorf("upstream.version is required")
	}
	if strings.TrimSpace(spec.Architecture) != "" {
		if _, err := NormalizeArch(spec.Architecture); err != nil {
			return err
		}
	}
	if src := strings.ToLower(strings.TrimSpace(spec.NixOSSource)); src != "" && src != "community" && src != "hydra" {
		return fmt.Errorf("unsupported nixosSource %q (expected community or hydra)", spec.NixOSSource)
	}
	return nil
}

// Presets returns curated PXE image presets, optionally filtered by OS family.
func Presets(filter provisioning.OSFamily) []provisioning.ImagePreset {
	all := buildPresets()
	if strings.TrimSpace(string(filter)) == "" {
		return all
	}
	target := provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(filter))))
	out := make([]provisioning.ImagePreset, 0, len(all))
	for _, item := range all {
		if item.OSFamily == target {
			out = append(out, item)
		}
	}
	return out
}

func buildPresets() []provisioning.ImagePreset {
	type presetDef struct {
		osFamily  provisioning.OSFamily
		version   string
		label     string
		kernel    string
		initrd    string
		stage2    string
		cmdline   string
		nixSource string
	}
	defs := []presetDef{
		{
			osFamily: provisioning.OSFamilyTalos,
			version:  "v1.14.8",
			label:    "Talos Linux v1.14.8",
			kernel:   "vmlinuz",
			initrd:   "initramfs.xz",
			stage2:   "metal-%s.iso",
			cmdline:  "talos.platform=metal console=tty0 slab_nomerge pti=on consoleblank=0 printk.devkmsg=on selinux=1 module.sig_enforce=1 proc_mem.force_override=never",
		},
		{
			osFamily: provisioning.OSFamilyFedora,
			version:  "44",
			label:    "Fedora 44 Everything",
			kernel:   "vmlinuz",
			initrd:   "initrd.img",
			stage2:   "install.img",
			cmdline:  "ip=dhcp",
		},
		{
			osFamily: provisioning.OSFamilyUbuntu,
			version:  "24.04",
			label:    "Ubuntu 24.04 LTS",
			kernel:   "vmlinuz",
			initrd:   "initrd",
			stage2:   "live-server.iso",
			cmdline:  "ip=dhcp autoinstall",
		},
		{
			osFamily: provisioning.OSFamilyUbuntu,
			version:  "26.04",
			label:    "Ubuntu 26.04 LTS",
			kernel:   "vmlinuz",
			initrd:   "initrd",
			stage2:   "live-server.iso",
			cmdline:  "ip=dhcp autoinstall",
		},
		{
			osFamily:  provisioning.OSFamilyNixOS,
			version:   "nixos-unstable",
			label:     "NixOS Unstable Netboot",
			kernel:    "bzImage",
			initrd:    "initrd",
			cmdline:   "initrd=initrd loglevel=4",
			nixSource: "community",
		},
	}

	arches := []string{"x86_64", "aarch64"}
	out := make([]provisioning.ImagePreset, 0, len(defs)*len(arches))
	for _, d := range defs {
		for _, arch := range arches {
			prefix := fmt.Sprintf("%s/%s/%s", d.osFamily, d.version, arch)
			stage2 := d.stage2
			if strings.Contains(stage2, "%s") {
				talosArch := "amd64"
				if arch == "aarch64" {
					talosArch = "arm64"
				}
				stage2 = fmt.Sprintf(stage2, talosArch)
			}
			out = append(out, provisioning.ImagePreset{
				ID:                 fmt.Sprintf("%s-%s-%s", d.osFamily, d.version, arch),
				OSFamily:           d.osFamily,
				Version:            d.version,
				Architecture:       arch,
				Name:               fmt.Sprintf("%s (%s)", d.label, arch),
				DefaultPrefix:      prefix,
				KernelPath:         d.kernel,
				InitrdPath:         d.initrd,
				Stage2Path:         stage2,
				RecommendedCmdline: d.cmdline,
				Upstream: provisioning.UpstreamSpec{
					OSFamily:     d.osFamily,
					Version:      d.version,
					Architecture: arch,
					NixOSSource:  d.nixSource,
				},
			})
		}
	}
	return out
}
