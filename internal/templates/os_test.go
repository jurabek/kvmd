package templates

import "testing"

func TestGetDefaultTemplates(t *testing.T) {
	templates := GetDefaultTemplates()

	if len(templates) != 7 {
		t.Fatalf("expected 7 templates, got %d", len(templates))
	}

	// Verify Ubuntu template
	ubuntu := templates[0]
	if ubuntu.ID != "ubuntu-24.04" {
		t.Errorf("expected ID ubuntu-24.04, got %s", ubuntu.ID)
	}
	if ubuntu.CPUCount != 2 {
		t.Errorf("expected CPUCount 2, got %d", ubuntu.CPUCount)
	}
	if ubuntu.RAMMB != 2048 {
		t.Errorf("expected RAMMB 2048, got %d", ubuntu.RAMMB)
	}
	if ubuntu.DiskSizeGB != 20 {
		t.Errorf("expected DiskSizeGB 20, got %d", ubuntu.DiskSizeGB)
	}
	if ubuntu.BootMode != BootModeUEFI {
		t.Errorf("expected BootMode %s, got %s", BootModeUEFI, ubuntu.BootMode)
	}
	if !ubuntu.VirtioDrivers {
		t.Error("expected VirtioDrivers true for Ubuntu")
	}
	if !ubuntu.NeedsCloudInit {
		t.Error("expected NeedsCloudInit true for Ubuntu")
	}

	// Verify Windows 11 template
	win11 := templates[3]
	if win11.ID != "windows-11" {
		t.Errorf("expected ID windows-11, got %s", win11.ID)
	}
	if win11.CPUCount != 4 {
		t.Errorf("expected CPUCount 4, got %d", win11.CPUCount)
	}
	if win11.RAMMB != 8192 {
		t.Errorf("expected RAMMB 8192, got %d", win11.RAMMB)
	}
	if win11.BootMode != BootModeUEFI {
		t.Errorf("expected BootMode %s, got %s", BootModeUEFI, win11.BootMode)
	}
	if win11.VirtioDrivers {
		t.Error("expected VirtioDrivers false for Windows (needs virtio-win ISO)")
	}

	// Verify Custom template
	custom := templates[6]
	if custom.ID != "custom" {
		t.Errorf("expected ID custom, got %s", custom.ID)
	}
	if custom.CPUCount != 1 {
		t.Errorf("expected CPUCount 1, got %d", custom.CPUCount)
	}
	if custom.RAMMB != 1024 {
		t.Errorf("expected RAMMB 1024, got %d", custom.RAMMB)
	}
	if custom.BootMode != BootModeBIOS {
		t.Errorf("expected BootMode %s, got %s", BootModeBIOS, custom.BootMode)
	}
}

func TestGetTemplateByID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "ubuntu template", id: "ubuntu-24.04", wantErr: false},
		{name: "windows 11", id: "windows-11", wantErr: false},
		{name: "custom", id: "custom", wantErr: false},
		{name: "not found", id: "nonexistent", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpl, err := GetTemplateByID(tt.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetTemplateByID() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && tmpl.ID != tt.id {
				t.Errorf("got ID %s, want %s", tmpl.ID, tt.id)
			}
		})
	}
}
