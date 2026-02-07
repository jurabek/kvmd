package libvirt

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestGenerateDomainXML_BIOSBoot(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "test-vm",
		CPU:      2,
		RAMBytes: 2147483648,
		DiskPath: "/var/lib/kvmd/images/test-vm.qcow2",
		ISOPath:  "/var/lib/kvmd/isos/ubuntu.iso",
		Network:  "default",
		BootMode: "bios",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if domain.Type != "kvm" {
		t.Errorf("type = %q, want kvm", domain.Type)
	}
	if domain.Name != "test-vm" {
		t.Errorf("name = %q, want test-vm", domain.Name)
	}
	if domain.Memory.Value != 2147483648 {
		t.Errorf("memory = %d, want 2147483648", domain.Memory.Value)
	}
	if domain.Memory.Unit != "bytes" {
		t.Errorf("memory unit = %q, want bytes", domain.Memory.Unit)
	}
	if domain.VCPU.Value != 2 {
		t.Errorf("vcpu = %d, want 2", domain.VCPU.Value)
	}
	if domain.OS.Type.Arch != "x86_64" {
		t.Errorf("arch = %q, want x86_64", domain.OS.Type.Arch)
	}
	if domain.OS.Type.Value != "hvm" {
		t.Errorf("os type = %q, want hvm", domain.OS.Type.Value)
	}
	if domain.OS.Loader != nil {
		t.Error("BIOS mode should not have loader")
	}
	if domain.OS.Nvram != nil {
		t.Error("BIOS mode should not have nvram")
	}
	if domain.OS.Boot.Dev != "cdrom" {
		t.Errorf("boot dev = %q, want cdrom (ISO specified)", domain.OS.Boot.Dev)
	}
	if domain.Features != nil {
		t.Error("BIOS mode should not have features")
	}
}

func TestGenerateDomainXML_UEFIBoot(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "uefi-vm",
		CPU:      4,
		RAMBytes: 4294967296,
		DiskPath: "/var/lib/kvmd/images/uefi-vm.qcow2",
		Network:  "default",
		BootMode: "uefi",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if domain.Name != "uefi-vm" {
		t.Errorf("name = %q, want uefi-vm", domain.Name)
	}
	if domain.VCPU.Value != 4 {
		t.Errorf("vcpu = %d, want 4", domain.VCPU.Value)
	}
	if domain.OS.Loader == nil {
		t.Fatal("UEFI mode should have loader")
	}
	if domain.OS.Loader.Type != "pflash" {
		t.Errorf("loader type = %q, want pflash", domain.OS.Loader.Type)
	}
	if domain.OS.Loader.ReadOnly != "yes" {
		t.Errorf("loader readonly = %q, want yes", domain.OS.Loader.ReadOnly)
	}
	if !strings.Contains(domain.OS.Loader.Value, "OVMF_CODE") {
		t.Errorf("loader path = %q, should contain OVMF_CODE", domain.OS.Loader.Value)
	}
	if domain.OS.Nvram == nil {
		t.Fatal("UEFI mode should have nvram")
	}
	if !strings.Contains(domain.OS.Nvram.Template, "OVMF_VARS") {
		t.Errorf("nvram template = %q, should contain OVMF_VARS", domain.OS.Nvram.Template)
	}
	if domain.OS.Boot.Dev != "hd" {
		t.Errorf("boot dev = %q, want hd (no ISO)", domain.OS.Boot.Dev)
	}
	if domain.Features == nil {
		t.Fatal("UEFI mode should have features")
	}
	if domain.Features.ACPI == nil {
		t.Error("UEFI mode should have ACPI feature")
	}
	if domain.Features.APIC == nil {
		t.Error("UEFI mode should have APIC feature")
	}
}

func TestGenerateDomainXML_VirtioDiskAndNIC(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "virtio-test",
		CPU:      1,
		RAMBytes: 1073741824,
		DiskPath: "/var/lib/kvmd/images/virtio.qcow2",
		Network:  "default",
		BootMode: "bios",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if len(domain.Devices.Disks) != 1 {
		t.Fatalf("disks count = %d, want 1", len(domain.Devices.Disks))
	}
	disk := domain.Devices.Disks[0]
	if disk.Type != "file" {
		t.Errorf("disk type = %q, want file", disk.Type)
	}
	if disk.Device != "disk" {
		t.Errorf("disk device = %q, want disk", disk.Device)
	}
	if disk.Driver.Name != "qemu" {
		t.Errorf("disk driver name = %q, want qemu", disk.Driver.Name)
	}
	if disk.Driver.Type != "qcow2" {
		t.Errorf("disk driver type = %q, want qcow2", disk.Driver.Type)
	}
	if disk.Target.Bus != "virtio" {
		t.Errorf("disk bus = %q, want virtio", disk.Target.Bus)
	}
	if disk.Target.Dev != "vda" {
		t.Errorf("disk dev = %q, want vda", disk.Target.Dev)
	}
	if disk.Source.File != spec.DiskPath {
		t.Errorf("disk source = %q, want %q", disk.Source.File, spec.DiskPath)
	}

	if len(domain.Devices.Interfaces) != 1 {
		t.Fatalf("interfaces count = %d, want 1", len(domain.Devices.Interfaces))
	}
	iface := domain.Devices.Interfaces[0]
	if iface.Type != "network" {
		t.Errorf("iface type = %q, want network", iface.Type)
	}
	if iface.Source.Network != "default" {
		t.Errorf("iface network = %q, want default", iface.Source.Network)
	}
	if iface.Model.Type != "virtio" {
		t.Errorf("iface model = %q, want virtio", iface.Model.Type)
	}
}

func TestGenerateDomainXML_VNCAutoPort(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "vnc-test",
		CPU:      1,
		RAMBytes: 1073741824,
		DiskPath: "/var/lib/kvmd/images/vnc.qcow2",
		Network:  "default",
		BootMode: "bios",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if len(domain.Devices.Graphics) != 1 {
		t.Fatalf("graphics count = %d, want 1", len(domain.Devices.Graphics))
	}
	gfx := domain.Devices.Graphics[0]
	if gfx.Type != "vnc" {
		t.Errorf("graphics type = %q, want vnc", gfx.Type)
	}
	if gfx.Port != -1 {
		t.Errorf("graphics port = %d, want -1", gfx.Port)
	}
	if gfx.AutoPort != "yes" {
		t.Errorf("graphics autoport = %q, want yes", gfx.AutoPort)
	}
	if gfx.Listen != "0.0.0.0" {
		t.Errorf("graphics listen = %q, want 0.0.0.0", gfx.Listen)
	}
}

func TestGenerateDomainXML_WithISO(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "iso-test",
		CPU:      2,
		RAMBytes: 2147483648,
		DiskPath: "/var/lib/kvmd/images/iso-test.qcow2",
		ISOPath:  "/var/lib/kvmd/isos/debian.iso",
		Network:  "default",
		BootMode: "bios",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if len(domain.Devices.Disks) != 2 {
		t.Fatalf("disks count = %d, want 2", len(domain.Devices.Disks))
	}

	hd := domain.Devices.Disks[0]
	if hd.Device != "disk" {
		t.Errorf("first disk device = %q, want disk", hd.Device)
	}
	if hd.Driver.Type != "qcow2" {
		t.Errorf("first disk format = %q, want qcow2", hd.Driver.Type)
	}
	if hd.Target.Bus != "virtio" {
		t.Errorf("first disk bus = %q, want virtio", hd.Target.Bus)
	}

	cdrom := domain.Devices.Disks[1]
	if cdrom.Device != "cdrom" {
		t.Errorf("second disk device = %q, want cdrom", cdrom.Device)
	}
	if cdrom.Driver.Type != "raw" {
		t.Errorf("cdrom format = %q, want raw", cdrom.Driver.Type)
	}
	if cdrom.Target.Bus != "sata" {
		t.Errorf("cdrom bus = %q, want sata", cdrom.Target.Bus)
	}
	if cdrom.Source.File != spec.ISOPath {
		t.Errorf("cdrom source = %q, want %q", cdrom.Source.File, spec.ISOPath)
	}
	if cdrom.ReadOnly == nil {
		t.Error("cdrom should be readonly")
	}
}

func TestGenerateDomainXML_WithoutISO(t *testing.T) {
	t.Parallel()

	spec := VMSpec{
		Name:     "no-iso",
		CPU:      1,
		RAMBytes: 1073741824,
		DiskPath: "/var/lib/kvmd/images/no-iso.qcow2",
		Network:  "default",
		BootMode: "bios",
	}

	result, err := GenerateDomainXML(spec)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var domain domainXMLDef
	if err := xml.Unmarshal([]byte(result), &domain); err != nil {
		t.Fatalf("invalid xml: %v", err)
	}

	if len(domain.Devices.Disks) != 1 {
		t.Fatalf("disks count = %d, want 1", len(domain.Devices.Disks))
	}
	if domain.Devices.Disks[0].Device != "disk" {
		t.Errorf("disk device = %q, want disk", domain.Devices.Disks[0].Device)
	}
	if domain.OS.Boot.Dev != "hd" {
		t.Errorf("boot dev = %q, want hd", domain.OS.Boot.Dev)
	}
}

func TestGenerateDomainXML_ValidXML(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		spec VMSpec
	}{
		{
			name: "bios with iso",
			spec: VMSpec{
				Name:     "bios-iso",
				CPU:      2,
				RAMBytes: 2147483648,
				DiskPath: "/var/lib/kvmd/images/test.qcow2",
				ISOPath:  "/var/lib/kvmd/isos/ubuntu.iso",
				Network:  "default",
				BootMode: "bios",
			},
		},
		{
			name: "uefi without iso",
			spec: VMSpec{
				Name:     "uefi-niso",
				CPU:      4,
				RAMBytes: 8589934592,
				DiskPath: "/var/lib/kvmd/images/uefi.qcow2",
				Network:  "br0",
				BootMode: "uefi",
			},
		},
		{
			name: "uefi with iso",
			spec: VMSpec{
				Name:     "uefi-iso",
				CPU:      8,
				RAMBytes: 17179869184,
				DiskPath: "/var/lib/kvmd/images/big.qcow2",
				ISOPath:  "/var/lib/kvmd/isos/win11.iso",
				Network:  "default",
				BootMode: "uefi",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			result, err := GenerateDomainXML(tt.spec)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == "" {
				t.Fatal("result should not be empty")
			}

			var domain domainXMLDef
			if err := xml.Unmarshal([]byte(result), &domain); err != nil {
				t.Fatalf("invalid xml: %v", err)
			}
			if domain.Name != tt.spec.Name {
				t.Errorf("name = %q, want %q", domain.Name, tt.spec.Name)
			}
		})
	}
}
