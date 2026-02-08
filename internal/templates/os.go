package templates

import "fmt"

// OSType represents the operating system type
type OSType string

const (
	OSTypeUbuntu    OSType = "ubuntu"
	OSTypeDebian    OSType = "debian"
	OSTypeWindows10 OSType = "windows10"
	OSTypeWindows11 OSType = "windows11"
	OSTypeFedora    OSType = "fedora"
	OSTypeCustom    OSType = "custom"
)

// BootMode represents the firmware boot mode
type BootMode string

const (
	BootModeBIOS BootMode = "bios"
	BootModeUEFI BootMode = "uefi"
)

// OSTemplate defines sensible defaults for creating a VM of a specific OS type
type OSTemplate struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	OSType         OSType   `json:"os_type"`
	CPUCount       int      `json:"cpu_count"`
	RAMMB          int      `json:"ram_mb"`           // RAM in megabytes
	DiskSizeGB     int      `json:"disk_size_gb"`     // Disk size in gigabytes
	BootMode       BootMode `json:"boot_mode"`        // Default boot mode
	VirtioDrivers  bool     `json:"virtio_drivers"`   // Whether virtio drivers are recommended
	NeedsCloudInit bool     `json:"needs_cloud_init"` // Whether OS supports cloud-init
	Description    string   `json:"description"`
}

// GetDefaultTemplates returns the built-in OS templates
func GetDefaultTemplates() []OSTemplate {
	return []OSTemplate{
		{
			ID:             "ubuntu-24.04",
			Name:           "Ubuntu 24.04 LTS",
			OSType:         OSTypeUbuntu,
			CPUCount:       2,
			RAMMB:          2048,
			DiskSizeGB:     20,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  true,
			NeedsCloudInit: true,
			Description:    "Latest Ubuntu LTS with cloud-init support",
		},
		{
			ID:             "ubuntu-22.04",
			Name:           "Ubuntu 22.04 LTS",
			OSType:         OSTypeUbuntu,
			CPUCount:       2,
			RAMMB:          2048,
			DiskSizeGB:     20,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  true,
			NeedsCloudInit: true,
			Description:    "Ubuntu 22.04 LTS with long-term support",
		},
		{
			ID:             "debian-12",
			Name:           "Debian 12 (Bookworm)",
			OSType:         OSTypeDebian,
			CPUCount:       2,
			RAMMB:          2048,
			DiskSizeGB:     20,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  true,
			NeedsCloudInit: true,
			Description:    "Stable Debian release with cloud-init support",
		},
		{
			ID:             "windows-11",
			Name:           "Windows 11",
			OSType:         OSTypeWindows11,
			CPUCount:       4,
			RAMMB:          8192,
			DiskSizeGB:     64,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  false, // Requires virtio-win drivers ISO
			NeedsCloudInit: false,
			Description:    "Windows 11 requires UEFI boot and more resources",
		},
		{
			ID:             "windows-10",
			Name:           "Windows 10",
			OSType:         OSTypeWindows10,
			CPUCount:       2,
			RAMMB:          4096,
			DiskSizeGB:     64,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  false, // Requires virtio-win drivers ISO
			NeedsCloudInit: false,
			Description:    "Windows 10 with UEFI boot support",
		},
		{
			ID:             "fedora-40",
			Name:           "Fedora 40",
			OSType:         OSTypeFedora,
			CPUCount:       2,
			RAMMB:          2048,
			DiskSizeGB:     20,
			BootMode:       BootModeUEFI,
			VirtioDrivers:  true,
			NeedsCloudInit: true,
			Description:    "Latest Fedora workstation with cloud-init",
		},
		{
			ID:             "custom",
			Name:           "Custom",
			OSType:         OSTypeCustom,
			CPUCount:       1,
			RAMMB:          1024,
			DiskSizeGB:     10,
			BootMode:       BootModeBIOS,
			VirtioDrivers:  true,
			NeedsCloudInit: false,
			Description:    "Custom configuration with minimal defaults",
		},
	}
}

// GetTemplateByID finds a template by its ID
func GetTemplateByID(id string) (*OSTemplate, error) {
	templates := GetDefaultTemplates()
	for i := range templates {
		if templates[i].ID == id {
			return &templates[i], nil
		}
	}
	return nil, fmt.Errorf("template not found: %s", id)
}
