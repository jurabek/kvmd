package cloudinit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func skipIfNoXorriso(t *testing.T) {
	if _, err := exec.LookPath("xorriso"); err != nil {
		t.Skip("xorriso not found in PATH")
	}
}

func TestGenerateSeedISO(t *testing.T) {
	t.Run("generates seed ISO with minimal config", func(t *testing.T) {
		skipIfNoXorriso(t)

		tmpDir := t.TempDir()
		g := NewGenerator(tmpDir)

		config := Config{
			Hostname: "test-vm",
			User:     "ubuntu",
			Password: "password123",
		}

		isoPath, err := g.GenerateSeedISO(config, "test-vm")
		if err != nil {
			t.Fatalf("GenerateSeedISO failed: %v", err)
		}

		if isoPath == "" {
			t.Fatal("isoPath should not be empty")
		}

		if filepath.Dir(isoPath) != tmpDir {
			t.Errorf("isoPath should be in output dir, got %s", isoPath)
		}

		// Verify ISO file exists
		if _, err := os.Stat(isoPath); os.IsNotExist(err) {
			t.Errorf("ISO file was not created at %s", isoPath)
		}
	})

	t.Run("generates seed ISO with SSH key", func(t *testing.T) {
		skipIfNoXorriso(t)

		tmpDir := t.TempDir()
		g := NewGenerator(tmpDir)

		config := Config{
			Hostname:     "test-vm",
			User:         "ubuntu",
			Password:     "password123",
			SSHPublicKey: "ssh-rsa AAAAB3NzaC1yc2E... test@example.com",
		}

		isoPath, err := g.GenerateSeedISO(config, "test-vm")
		if err != nil {
			t.Fatalf("GenerateSeedISO failed: %v", err)
		}

		if isoPath == "" {
			t.Fatal("isoPath should not be empty")
		}

		if _, err := os.Stat(isoPath); os.IsNotExist(err) {
			t.Errorf("ISO file was not created at %s", isoPath)
		}
	})

	t.Run("generates seed ISO with network config", func(t *testing.T) {
		skipIfNoXorriso(t)

		tmpDir := t.TempDir()
		g := NewGenerator(tmpDir)

		config := Config{
			Hostname:      "test-vm",
			User:          "ubuntu",
			Password:      "password123",
			NetworkConfig: "config: eth0\n  type: dhcp\n",
		}

		isoPath, err := g.GenerateSeedISO(config, "test-vm")
		if err != nil {
			t.Fatalf("GenerateSeedISO failed: %v", err)
		}

		if isoPath == "" {
			t.Fatal("isoPath should not be empty")
		}

		if _, err := os.Stat(isoPath); os.IsNotExist(err) {
			t.Errorf("ISO file was not created at %s", isoPath)
		}
	})

	t.Run("sanitizes vm name in filename", func(t *testing.T) {
		skipIfNoXorriso(t)

		tmpDir := t.TempDir()
		g := NewGenerator(tmpDir)

		config := Config{
			Hostname: "test vm",
			User:     "ubuntu",
			Password: "password123",
		}

		isoPath, err := g.GenerateSeedISO(config, "test vm:with/special*chars?")
		if err != nil {
			t.Fatalf("GenerateSeedISO failed: %v", err)
		}

		baseName := filepath.Base(isoPath)
		if !strings.Contains(baseName, "seed.iso") {
			t.Errorf("filename doesn't contain seed.iso: got %s", baseName)
		}
	})

	t.Run("creates output directory if not exists", func(t *testing.T) {
		skipIfNoXorriso(t)

		tmpDir := t.TempDir()
		outputDir := filepath.Join(tmpDir, "cloud-init")
		g := NewGenerator(outputDir)

		config := Config{
			Hostname: "test-vm",
			User:     "ubuntu",
			Password: "password123",
		}

		if _, err := os.Stat(outputDir); !os.IsNotExist(err) {
			t.Skip("output dir already exists")
		}

		_, err := g.GenerateSeedISO(config, "test-vm")
		if err != nil {
			t.Fatalf("GenerateSeedISO failed: %v", err)
		}

		if _, err := os.Stat(outputDir); os.IsNotExist(err) {
			t.Error("output directory was not created")
		}
	})
}

func TestParseSSHKeys(t *testing.T) {
	t.Run("single key", func(t *testing.T) {
		keys := parseSSHKeys("ssh-rsa AAAAB3NzaC1yc2E... test@example.com")
		if len(keys) != 1 {
			t.Errorf("expected 1 key, got %d", len(keys))
		}
	})

	t.Run("multiple keys", func(t *testing.T) {
		input := "ssh-rsa AAAAB3NzaC1yc2E... test1@example.com\nssh-rsa AAAAB3NzaC1yc2E... test2@example.com"
		keys := parseSSHKeys(input)
		if len(keys) != 2 {
			t.Errorf("expected 2 keys, got %d", len(keys))
		}
	})

	t.Run("trims whitespace", func(t *testing.T) {
		keys := parseSSHKeys("  ssh-rsa AAAAB3NzaC1yc2E... test@example.com  \n")
		if len(keys) != 1 {
			t.Errorf("expected 1 key, got %d", len(keys))
		}
		if keys[0] != "ssh-rsa AAAAB3NzaC1yc2E... test@example.com" {
			t.Errorf("key not trimmed: %q", keys[0])
		}
	})
}

func TestSanitizeFilename(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"simple-name", "simple-name"},
		{"name with spaces", "name_with_spaces"},
		{"name/with/slashes", "name_with_slashes"},
		{"name:with:colons", "name_with_colons"},
		{"name*with?special<chars>", "name_with_special_chars_"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := sanitizeFilename(tt.input)
			if result != tt.expected {
				t.Errorf("sanitizeFilename(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
