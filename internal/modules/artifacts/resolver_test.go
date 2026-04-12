package artifacts

import "testing"

func TestResolveURLForFilesystemBackend(t *testing.T) {
	url, err := ResolveURL(Source{
		Backend: BackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}, "vmlinuz")
	if err != nil {
		t.Fatalf("resolve filesystem url: %v", err)
	}
	expected := "http://cache.site.example.com/artifacts/ubuntu/24.04/vmlinuz"
	if url != expected {
		t.Fatalf("expected %q, got %q", expected, url)
	}
}

func TestResolveURLForS3Backend(t *testing.T) {
	url, err := ResolveURL(Source{
		Backend: BackendS3,
		BaseURL: "https://s3.example.com",
		Bucket:  "sprout-images",
		Prefix:  "ubuntu/24.04",
	}, "initrd")
	if err != nil {
		t.Fatalf("resolve s3 url: %v", err)
	}
	expected := "https://s3.example.com/sprout-images/ubuntu/24.04/initrd"
	if url != expected {
		t.Fatalf("expected %q, got %q", expected, url)
	}
}
