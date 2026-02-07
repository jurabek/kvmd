package libvirt

import (
	"encoding/xml"
	"fmt"
)

// VMSpec defines the input parameters for generating a libvirt domain XML.
type VMSpec struct {
	Name     string
	CPU      int
	RAMBytes uint64
	DiskPath string
	ISOPath  string
	Network  string
	BootMode string // "bios" or "uefi"
}

func GenerateDomainXML(spec VMSpec) (string, error) {
	domain := domainXMLDef{
		Type: "kvm",
		Name: spec.Name,
		Memory: memoryXMLDef{
			Unit:  "bytes",
			Value: spec.RAMBytes,
		},
		VCPU: vcpuXMLDef{
			Placement: "static",
			Value:     spec.CPU,
		},
		OS:      buildOS(spec),
		Devices: buildDevices(spec),
	}

	if spec.BootMode == "uefi" {
		domain.Features = &featuresXMLDef{
			ACPI: &emptyXMLDef{},
			APIC: &emptyXMLDef{},
		}
	}

	output, err := xml.MarshalIndent(domain, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal domain xml: %w", err)
	}
	return string(output), nil
}

func buildOS(spec VMSpec) osXMLDef {
	os := osXMLDef{
		Type: osTypeXMLDef{
			Arch:    "x86_64",
			Machine: "pc-q35-8.2",
			Value:   "hvm",
		},
		Boot: bootXMLDef{Dev: "hd"},
	}

	if spec.BootMode == "uefi" {
		os.Loader = &loaderXMLDef{
			ReadOnly: "yes",
			Type:     "pflash",
			Value:    "/usr/share/OVMF/OVMF_CODE_4M.fd",
		}
		os.Nvram = &nvramXMLDef{
			Template: "/usr/share/OVMF/OVMF_VARS_4M.fd",
		}
	}

	if spec.ISOPath != "" {
		os.Boot = bootXMLDef{Dev: "cdrom"}
	}

	return os
}

func buildDevices(spec VMSpec) devicesXMLDef {
	devices := devicesXMLDef{
		Emulator: "/usr/bin/qemu-system-x86_64",
		Disks:    buildDisks(spec),
		Interfaces: []interfaceXMLDef{
			{
				Type: "network",
				Source: ifSourceXMLDef{
					Network: spec.Network,
				},
				Model: ifModelXMLDef{
					Type: "virtio",
				},
			},
		},
		Graphics: []gfxXMLDef{
			{
				Type:     "vnc",
				Port:     -1,
				AutoPort: "yes",
				Listen:   "0.0.0.0",
			},
		},
		Console: &consoleXMLDef{
			Type: "pty",
			Target: consoleTargetXMLDef{
				Type: "serial",
				Port: 0,
			},
		},
	}

	return devices
}

func buildDisks(spec VMSpec) []diskXMLDef {
	disks := []diskXMLDef{
		{
			Type:   "file",
			Device: "disk",
			Driver: diskDriverXMLDef{
				Name: "qemu",
				Type: "qcow2",
			},
			Source: diskSourceXMLDef{
				File: spec.DiskPath,
			},
			Target: diskTargetXMLDef{
				Dev: "vda",
				Bus: "virtio",
			},
		},
	}

	if spec.ISOPath != "" {
		disks = append(disks, diskXMLDef{
			Type:   "file",
			Device: "cdrom",
			Driver: diskDriverXMLDef{
				Name: "qemu",
				Type: "raw",
			},
			Source: diskSourceXMLDef{
				File: spec.ISOPath,
			},
			Target: diskTargetXMLDef{
				Dev: "sda",
				Bus: "sata",
			},
			ReadOnly: &emptyXMLDef{},
		})
	}

	return disks
}

// XML definition structs for marshaling libvirt domain XML.

type domainXMLDef struct {
	XMLName  xml.Name         `xml:"domain"`
	Type     string           `xml:"type,attr"`
	Name     string           `xml:"name"`
	Memory   memoryXMLDef     `xml:"memory"`
	VCPU     vcpuXMLDef       `xml:"vcpu"`
	OS       osXMLDef         `xml:"os"`
	Features *featuresXMLDef  `xml:"features,omitempty"`
	Devices  devicesXMLDef    `xml:"devices"`
}

type memoryXMLDef struct {
	Unit  string `xml:"unit,attr"`
	Value uint64 `xml:",chardata"`
}

type vcpuXMLDef struct {
	Placement string `xml:"placement,attr"`
	Value     int    `xml:",chardata"`
}

type osXMLDef struct {
	Type   osTypeXMLDef  `xml:"type"`
	Loader *loaderXMLDef `xml:"loader,omitempty"`
	Nvram  *nvramXMLDef  `xml:"nvram,omitempty"`
	Boot   bootXMLDef    `xml:"boot"`
}

type osTypeXMLDef struct {
	Arch    string `xml:"arch,attr"`
	Machine string `xml:"machine,attr"`
	Value   string `xml:",chardata"`
}

type loaderXMLDef struct {
	ReadOnly string `xml:"readonly,attr"`
	Type     string `xml:"type,attr"`
	Value    string `xml:",chardata"`
}

type nvramXMLDef struct {
	Template string `xml:"template,attr,omitempty"`
}

type bootXMLDef struct {
	Dev string `xml:"dev,attr"`
}

type featuresXMLDef struct {
	ACPI *emptyXMLDef `xml:"acpi,omitempty"`
	APIC *emptyXMLDef `xml:"apic,omitempty"`
}

type emptyXMLDef struct{}

type devicesXMLDef struct {
	Emulator   string           `xml:"emulator"`
	Disks      []diskXMLDef     `xml:"disk"`
	Interfaces []interfaceXMLDef `xml:"interface"`
	Graphics   []gfxXMLDef      `xml:"graphics"`
	Console    *consoleXMLDef   `xml:"console,omitempty"`
}

type diskXMLDef struct {
	Type     string           `xml:"type,attr"`
	Device   string           `xml:"device,attr"`
	Driver   diskDriverXMLDef `xml:"driver"`
	Source   diskSourceXMLDef `xml:"source"`
	Target   diskTargetXMLDef `xml:"target"`
	ReadOnly *emptyXMLDef     `xml:"readonly,omitempty"`
}

type diskDriverXMLDef struct {
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

type diskSourceXMLDef struct {
	File string `xml:"file,attr"`
}

type diskTargetXMLDef struct {
	Dev string `xml:"dev,attr"`
	Bus string `xml:"bus,attr"`
}

type interfaceXMLDef struct {
	Type   string          `xml:"type,attr"`
	Source ifSourceXMLDef  `xml:"source"`
	Model  ifModelXMLDef   `xml:"model"`
}

type ifSourceXMLDef struct {
	Network string `xml:"network,attr"`
}

type ifModelXMLDef struct {
	Type string `xml:"type,attr"`
}

type gfxXMLDef struct {
	Type     string `xml:"type,attr"`
	Port     int    `xml:"port,attr"`
	AutoPort string `xml:"autoport,attr"`
	Listen   string `xml:"listen,attr"`
}

type consoleXMLDef struct {
	Type   string              `xml:"type,attr"`
	Target consoleTargetXMLDef `xml:"target"`
}

type consoleTargetXMLDef struct {
	Type string `xml:"type,attr"`
	Port int    `xml:"port,attr"`
}
