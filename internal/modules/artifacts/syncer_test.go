package artifacts

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
)

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func makeTarGz(t *testing.T, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{
			Name: name,
			Mode: 0o644,
			Size: int64(len(content)),
		}); err != nil {
			t.Fatalf("write tar header %s: %v", name, err)
		}
		if _, err := tw.Write(content); err != nil {
			t.Fatalf("write tar body %s: %v", name, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}

func TestPresetsAndValidation(t *testing.T) {
	all := Presets("")
	if len(all) < 10 {
		t.Fatalf("expected presets for all 4 OSes and 2 arches, got %d", len(all))
	}
	ubuntu := Presets(provisioning.OSFamilyUbuntu)
	if len(ubuntu) != 4 {
		t.Fatalf("expected 4 ubuntu presets (24.04 + 26.04 x 2 arches), got %d", len(ubuntu))
	}
	if err := ValidateUpstreamSpec(&provisioning.UpstreamSpec{OSFamily: provisioning.OSFamilyTalos, Version: "v1.9.5"}); err != nil {
		t.Fatalf("expected valid talos spec, got %v", err)
	}
	if err := ValidateUpstreamSpec(&provisioning.UpstreamSpec{OSFamily: "invalid", Version: "1.0"}); err == nil {
		t.Fatalf("expected error for invalid osFamily")
	}
}

func TestSyncTalosImageFactoryDefaultAndCacheHit(t *testing.T) {
	kernel := []byte("talos-kernel-bytes")
	initrd := []byte("talos-initramfs-bytes")
	iso := []byte("talos-iso-bytes")
	schematicID := "05144734b12083e2fe98843ec7ea8bfa34a87f0e2a589018dc0c446b18ccf119"
	var kernelHits atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/pxe/" + schematicID + "/v1.14.8/metal-amd64":
			_, _ = w.Write([]byte("#!ipxe\n\nimgfree\nkernel https://pxe.factory.talos.dev/image/" + schematicID + "/v1.14.8/kernel-amd64 talos.platform=metal console=tty0 slab_nomerge pti=on selinux=1\ninitrd https://pxe.factory.talos.dev/image/" + schematicID + "/v1.14.8/initramfs-amd64.xz\nboot\n"))
		case "/image/" + schematicID + "/v1.14.8/kernel-amd64":
			kernelHits.Add(1)
			_, _ = w.Write(kernel)
		case "/image/" + schematicID + "/v1.14.8/initramfs-amd64.xz":
			_, _ = w.Write(initrd)
		case "/image/" + schematicID + "/v1.14.8/metal-amd64.iso":
			_, _ = w.Write(iso)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:         dir,
		TalosFactoryBaseURL: srv.URL,
		TalosPXEBaseURL:     srv.URL,
	})
	art := provisioning.Artifact{
		Ref:    "talos-1.14.8",
		Prefix: "talos/v1.14.8/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:       provisioning.OSFamilyTalos,
			Version:        "v1.14.8",
			Architecture:   "x86_64",
			TalosSchematic: schematicID,
			IncludeStage2:  true,
		},
	}

	manifest, err := syncer.Sync(context.Background(), art, syncjob.ModePreseed, nil)
	if err != nil {
		t.Fatalf("sync talos: %v", err)
	}
	if manifest.KernelPath != "vmlinuz" || manifest.InitrdPath != "initramfs.xz" || manifest.Stage2Path != "metal-amd64.iso" {
		t.Fatalf("unexpected manifest paths: %+v", manifest)
	}
	if manifest.TalosSchematicID != schematicID || manifest.InstallerImage != "factory.talos.dev/installer/"+schematicID+":v1.14.8" {
		t.Fatalf("unexpected talos factory metadata: %+v", manifest)
	}
	if !strings.Contains(manifest.RecommendedCmdline, "selinux=1") {
		t.Fatalf("expected parsed pxe cmdline, got %q", manifest.RecommendedCmdline)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "talos/v1.14.8/x86_64/vmlinuz")); err != nil || string(got) != string(kernel) {
		t.Fatalf("unexpected kernel content: %q err=%v", got, err)
	}

	// Second preseed run must hit local file cache and skip downloading kernel again.
	if _, err := syncer.Sync(context.Background(), art, syncjob.ModePreseed, nil); err != nil {
		t.Fatalf("second sync talos: %v", err)
	}
	if kernelHits.Load() != 1 {
		t.Fatalf("expected kernel to be downloaded once, got %d", kernelHits.Load())
	}
}

func TestSyncTalosImageFactoryExtensionsAndYAMLSchematic(t *testing.T) {
	kernel := []byte("factory-kernel")
	initrd := []byte("factory-initrd")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/schematics":
			_ = json.NewEncoder(w).Encode(map[string]string{"id": "schematic-abc123"})
		case r.URL.Path == "/image/schematic-abc123/v1.14.8/kernel-arm64":
			_, _ = w.Write(kernel)
		case r.URL.Path == "/image/schematic-abc123/v1.14.8/initramfs-arm64.xz":
			_, _ = w.Write(initrd)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:         dir,
		TalosFactoryBaseURL: srv.URL,
	})
	art := provisioning.Artifact{
		Ref:    "talos-factory",
		Prefix: "talos/factory/aarch64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:        provisioning.OSFamilyTalos,
			Version:         "v1.14.8",
			Architecture:    "aarch64",
			TalosExtensions: []string{"siderolabs/btrfs", "siderolabs/qemu-guest-agent"},
		},
	}

	manifest, err := syncer.Sync(context.Background(), art, syncjob.ModePreseed, nil)
	if err != nil {
		t.Fatalf("sync talos factory extensions: %v", err)
	}
	if manifest.Checksums["vmlinuz"] != sha256Hex(kernel) || manifest.TalosSchematicID != "schematic-abc123" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
}

func TestSyncFedoraWithStage2(t *testing.T) {
	kernel := []byte("fedora-vmlinuz")
	initrd := []byte("fedora-initrd")
	stage2 := []byte("fedora-install-img")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/44/Everything/x86_64/os/.treeinfo":
			_, _ = w.Write([]byte("[checksums]\nimages/pxeboot/vmlinuz = sha256:" + sha256Hex(kernel) + "\nimages/pxeboot/initrd.img = sha256:" + sha256Hex(initrd) + "\nimages/install.img = sha256:" + sha256Hex(stage2) + "\n"))
		case "/44/Everything/x86_64/os/images/pxeboot/vmlinuz":
			_, _ = w.Write(kernel)
		case "/44/Everything/x86_64/os/images/pxeboot/initrd.img":
			_, _ = w.Write(initrd)
		case "/44/Everything/x86_64/os/images/install.img":
			_, _ = w.Write(stage2)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:   dir,
		FedoraBaseURL: srv.URL,
	})
	manifest, err := syncer.Sync(context.Background(), provisioning.Artifact{
		Ref:    "fedora-44",
		Prefix: "fedora/44/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:      provisioning.OSFamilyFedora,
			Version:       "44",
			Architecture:  "x86_64",
			IncludeStage2: true,
		},
	}, syncjob.ModePreseed, nil)
	if err != nil {
		t.Fatalf("sync fedora: %v", err)
	}
	if manifest.Stage2Path != "install.img" || manifest.Checksums["install.img"] != sha256Hex(stage2) {
		t.Fatalf("unexpected fedora stage2 manifest: %+v", manifest)
	}
}

func TestSyncUbuntu2404And2604PointReleaseAndExtraction(t *testing.T) {
	kernel := []byte("ubuntu-vmlinuz")
	initrd := []byte("ubuntu-initrd")
	iso := []byte("ubuntu-live-server-iso")
	tarball := makeTarGz(t, map[string][]byte{
		"amd64/linux":  kernel,
		"amd64/initrd": initrd,
	})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/26.04/SHA256SUMS":
			_, _ = w.Write([]byte(
				sha256Hex(tarball) + " *ubuntu-26.04.1-netboot-amd64.tar.gz\n" +
					sha256Hex(iso) + " *ubuntu-26.04.1-live-server-amd64.iso\n",
			))
		case "/26.04/ubuntu-26.04.1-netboot-amd64.tar.gz":
			_, _ = w.Write(tarball)
		case "/26.04/ubuntu-26.04.1-live-server-amd64.iso":
			_, _ = w.Write(iso)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:           dir,
		UbuntuReleasesBaseURL: srv.URL,
	})
	manifest, err := syncer.Sync(context.Background(), provisioning.Artifact{
		Ref:    "ubuntu-26.04",
		Prefix: "ubuntu/26.04/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:      provisioning.OSFamilyUbuntu,
			Version:       "26.04",
			Architecture:  "x86_64",
			IncludeStage2: true,
		},
	}, syncjob.ModePreseed, nil)
	if err != nil {
		t.Fatalf("sync ubuntu: %v", err)
	}
	if manifest.Stage2Path != "live-server.iso" {
		t.Fatalf("expected live-server.iso stage2, got %+v", manifest)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "ubuntu/26.04/x86_64/vmlinuz")); err != nil || string(got) != string(kernel) {
		t.Fatalf("unexpected extracted kernel: %q err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "ubuntu/26.04/x86_64/initrd")); err != nil || string(got) != string(initrd) {
		t.Fatalf("unexpected extracted initrd: %q err=%v", got, err)
	}
}

func TestSyncUbuntuRejectsChecksumMismatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/24.04/SHA256SUMS":
			_, _ = w.Write([]byte(strings.Repeat("0", 64) + " *ubuntu-24.04-netboot-amd64.tar.gz\n"))
		case "/24.04/ubuntu-24.04-netboot-amd64.tar.gz":
			_, _ = w.Write([]byte("corrupted-bytes"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:           t.TempDir(),
		UbuntuReleasesBaseURL: srv.URL,
	})
	_, err := syncer.Sync(context.Background(), provisioning.Artifact{
		Ref:    "ubuntu-bad",
		Prefix: "ubuntu/24.04/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:     provisioning.OSFamilyUbuntu,
			Version:      "24.04",
			Architecture: "x86_64",
		},
	}, syncjob.ModePreseed, nil)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum mismatch error, got %v", err)
	}
}

func TestSyncNixOSExtractsInitStorePath(t *testing.T) {
	kernel := []byte("nixos-bzimage")
	initrd := []byte("nixos-initrd")
	ipxe := []byte("#!ipxe\nkernel bzImage init=/nix/store/abc12345-nixos-system-x86_64/init initrd=initrd loglevel=4\ninitrd initrd\nboot\n")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/nixos-unstable/sha256sums":
			_, _ = w.Write([]byte(
				sha256Hex(kernel) + "  bzImage-x86_64-linux\n" +
					sha256Hex(initrd) + "  initrd-x86_64-linux\n" +
					sha256Hex(ipxe) + "  netboot-x86_64-linux.ipxe\n",
			))
		case "/nixos-unstable/bzImage-x86_64-linux":
			_, _ = w.Write(kernel)
		case "/nixos-unstable/initrd-x86_64-linux":
			_, _ = w.Write(initrd)
		case "/nixos-unstable/netboot-x86_64-linux.ipxe":
			_, _ = w.Write(ipxe)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	dir := t.TempDir()
	syncer := NewSyncer(SyncerConfig{
		ArtifactDir:          dir,
		NixOSReleasesBaseURL: srv.URL,
	})
	manifest, err := syncer.Sync(context.Background(), provisioning.Artifact{
		Ref:    "nixos-unstable",
		Prefix: "nixos/nixos-unstable/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:     provisioning.OSFamilyNixOS,
			Version:      "nixos-unstable",
			Architecture: "x86_64",
		},
	}, syncjob.ModePreseed, nil)
	if err != nil {
		t.Fatalf("sync nixos: %v", err)
	}
	if !strings.Contains(manifest.RecommendedCmdline, "init=/nix/store/abc12345-nixos-system-x86_64/init") {
		t.Fatalf("expected extracted nix store init path, got %q", manifest.RecommendedCmdline)
	}
	cmdlineBytes, err := os.ReadFile(filepath.Join(dir, "nixos/nixos-unstable/x86_64/cmdline.txt"))
	if err != nil || !strings.Contains(string(cmdlineBytes), "init=/nix/store/abc12345-nixos-system-x86_64/init") {
		t.Fatalf("expected cmdline.txt with init path, got %q err=%v", cmdlineBytes, err)
	}
}

func TestSyncRejectsTraversalPrefix(t *testing.T) {
	syncer := NewSyncer(SyncerConfig{ArtifactDir: t.TempDir()})
	_, err := syncer.Sync(context.Background(), provisioning.Artifact{
		Ref:    "bad",
		Prefix: "../escape",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily: provisioning.OSFamilyTalos,
			Version:  "v1.9.5",
		},
	}, syncjob.ModePreseed, nil)
	if err == nil {
		t.Fatalf("expected path traversal error")
	}
}
