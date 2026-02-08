package cloudinit

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
)

// Config defines the cloud-init configuration for a VM
type Config struct {
	Hostname      string
	User          string
	Password      string
	SSHPublicKey  string
	NetworkConfig string
}

// SeedGenerator generates cloud-init seed ISOs
type SeedGenerator interface {
	GenerateSeedISO(config Config, vmName string) (string, error)
}

// execCommand runs a command and returns the output
type execCommand func(name string, arg ...string) *exec.Cmd

// Generator generates cloud-init seed ISOs using xorriso
type Generator struct {
	outputDir string
	execCmd   execCommand
}

// NewGenerator creates a new cloud-init seed ISO generator
func NewGenerator(outputDir string) *Generator {
	return &Generator{
		outputDir: outputDir,
		execCmd:   exec.Command,
	}
}

// GenerateSeedISO creates a cloud-init seed ISO from the given config
func (g *Generator) GenerateSeedISO(config Config, vmName string) (string, error) {
	if err := os.MkdirAll(g.outputDir, 0755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}

	// Create temp directory for seed files
	tmpDir, err := os.MkdirTemp("", "cloud-init-seed-*")
	if err != nil {
		return "", fmt.Errorf("create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Generate meta-data
	metaDataPath := filepath.Join(tmpDir, "meta-data")
	if err := g.writeMetaData(metaDataPath, config); err != nil {
		return "", fmt.Errorf("write meta-data: %w", err)
	}

	// Generate user-data
	userDataPath := filepath.Join(tmpDir, "user-data")
	if err := g.writeUserData(userDataPath, config); err != nil {
		return "", fmt.Errorf("write user-data: %w", err)
	}

	// Generate network-config if provided
	if config.NetworkConfig != "" {
		networkConfigPath := filepath.Join(tmpDir, "network-config")
		if err := os.WriteFile(networkConfigPath, []byte(config.NetworkConfig), 0644); err != nil {
			return "", fmt.Errorf("write network-config: %w", err)
		}
	}

	// Generate ISO using xorriso
	isoPath := filepath.Join(g.outputDir, sanitizeFilename(vmName)+"-seed.iso")
	if err := g.generateISO(tmpDir, isoPath); err != nil {
		return "", fmt.Errorf("generate iso: %w", err)
	}

	return isoPath, nil
}

func (g *Generator) writeMetaData(path string, config Config) error {
	tmpl := `instance-id: {{.InstanceID}}
local-hostname: {{.Hostname}}
`
	data := struct {
		InstanceID string
		Hostname   string
	}{
		InstanceID: config.Hostname + "-seed",
		Hostname:   config.Hostname,
	}

	t, err := template.New("meta-data").Parse(tmpl)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), 0644)
}

func (g *Generator) writeUserData(path string, config Config) error {
	// Build cloud-config user-data
	var buf bytes.Buffer
	buf.WriteString("#cloud-config\n")
	buf.WriteString(fmt.Sprintf("hostname: %s\n", config.Hostname))
	buf.WriteString("manage_etc_hosts: true\n")
	buf.WriteString("chpasswd:\n")
	buf.WriteString(fmt.Sprintf("  list: |\n    %s:%s\n", config.User, config.Password))
	buf.WriteString("  expire: False\n")
	buf.WriteString("users:\n")
	buf.WriteString(fmt.Sprintf("  - name: %s\n", config.User))
	buf.WriteString("    sudo: ALL=(ALL) NOPASSWD:ALL\n")
	buf.WriteString("    shell: /bin/bash\n")
	buf.WriteString("    lock_passwd: false\n")

	if config.SSHPublicKey != "" {
		buf.WriteString("    ssh_authorized_keys:\n")
		for _, key := range parseSSHKeys(config.SSHPublicKey) {
			buf.WriteString(fmt.Sprintf("      - %s\n", strings.TrimSpace(key)))
		}
	}

	buf.WriteString("package_update: true\n")
	buf.WriteString("package_upgrade: true\n")
	buf.WriteString("packages:\n")
	buf.WriteString("  - qemu-guest-agent\n")
	buf.WriteString("  - cloud-init\n")
	buf.WriteString("runcmd:\n")
	buf.WriteString("  - [ systemctl, daemon-reload ]\n")
	buf.WriteString("  - [ systemctl, enable, qemu-guest-agent ]\n")
	buf.WriteString("  - [ systemctl, start, qemu-guest-agent ]\n")

	return os.WriteFile(path, buf.Bytes(), 0644)
}

func (g *Generator) generateISO(srcDir, isoPath string) error {
	// Use xorriso (Debian bookworm default)
	args := []string{
		"-as", "mkisofs",
		"-output", isoPath,
		"-volid", "cidata",
		"-joliet", "-rock",
		srcDir,
	}

	cmd := g.execCmd("xorriso", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("xorriso failed: %w, output: %s", err, string(output))
	}
	return nil
}

func parseSSHKeys(sshKey string) []string {
	// Split by newlines and filter empty strings
	keys := strings.Split(sshKey, "\n")
	var result []string
	for _, key := range keys {
		if trimmed := strings.TrimSpace(key); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	if len(result) == 0 {
		return []string{sshKey}
	}
	return result
}

func sanitizeFilename(name string) string {
	// Replace characters that are problematic in filenames
	replacer := strings.NewReplacer(
		" ", "_",
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
	)
	return replacer.Replace(name)
}
