package artifacts

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
)

const (
	DefaultTalosReleasesBaseURL     = "https://github.com/siderolabs/talos/releases/download"
	DefaultTalosFactoryBaseURL      = "https://factory.talos.dev"
	DefaultTalosPXEBaseURL          = "https://pxe.factory.talos.dev"
	DefaultTalosEmptySchematicID    = "376567988ad370138ad8b2698212367b8edcb69b5fd68c80be1f2ec7d603b4ba"
	DefaultTalosRecommendedCmdline  = "talos.platform=metal console=tty0 slab_nomerge pti=on consoleblank=0 printk.devkmsg=on selinux=1 module.sig_enforce=1 proc_mem.force_override=never"
	DefaultFedoraBaseURL            = "https://download.fedoraproject.org/pub/fedora/linux/releases"
	DefaultUbuntuReleasesBaseURL    = "https://releases.ubuntu.com"
	DefaultUbuntuCDImageBaseURL     = "https://cdimage.ubuntu.com/releases"
	DefaultNixOSReleasesBaseURL     = "https://github.com/nix-community/nixos-images/releases/download"
	DefaultNixOSHydraBaseURL        = "https://hydra.nixos.org"
)

// SyncManifest records the locally cached PXE artifacts, checksums, and boot command line metadata.
type SyncManifest struct {
	OSFamily           provisioning.OSFamily `json:"osFamily"`
	Version            string                `json:"version"`
	Architecture       string                `json:"architecture"`
	KernelPath         string                `json:"kernelPath"`
	InitrdPath         string                `json:"initrdPath"`
	Stage2Path         string                `json:"stage2Path,omitempty"`
	RecommendedCmdline string                `json:"recommendedCmdline,omitempty"`
	TalosSchematicID   string                `json:"talosSchematicId,omitempty"`
	InstallerImage     string                `json:"installerImage,omitempty"`
	Checksums          map[string]string     `json:"checksums"`
	SourceURLs         map[string]string     `json:"sourceUrls"`
	SyncedAt           time.Time             `json:"syncedAt"`
}

// SyncerConfig configures upstream base URLs and the local site artifact directory.
type SyncerConfig struct {
	ArtifactDir           string
	HTTPClient            *http.Client
	TalosReleasesBaseURL  string
	TalosFactoryBaseURL   string
	TalosPXEBaseURL       string
	FedoraBaseURL         string
	UbuntuReleasesBaseURL string
	UbuntuCDImageBaseURL  string
	NixOSReleasesBaseURL  string
	NixOSHydraBaseURL     string
}

// Syncer downloads, verifies, and extracts PXE artifacts into the site agent's local artifact directory.
type Syncer struct {
	cfg SyncerConfig
}

func NewSyncer(cfg SyncerConfig) *Syncer {
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 30 * time.Minute}
	}
	if cfg.TalosReleasesBaseURL == "" {
		cfg.TalosReleasesBaseURL = DefaultTalosReleasesBaseURL
	}
	if cfg.TalosFactoryBaseURL == "" {
		cfg.TalosFactoryBaseURL = DefaultTalosFactoryBaseURL
	}
	if cfg.TalosPXEBaseURL == "" {
		if cfg.TalosFactoryBaseURL != DefaultTalosFactoryBaseURL {
			cfg.TalosPXEBaseURL = cfg.TalosFactoryBaseURL
		} else {
			cfg.TalosPXEBaseURL = DefaultTalosPXEBaseURL
		}
	}
	if cfg.FedoraBaseURL == "" {
		cfg.FedoraBaseURL = DefaultFedoraBaseURL
	}
	if cfg.UbuntuReleasesBaseURL == "" {
		cfg.UbuntuReleasesBaseURL = DefaultUbuntuReleasesBaseURL
	}
	if cfg.UbuntuCDImageBaseURL == "" {
		cfg.UbuntuCDImageBaseURL = DefaultUbuntuCDImageBaseURL
	}
	if cfg.NixOSReleasesBaseURL == "" {
		cfg.NixOSReleasesBaseURL = DefaultNixOSReleasesBaseURL
	}
	if cfg.NixOSHydraBaseURL == "" {
		cfg.NixOSHydraBaseURL = DefaultNixOSHydraBaseURL
	}
	return &Syncer{cfg: cfg}
}

// TargetDir resolves the local filesystem directory for an artifact source safely inside ArtifactDir.
func (s *Syncer) TargetDir(artifact provisioning.Artifact) (string, error) {
	if strings.TrimSpace(s.cfg.ArtifactDir) == "" {
		return "", fmt.Errorf("SPROUT_ARTIFACT_DIR is not configured")
	}
	root := filepath.Clean(s.cfg.ArtifactDir)
	prefix := strings.Trim(strings.TrimSpace(artifact.Prefix), "/")
	if prefix == "" {
		prefix = strings.Trim(strings.TrimSpace(artifact.Ref), "/")
	}
	if prefix == "" {
		return root, nil
	}
	for _, seg := range strings.Split(prefix, "/") {
		if seg == ".." || seg == "." || seg == "" {
			return "", fmt.Errorf("invalid artifact prefix %q", artifact.Prefix)
		}
	}
	return filepath.Join(root, filepath.FromSlash(prefix)), nil
}

// ReadManifest loads a cached SyncManifest from the artifact's local directory if present.
func (s *Syncer) ReadManifest(artifact provisioning.Artifact) (SyncManifest, error) {
	dir, err := s.TargetDir(artifact)
	if err != nil {
		return SyncManifest{}, err
	}
	raw, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return SyncManifest{}, err
	}
	var manifest SyncManifest
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return SyncManifest{}, err
	}
	return manifest, nil
}

// Sync fetches and verifies all upstream artifacts defined on artifact.Upstream into the local cache.
func (s *Syncer) Sync(ctx context.Context, artifact provisioning.Artifact, mode syncjob.Mode, progress func(string)) (SyncManifest, error) {
	if artifact.Upstream == nil {
		return SyncManifest{}, fmt.Errorf("artifact %q has no upstream specification", artifact.Ref)
	}
	if err := ValidateUpstreamSpec(artifact.Upstream); err != nil {
		return SyncManifest{}, err
	}
	if mode == "" {
		mode = syncjob.ModePreseed
	}
	arch, err := NormalizeArch(artifact.Upstream.Architecture)
	if err != nil {
		return SyncManifest{}, err
	}
	targetDir, err := s.TargetDir(artifact)
	if err != nil {
		return SyncManifest{}, err
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return SyncManifest{}, fmt.Errorf("create target dir: %w", err)
	}

	report := func(msg string) {
		if progress != nil {
			progress(msg)
		}
	}

	spec := *artifact.Upstream
	spec.OSFamily = provisioning.OSFamily(strings.ToLower(strings.TrimSpace(string(spec.OSFamily))))
	spec.Architecture = arch

	var manifest SyncManifest
	switch spec.OSFamily {
	case provisioning.OSFamilyTalos:
		manifest, err = s.syncTalos(ctx, spec, targetDir, mode, report)
	case provisioning.OSFamilyFedora:
		manifest, err = s.syncFedora(ctx, spec, targetDir, mode, report)
	case provisioning.OSFamilyUbuntu:
		manifest, err = s.syncUbuntu(ctx, spec, targetDir, mode, report)
	case provisioning.OSFamilyNixOS:
		manifest, err = s.syncNixOS(ctx, spec, targetDir, mode, report)
	default:
		return SyncManifest{}, fmt.Errorf("unsupported osFamily %q", spec.OSFamily)
	}
	if err != nil {
		return SyncManifest{}, err
	}
	manifest.SyncedAt = time.Now().UTC()

	if err := writeJSONAtomic(filepath.Join(targetDir, "manifest.json"), manifest); err != nil {
		return SyncManifest{}, fmt.Errorf("write manifest: %w", err)
	}
	return manifest, nil
}

func (s *Syncer) syncTalos(ctx context.Context, spec provisioning.UpstreamSpec, targetDir string, mode syncjob.Mode, report func(string)) (SyncManifest, error) {
	talosArch := "amd64"
	if spec.Architecture == "aarch64" {
		talosArch = "arm64"
	}

	factoryBase := strings.TrimRight(firstNonEmpty(spec.BaseURL, s.cfg.TalosFactoryBaseURL), "/")
	pxeBase := strings.TrimRight(firstNonEmpty(spec.BaseURL, s.cfg.TalosPXEBaseURL), "/")

	report("resolving Talos Image Factory schematic")
	schematicID, err := s.resolveTalosSchematic(ctx, factoryBase, spec)
	if err != nil {
		return SyncManifest{}, err
	}

	cmdline := DefaultTalosRecommendedCmdline
	pxeURL := fmt.Sprintf("%s/pxe/%s/%s/metal-%s", pxeBase, schematicID, spec.Version, talosArch)
	if pxeScript, pxeErr := s.fetchBytes(ctx, pxeURL); pxeErr == nil {
		_ = writeBytesAtomic(filepath.Join(targetDir, "talos.ipxe"), pxeScript)
		if parsed := extractTalosCmdline(string(pxeScript)); parsed != "" {
			cmdline = parsed
			_ = writeBytesAtomic(filepath.Join(targetDir, "cmdline.txt"), []byte(cmdline+"\n"))
		}
	}

	kernelURL := fmt.Sprintf("%s/image/%s/%s/kernel-%s", factoryBase, schematicID, spec.Version, talosArch)
	initrdURL := fmt.Sprintf("%s/image/%s/%s/initramfs-%s.xz", factoryBase, schematicID, spec.Version, talosArch)

	report("downloading Talos Image Factory kernel and initramfs")
	kSum, err := s.ensureFile(ctx, kernelURL, filepath.Join(targetDir, "vmlinuz"), "", mode)
	if err != nil {
		return SyncManifest{}, err
	}
	iSum, err := s.ensureFile(ctx, initrdURL, filepath.Join(targetDir, "initramfs.xz"), "", mode)
	if err != nil {
		return SyncManifest{}, err
	}

	manifest := SyncManifest{
		OSFamily:           provisioning.OSFamilyTalos,
		Version:            spec.Version,
		Architecture:       spec.Architecture,
		KernelPath:         "vmlinuz",
		InitrdPath:         "initramfs.xz",
		RecommendedCmdline: cmdline,
		TalosSchematicID:   schematicID,
		InstallerImage:     fmt.Sprintf("factory.talos.dev/installer/%s:%s", schematicID, spec.Version),
		Checksums: map[string]string{
			"vmlinuz":      kSum,
			"initramfs.xz": iSum,
		},
		SourceURLs: map[string]string{
			"vmlinuz":      kernelURL,
			"initramfs.xz": initrdURL,
		},
	}

	if spec.IncludeStage2 {
		isoName := fmt.Sprintf("metal-%s.iso", talosArch)
		isoURL := fmt.Sprintf("%s/image/%s/%s/%s", factoryBase, schematicID, spec.Version, isoName)
		report("downloading Talos Image Factory ISO " + isoName)
		isoSum, err := s.ensureFile(ctx, isoURL, filepath.Join(targetDir, isoName), "", mode)
		if err != nil {
			return SyncManifest{}, err
		}
		manifest.Stage2Path = isoName
		manifest.Checksums[isoName] = isoSum
		manifest.SourceURLs[isoName] = isoURL
	}
	return manifest, nil
}

func (s *Syncer) resolveTalosSchematic(ctx context.Context, factoryBase string, spec provisioning.UpstreamSpec) (string, error) {
	trimmed := strings.TrimSpace(spec.TalosSchematic)
	if trimmed != "" {
		if !strings.Contains(trimmed, "\n") && !strings.Contains(trimmed, ":") {
			return trimmed, nil
		}
		return s.postTalosSchematic(ctx, factoryBase, "application/yaml", []byte(trimmed))
	}
	if len(spec.TalosExtensions) > 0 || len(spec.TalosExtraKernelArgs) > 0 {
		type systemExtensions struct {
			OfficialExtensions []string `json:"officialExtensions,omitempty"`
		}
		type customization struct {
			ExtraKernelArgs  []string          `json:"extraKernelArgs,omitempty"`
			SystemExtensions *systemExtensions `json:"systemExtensions,omitempty"`
		}
		payload := struct {
			Customization customization `json:"customization"`
		}{
			Customization: customization{
				ExtraKernelArgs: spec.TalosExtraKernelArgs,
			},
		}
		if len(spec.TalosExtensions) > 0 {
			payload.Customization.SystemExtensions = &systemExtensions{
				OfficialExtensions: spec.TalosExtensions,
			}
		}
		encoded, err := json.Marshal(payload)
		if err != nil {
			return "", err
		}
		return s.postTalosSchematic(ctx, factoryBase, "application/json", encoded)
	}
	id, err := s.postTalosSchematic(ctx, factoryBase, "application/json", []byte(`{}`))
	if err == nil && id != "" {
		return id, nil
	}
	return DefaultTalosEmptySchematicID, nil
}

func (s *Syncer) postTalosSchematic(ctx context.Context, factoryBase, contentType string, body []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, factoryBase+"/schematics", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("create talos schematic: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		errBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("talos factory returned %s: %s", resp.Status, strings.TrimSpace(string(errBody)))
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("decode talos schematic response: %w", err)
	}
	if strings.TrimSpace(out.ID) == "" {
		return "", fmt.Errorf("talos factory returned empty schematic id")
	}
	return out.ID, nil
}

func (s *Syncer) syncFedora(ctx context.Context, spec provisioning.UpstreamSpec, targetDir string, mode syncjob.Mode, report func(string)) (SyncManifest, error) {
	base := strings.TrimRight(firstNonEmpty(spec.BaseURL, s.cfg.FedoraBaseURL), "/")
	osRoot := fmt.Sprintf("%s/%s/Everything/%s/os", base, spec.Version, spec.Architecture)

	sums := map[string]string{}
	if treeinfo, err := s.fetchBytes(ctx, osRoot+"/.treeinfo"); err == nil {
		sums = parseTreeinfoChecksums(treeinfo)
	}

	kernelURL := osRoot + "/images/pxeboot/vmlinuz"
	initrdURL := osRoot + "/images/pxeboot/initrd.img"

	report("downloading Fedora kernel and initrd")
	kSum, err := s.ensureFile(ctx, kernelURL, filepath.Join(targetDir, "vmlinuz"), sums["images/pxeboot/vmlinuz"], mode)
	if err != nil {
		return SyncManifest{}, err
	}
	iSum, err := s.ensureFile(ctx, initrdURL, filepath.Join(targetDir, "initrd.img"), sums["images/pxeboot/initrd.img"], mode)
	if err != nil {
		return SyncManifest{}, err
	}

	manifest := SyncManifest{
		OSFamily:           provisioning.OSFamilyFedora,
		Version:            spec.Version,
		Architecture:       spec.Architecture,
		KernelPath:         "vmlinuz",
		InitrdPath:         "initrd.img",
		RecommendedCmdline: "ip=dhcp",
		Checksums: map[string]string{
			"vmlinuz":    kSum,
			"initrd.img": iSum,
		},
		SourceURLs: map[string]string{
			"vmlinuz":    kernelURL,
			"initrd.img": initrdURL,
		},
	}

	if spec.IncludeStage2 {
		stage2URL := osRoot + "/images/install.img"
		report("downloading Fedora stage2 install.img")
		sSum, err := s.ensureFile(ctx, stage2URL, filepath.Join(targetDir, "install.img"), sums["images/install.img"], mode)
		if err != nil {
			return SyncManifest{}, err
		}
		manifest.Stage2Path = "install.img"
		manifest.Checksums["install.img"] = sSum
		manifest.SourceURLs["install.img"] = stage2URL
	}
	return manifest, nil
}

func (s *Syncer) syncUbuntu(ctx context.Context, spec provisioning.UpstreamSpec, targetDir string, mode syncjob.Mode, report func(string)) (SyncManifest, error) {
	ubArch := "amd64"
	defaultBase := strings.TrimRight(s.cfg.UbuntuReleasesBaseURL, "/") + "/" + spec.Version
	if spec.Architecture == "aarch64" {
		ubArch = "arm64"
		defaultBase = strings.TrimRight(s.cfg.UbuntuCDImageBaseURL, "/") + "/" + spec.Version + "/release"
	}
	releaseBase := strings.TrimRight(firstNonEmpty(spec.BaseURL, defaultBase), "/")

	report("fetching Ubuntu SHA256SUMS")
	sumBytes, err := s.fetchBytes(ctx, releaseBase+"/SHA256SUMS")
	if err != nil {
		return SyncManifest{}, fmt.Errorf("fetch ubuntu SHA256SUMS: %w", err)
	}
	sums := parseSHA256Sums(sumBytes)

	manifest := SyncManifest{
		OSFamily:           provisioning.OSFamilyUbuntu,
		Version:            spec.Version,
		Architecture:       spec.Architecture,
		KernelPath:         "vmlinuz",
		InitrdPath:         "initrd",
		RecommendedCmdline: "ip=dhcp autoinstall",
		Checksums:          map[string]string{},
		SourceURLs:         map[string]string{},
	}

	tarPattern := fmt.Sprintf(`^ubuntu-%s(\.[0-9]+)?-netboot-%s\.tar\.gz$`, regexp.QuoteMeta(spec.Version), ubArch)
	if tarName, expectedSum := matchLatestChecksumEntry(sums, tarPattern); tarName != "" {
		tarURL := releaseBase + "/" + tarName
		tarPath := filepath.Join(targetDir, tarName)
		report("downloading Ubuntu netboot archive " + tarName)
		if _, err := s.ensureFile(ctx, tarURL, tarPath, expectedSum, mode); err != nil {
			return SyncManifest{}, err
		}
		kSum, iSum, err := extractUbuntuNetbootTar(tarPath, targetDir)
		_ = os.Remove(tarPath)
		if err != nil {
			return SyncManifest{}, fmt.Errorf("extract ubuntu netboot tar: %w", err)
		}
		manifest.Checksums["vmlinuz"] = kSum
		manifest.Checksums["initrd"] = iSum
		manifest.SourceURLs["vmlinuz"] = tarURL
		manifest.SourceURLs["initrd"] = tarURL
	} else {
		kernelURL := fmt.Sprintf("%s/netboot/%s/linux", releaseBase, ubArch)
		initrdURL := fmt.Sprintf("%s/netboot/%s/initrd", releaseBase, ubArch)
		report("downloading Ubuntu netboot kernel and initrd")
		kSum, err := s.ensureFile(ctx, kernelURL, filepath.Join(targetDir, "vmlinuz"), sums[fmt.Sprintf("netboot/%s/linux", ubArch)], mode)
		if err != nil {
			return SyncManifest{}, err
		}
		iSum, err := s.ensureFile(ctx, initrdURL, filepath.Join(targetDir, "initrd"), sums[fmt.Sprintf("netboot/%s/initrd", ubArch)], mode)
		if err != nil {
			return SyncManifest{}, err
		}
		manifest.Checksums["vmlinuz"] = kSum
		manifest.Checksums["initrd"] = iSum
		manifest.SourceURLs["vmlinuz"] = kernelURL
		manifest.SourceURLs["initrd"] = initrdURL
	}

	if spec.IncludeStage2 {
		isoPattern := fmt.Sprintf(`^ubuntu-%s(\.[0-9]+)?-live-server-%s\.iso$`, regexp.QuoteMeta(spec.Version), ubArch)
		isoName, isoExpected := matchLatestChecksumEntry(sums, isoPattern)
		if isoName == "" {
			return SyncManifest{}, fmt.Errorf("no live-server ISO entry found in Ubuntu SHA256SUMS for %s (%s)", spec.Version, ubArch)
		}
		isoURL := releaseBase + "/" + isoName
		report("downloading Ubuntu live-server ISO " + isoName)
		isoSum, err := s.ensureFile(ctx, isoURL, filepath.Join(targetDir, "live-server.iso"), isoExpected, mode)
		if err != nil {
			return SyncManifest{}, err
		}
		manifest.Stage2Path = "live-server.iso"
		manifest.Checksums["live-server.iso"] = isoSum
		manifest.SourceURLs["live-server.iso"] = isoURL
	}
	return manifest, nil
}

func (s *Syncer) syncNixOS(ctx context.Context, spec provisioning.UpstreamSpec, targetDir string, mode syncjob.Mode, report func(string)) (SyncManifest, error) {
	nixArch := "x86_64-linux"
	if spec.Architecture == "aarch64" {
		nixArch = "aarch64-linux"
	}

	var kernelURL, initrdURL, ipxeURL string
	sums := map[string]string{}

	source := strings.ToLower(strings.TrimSpace(spec.NixOSSource))
	if source == "" {
		source = "community"
	}

	switch source {
	case "community":
		base := strings.TrimRight(firstNonEmpty(spec.BaseURL, s.cfg.NixOSReleasesBaseURL), "/") + "/" + spec.Version
		kernelAsset := "bzImage-" + nixArch
		initrdAsset := "initrd-" + nixArch
		ipxeAsset := "netboot-" + nixArch + ".ipxe"
		kernelURL = base + "/" + kernelAsset
		initrdURL = base + "/" + initrdAsset
		ipxeURL = base + "/" + ipxeAsset
		if rawSums, err := s.fetchBytes(ctx, base+"/sha256sums"); err == nil {
			parsed := parseSHA256Sums(rawSums)
			sums["bzImage"] = parsed[kernelAsset]
			sums["initrd"] = parsed[initrdAsset]
			sums["netboot.ipxe"] = parsed[ipxeAsset]
		}
	case "hydra":
		hydraBase := strings.TrimRight(firstNonEmpty(spec.BaseURL, s.cfg.NixOSHydraBaseURL), "/")
		buildURL := fmt.Sprintf("%s/job/nixos/%s/nixos.netboot.%s/latest-finished", hydraBase, spec.Version, nixArch)
		report("querying Hydra netboot build")
		resolved, hydraSums, err := s.resolveHydraNetboot(ctx, buildURL)
		if err != nil {
			return SyncManifest{}, err
		}
		kernelURL = resolved["bzImage"]
		initrdURL = resolved["initrd"]
		ipxeURL = resolved["netboot.ipxe"]
		sums = hydraSums
	default:
		return SyncManifest{}, fmt.Errorf("unsupported nixosSource %q", spec.NixOSSource)
	}

	report("downloading NixOS netboot artifacts")
	kSum, err := s.ensureFile(ctx, kernelURL, filepath.Join(targetDir, "bzImage"), sums["bzImage"], mode)
	if err != nil {
		return SyncManifest{}, err
	}
	iSum, err := s.ensureFile(ctx, initrdURL, filepath.Join(targetDir, "initrd"), sums["initrd"], mode)
	if err != nil {
		return SyncManifest{}, err
	}
	pSum, err := s.ensureFile(ctx, ipxeURL, filepath.Join(targetDir, "netboot.ipxe"), sums["netboot.ipxe"], mode)
	if err != nil {
		return SyncManifest{}, err
	}

	ipxeBytes, err := os.ReadFile(filepath.Join(targetDir, "netboot.ipxe"))
	if err != nil {
		return SyncManifest{}, err
	}
	cmdline := extractNixOSCmdline(string(ipxeBytes))
	if err := writeBytesAtomic(filepath.Join(targetDir, "cmdline.txt"), []byte(cmdline+"\n")); err != nil {
		return SyncManifest{}, fmt.Errorf("write nixos cmdline.txt: %w", err)
	}

	return SyncManifest{
		OSFamily:           provisioning.OSFamilyNixOS,
		Version:            spec.Version,
		Architecture:       spec.Architecture,
		KernelPath:         "bzImage",
		InitrdPath:         "initrd",
		RecommendedCmdline: cmdline,
		Checksums: map[string]string{
			"bzImage":      kSum,
			"initrd":       iSum,
			"netboot.ipxe": pSum,
		},
		SourceURLs: map[string]string{
			"bzImage":      kernelURL,
			"initrd":       initrdURL,
			"netboot.ipxe": ipxeURL,
		},
	}, nil
}

func (s *Syncer) resolveHydraNetboot(ctx context.Context, buildURL string) (map[string]string, map[string]string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, buildURL, nil)
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("query hydra build: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, nil, fmt.Errorf("hydra returned %s", resp.Status)
	}
	var payload struct {
		ID            int64 `json:"id"`
		BuildProducts map[string]struct {
			Name       string `json:"name"`
			Path       string `json:"path"`
			SHA256Hash string `json:"sha256hash"`
		} `json:"buildproducts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, nil, fmt.Errorf("decode hydra build: %w", err)
	}
	urls := map[string]string{}
	sums := map[string]string{}
	hydraRoot := strings.TrimRight(s.cfg.NixOSHydraBaseURL, "/")
	for id, prod := range payload.BuildProducts {
		base := path.Base(prod.Path)
		if prod.Name == "bzImage" || strings.HasPrefix(base, "bzImage") {
			urls["bzImage"] = fmt.Sprintf("%s/build/%d/download/%s/%s", hydraRoot, payload.ID, id, base)
			sums["bzImage"] = prod.SHA256Hash
		} else if prod.Name == "initrd" || strings.HasPrefix(base, "initrd") {
			urls["initrd"] = fmt.Sprintf("%s/build/%d/download/%s/%s", hydraRoot, payload.ID, id, base)
			sums["initrd"] = prod.SHA256Hash
		} else if strings.HasSuffix(base, ".ipxe") || prod.Name == "ipxe" {
			urls["netboot.ipxe"] = fmt.Sprintf("%s/build/%d/download/%s/%s", hydraRoot, payload.ID, id, base)
			sums["netboot.ipxe"] = prod.SHA256Hash
		}
	}
	for _, required := range []string{"bzImage", "initrd", "netboot.ipxe"} {
		if urls[required] == "" {
			return nil, nil, fmt.Errorf("hydra build %d missing netboot product %s", payload.ID, required)
		}
	}
	return urls, sums, nil
}

func (s *Syncer) fetchBytes(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GET %s returned %s", url, resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}

func (s *Syncer) ensureFile(ctx context.Context, url, destPath, expectedSHA256 string, mode syncjob.Mode) (string, error) {
	expectedSHA256 = strings.ToLower(strings.TrimSpace(expectedSHA256))
	if existingSum, err := fileSHA256(destPath); err == nil {
		if expectedSHA256 != "" && existingSum == expectedSHA256 {
			return existingSum, nil
		}
		if expectedSHA256 == "" && mode == syncjob.ModePreseed {
			if info, statErr := os.Stat(destPath); statErr == nil && info.Size() > 0 {
				return existingSum, nil
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := s.cfg.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("download %s returned %s", url, resp.Status)
	}

	tmpPath := destPath + ".part"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", fmt.Errorf("create temp file %s: %w", tmpPath, err)
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, hasher), resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("write %s: %w", destPath, copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("close %s: %w", tmpPath, closeErr)
	}

	actual := hex.EncodeToString(hasher.Sum(nil))
	if expectedSHA256 != "" && actual != expectedSHA256 {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("checksum mismatch for %s: got %s want %s", filepath.Base(destPath), actual, expectedSHA256)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("install %s: %w", destPath, err)
	}
	return actual, nil
}

func extractUbuntuNetbootTar(tarPath, targetDir string) (string, string, error) {
	f, err := os.Open(tarPath)
	if err != nil {
		return "", "", err
	}
	defer f.Close()

	gz, err := gzip.NewReader(f)
	if err != nil {
		return "", "", err
	}
	defer gz.Close()

	tr := tar.NewReader(gz)
	var kernelSum, initrdSum string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", "", err
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := path.Base(hdr.Name)
		var outName string
		switch base {
		case "linux", "vmlinuz":
			outName = "vmlinuz"
		case "initrd":
			outName = "initrd"
		default:
			continue
		}
		outPath := filepath.Join(targetDir, outName)
		sum, err := writeStreamAtomic(outPath, tr)
		if err != nil {
			return "", "", err
		}
		if outName == "vmlinuz" {
			kernelSum = sum
		} else {
			initrdSum = sum
		}
	}
	if kernelSum == "" || initrdSum == "" {
		return "", "", fmt.Errorf("netboot archive missing kernel or initrd (kernel=%t initrd=%t)", kernelSum != "", initrdSum != "")
	}
	return kernelSum, initrdSum, nil
}

func writeStreamAtomic(destPath string, r io.Reader) (string, error) {
	tmpPath := destPath + ".part"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, hasher), r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return "", closeErr
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func writeBytesAtomic(destPath string, data []byte) error {
	_, err := writeStreamAtomic(destPath, bytes.NewReader(data))
	return err
}

func writeJSONAtomic(destPath string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeBytesAtomic(destPath, append(raw, '\n'))
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

func parseSHA256Sums(raw []byte) map[string]string {
	out := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		name = strings.TrimPrefix(name, "./")
		out[name] = sum
	}
	return out
}

func parseTreeinfoChecksums(raw []byte) map[string]string {
	out := map[string]string{}
	scanner := bufio.NewScanner(bytes.NewReader(raw))
	inChecksums := false
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inChecksums = strings.EqualFold(line, "[checksums]")
			continue
		}
		if !inChecksums {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		if strings.HasPrefix(strings.ToLower(val), "sha256:") {
			out[key] = strings.ToLower(strings.TrimPrefix(val, "sha256:"))
		}
	}
	return out
}

func matchLatestChecksumEntry(sums map[string]string, pattern string) (string, string) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return "", ""
	}
	matches := []string{}
	for name := range sums {
		if re.MatchString(name) {
			matches = append(matches, name)
		}
	}
	if len(matches) == 0 {
		return "", ""
	}
	sort.Strings(matches)
	latest := matches[len(matches)-1]
	return latest, sums[latest]
}

func extractTalosCmdline(ipxeScript string) string {
	scanner := bufio.NewScanner(strings.NewReader(ipxeScript))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "kernel ") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 3 {
			return strings.Join(fields[2:], " ")
		}
	}
	return ""
}

func extractNixOSCmdline(ipxeScript string) string {
	initRe := regexp.MustCompile(`init=/nix/store/[^\s]+/init`)
	initArg := initRe.FindString(ipxeScript)
	parts := []string{}
	if initArg != "" {
		parts = append(parts, initArg)
	}
	parts = append(parts, "initrd=initrd", "loglevel=4")
	return strings.Join(parts, " ")
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
