package systemops

import "testing"

func TestKernelSelectionCommandBoundary(t *testing.T) {
	for _, p := range []KernelSelection{
		{"linux-image-6.12.107+deb13-cloud-amd64", "6.12.107-1", "amd64"},
		{"linux-image-6.1.0-50-arm64", "1:6.1.176-1~deb12u1", "arm64"},
	} {
		if !p.Valid() {
			t.Fatal(p)
		}
	}
	for _, p := range []KernelSelection{
		{"linux-image-amd64", "6.12.107-1", "amd64"},
		{"linux-image-cloud-amd64", "6.12.107-1", "amd64"},
		{"linux-image-6.12.107+deb13-cloud-amd64-unsigned", "6.12.107-1", "amd64"},
		{"linux-image-6.1-amd64", "6.1", "arm64"},
		{"linux-image-6.1-amd64", "6.1'; reboot; '", "amd64"},
		{"linux-image-6.1-amd64", "*", "amd64"},
		{"linux-image-6.1-amd64", "6.1/other", "amd64"},
		{"linux-image-6.1-amd64", " 6.1", "amd64"},
		{"linux-image-6.1-amd64\n", "6.1", "amd64"},
		{"linux-image-6.1-amd64", "6.1", "amd64\n"},
	} {
		if p.Valid() {
			t.Fatal(p)
		}
	}
}
