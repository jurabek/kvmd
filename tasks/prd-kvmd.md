# PRD: kvmd -- KVM Docker Manager for Unraid

## Introduction

kvmd is a single Docker container that runs libvirt/QEMU/KVM inside it and exposes a modern web UI for managing virtual machines. It runs alongside Unraid's built-in VM Manager as an alternative interface, targeting users who want a Proxmox-like experience from a Docker container on their Unraid server.

The container bundles libvirtd, QEMU, a Go API server, and a React frontend into one image. Users run `docker compose up` and get full VM lifecycle management via browser.

## Goals

- Single `docker compose up` deploys entire KVM management stack
- Modern web UI comparable to Proxmox for VM lifecycle management
- noVNC and SPICE console access in browser
- VM creation with OS templates and sensible defaults
- Both NAT and bridge networking (Unraid br0)
- GPU/PCIe passthrough support with IOMMU group detection
- Storage management: disk images, ISO library, snapshots
- Runs on Unraid with minimal host configuration

## User Stories

### US-001: Container Foundation
**Description:** As a user, I want to run a single Docker container that starts libvirtd and all dependencies so that I have a working KVM hypervisor without host-level setup.

**Acceptance Criteria:**
- [ ] Debian bookworm-slim base with qemu-system, libvirt-daemon, dnsmasq, ovmf
- [ ] s6-overlay supervises libvirtd, virtlogd, kvmd-api
- [ ] `virsh list` works inside container
- [ ] Container starts with `--device /dev/kvm --cap-add NET_ADMIN --cap-add SYS_ADMIN`
- [ ] No `--privileged` required for basic VM operations
- [ ] Default NAT network (virbr0) created on first boot
- [ ] Default storage pool (/var/lib/kvmd/images) created on first boot

### US-002: Host Info API
**Description:** As a user, I want to see host hardware info so that I know available resources for VMs.

**Acceptance Criteria:**
- [ ] `GET /api/host` returns CPU model, core count, total/available RAM
- [ ] Returns libvirt version and QEMU version
- [ ] Returns KVM capability status
- [ ] Returns storage pool usage (total/used/free)

### US-003: VM Lifecycle API
**Description:** As a user, I want to create, start, stop, and delete VMs via API so that the frontend can manage VMs.

**Acceptance Criteria:**
- [ ] `GET /api/vms` lists all VMs with name, state, CPU, RAM, VNC port
- [ ] `POST /api/vms` creates VM from JSON spec (name, cpu, ram, disk size, iso, network, boot mode)
- [ ] `GET /api/vms/:id` returns full VM detail including disk paths, network interfaces, IP addresses
- [ ] `POST /api/vms/:id/start` starts a stopped VM
- [ ] `POST /api/vms/:id/stop` gracefully shuts down (ACPI)
- [ ] `POST /api/vms/:id/force-stop` force destroys
- [ ] `POST /api/vms/:id/reboot` reboots
- [ ] `POST /api/vms/:id/pause` pauses
- [ ] `POST /api/vms/:id/resume` resumes
- [ ] `DELETE /api/vms/:id` undefines VM, optionally deletes disk images
- [ ] All endpoints return proper HTTP status codes and error messages

### US-004: Storage API
**Description:** As a user, I want to manage storage pools, disk images, and ISOs via API.

**Acceptance Criteria:**
- [ ] `GET /api/storage/pools` lists pools with capacity/used/free
- [ ] `POST /api/storage/pools` creates directory-based pool
- [ ] `GET /api/storage/volumes` lists volumes in a pool
- [ ] `POST /api/storage/volumes` creates qcow2 volume with specified size
- [ ] `DELETE /api/storage/volumes/:name` deletes a volume
- [ ] `POST /api/storage/isos/upload` accepts multipart ISO upload with progress
- [ ] `POST /api/storage/isos/download` downloads ISO from URL (async with progress)
- [ ] `GET /api/storage/isos` lists available ISOs

### US-005: Network API
**Description:** As a user, I want to create and manage virtual networks.

**Acceptance Criteria:**
- [ ] `GET /api/networks` lists networks with type (NAT/bridge), subnet, DHCP range, active status
- [ ] `POST /api/networks` creates NAT or bridge network
- [ ] `DELETE /api/networks/:name` removes network
- [ ] `GET /api/networks/:name/leases` shows DHCP leases
- [ ] Bridge network supports attaching to host br0 (Unraid)

### US-006: Console API and noVNC
**Description:** As a user, I want to access VM console in browser via noVNC or SPICE.

**Acceptance Criteria:**
- [ ] `GET /api/vms/:id/console` returns WebSocket URL and connection type (vnc/spice)
- [ ] websockify proxies VNC connections from browser to QEMU VNC server
- [ ] noVNC client embedded in frontend connects via returned WebSocket URL
- [ ] SPICE HTML5 client available as alternative for VMs configured with SPICE
- [ ] Console works with fullscreen toggle
- [ ] Ctrl+Alt+Del can be sent via button

### US-007: Snapshot API
**Description:** As a user, I want to create and manage VM snapshots.

**Acceptance Criteria:**
- [ ] `GET /api/vms/:id/snapshots` lists snapshots with name, timestamp, state
- [ ] `POST /api/vms/:id/snapshots` creates snapshot (name, description)
- [ ] `POST /api/vms/:id/snapshots/:name/revert` reverts to snapshot
- [ ] `DELETE /api/vms/:id/snapshots/:name` deletes snapshot

### US-008: WebSocket Events
**Description:** As a user, I want real-time updates when VM state changes.

**Acceptance Criteria:**
- [ ] `GET /api/ws` upgrades to WebSocket connection
- [ ] Emits events: vm.state_changed, vm.created, vm.deleted
- [ ] Emits progress events: iso.upload.progress, iso.download.progress
- [ ] Frontend reconnects automatically on disconnect

### US-009: Frontend Layout and Dashboard
**Description:** As a user, I want a modern web dashboard showing system overview.

**Acceptance Criteria:**
- [ ] Sidebar navigation: Dashboard, Virtual Machines, Storage, Networks, Settings
- [ ] Top bar shows host CPU and RAM usage (live updating)
- [ ] Dashboard shows VM count by state (running/stopped/paused)
- [ ] Dashboard shows CPU, RAM, storage usage gauges
- [ ] Dark and light theme support
- [ ] Verify in browser using dev-browser skill

### US-010: VM List Page
**Description:** As a user, I want to see all VMs in a table with quick actions.

**Acceptance Criteria:**
- [ ] Table columns: name, state (with color badge), OS, CPUs, RAM, IP, actions
- [ ] Action buttons: start, stop, console, delete (with confirmation)
- [ ] Search/filter by name
- [ ] Bulk select and bulk start/stop
- [ ] State badges update in real-time via WebSocket
- [ ] Verify in browser using dev-browser skill

### US-011: VM Create Wizard
**Description:** As a user, I want a step-by-step form to create VMs with OS templates providing sensible defaults.

**Acceptance Criteria:**
- [ ] Step 1: Name + OS template selection (Ubuntu, Debian, Windows 10/11, Fedora, custom)
- [ ] OS template auto-fills: CPU count, RAM, disk size, boot mode (BIOS/UEFI), VirtIO drivers
- [ ] Step 2: CPU and RAM configuration (sliders with min/max)
- [ ] Step 3: Disk -- size, format (qcow2), storage pool selection
- [ ] Step 4: Network -- select network (NAT/bridge), NIC model (virtio)
- [ ] Step 5: Boot -- select ISO, boot order, UEFI/BIOS toggle
- [ ] Step 6: Review and create
- [ ] User can override any template default
- [ ] Verify in browser using dev-browser skill

### US-012: VM Detail Page
**Description:** As a user, I want a detail view of a single VM showing config, hardware, and snapshots.

**Acceptance Criteria:**
- [ ] Overview tab: state, uptime, CPU/RAM usage, IP addresses, VNC button
- [ ] Hardware tab: CPU, RAM, disks, NICs, boot order, display type -- all editable (when stopped)
- [ ] Snapshots tab: list, create, revert, delete
- [ ] Console tab: embedded noVNC/SPICE viewer
- [ ] Verify in browser using dev-browser skill

### US-013: Console View
**Description:** As a user, I want an embedded VNC/SPICE console in the browser.

**Acceptance Criteria:**
- [ ] noVNC canvas renders VM display
- [ ] SPICE HTML5 client as alternative when VM uses SPICE
- [ ] Fullscreen toggle button
- [ ] Send Ctrl+Alt+Del button
- [ ] Clipboard sync (copy/paste between host and VM via SPICE)
- [ ] Connection status indicator (connected/disconnected/connecting)
- [ ] Verify in browser using dev-browser skill

### US-014: Storage Page
**Description:** As a user, I want to manage storage pools, disk images, and ISOs.

**Acceptance Criteria:**
- [ ] Storage pools list with capacity bar
- [ ] Create new directory pool
- [ ] Volume list per pool with size, format, allocation
- [ ] Create new qcow2 volume
- [ ] Delete volume (with confirmation)
- [ ] ISO library tab: list, upload (drag-drop with progress bar), download from URL
- [ ] Verify in browser using dev-browser skill

### US-015: Network Page
**Description:** As a user, I want to manage virtual networks.

**Acceptance Criteria:**
- [ ] Network list with type, subnet, DHCP range, status, VM count
- [ ] Create NAT network (name, subnet, DHCP range)
- [ ] Create bridge network (name, host bridge interface)
- [ ] Delete network (with confirmation, blocked if VMs attached)
- [ ] DHCP leases view per network
- [ ] Verify in browser using dev-browser skill

### US-016: Bridge Networking for Unraid
**Description:** As a user, I want VMs to get real LAN IPs via Unraid's br0 bridge.

**Acceptance Criteria:**
- [ ] Bridge network type connects VMs to host br0
- [ ] VMs get DHCP from LAN router
- [ ] VMs reachable from other LAN devices
- [ ] Works with Unraid's default network configuration

### US-017: NAT Networking
**Description:** As a user, I want isolated VMs with NAT networking.

**Acceptance Criteria:**
- [ ] Default virbr0 network with NAT
- [ ] dnsmasq provides DHCP to VMs (configurable range)
- [ ] VMs can reach internet via NAT
- [ ] Port forwarding rules configurable via API and UI

### US-018: GPU Passthrough
**Description:** As a user, I want to pass through GPUs and PCIe devices to VMs.

**Acceptance Criteria:**
- [ ] `GET /api/host/iommu` lists IOMMU groups with devices
- [ ] `GET /api/host/pci` lists PCI devices with driver binding status
- [ ] UI shows available PCIe devices grouped by IOMMU group
- [ ] User can attach PCI device to VM (adds vfio-pci XML to domain)
- [ ] Warning shown when IOMMU group contains multiple devices
- [ ] Container must be started with `/dev/vfio/*` devices mapped
- [ ] For NVIDIA: auto-adds `kvm=off,hv_vendor_id=null` to CPU flags

### US-019: ISO Management
**Description:** As a user, I want to upload and manage ISO images.

**Acceptance Criteria:**
- [ ] Upload ISO via drag-drop or file picker (multipart, with progress)
- [ ] Download ISO from URL (async, with progress via WebSocket)
- [ ] List ISOs with name, size, date
- [ ] Delete ISO (blocked if mounted by any VM)

### US-020: Cloud-init Support
**Description:** As a user, I want to provide cloud-init config for automated VM provisioning.

**Acceptance Criteria:**
- [ ] VM create wizard has optional cloud-init section
- [ ] User can set: hostname, user, password/SSH key, network config
- [ ] Backend generates cloud-init seed ISO (meta-data + user-data)
- [ ] Seed ISO attached as secondary CD-ROM to VM
- [ ] Works with Ubuntu/Debian/Fedora cloud images

### US-021: VM Templates
**Description:** As a user, I want to save VM configs as templates and clone from them.

**Acceptance Criteria:**
- [ ] "Save as template" action on VM detail page
- [ ] Template stores: CPU, RAM, disk size, network, boot config, OS type
- [ ] "Clone from template" creates new VM with template settings
- [ ] User can edit cloned VM before creation
- [ ] Templates listed in VM create wizard as starting point

### US-022: Settings Page
**Description:** As a user, I want to see container and libvirt configuration.

**Acceptance Criteria:**
- [ ] Shows libvirt version, QEMU version, KVM status
- [ ] Shows container resource limits
- [ ] Shows log output (last 100 lines, auto-scroll)
- [ ] Shows connected devices (/dev/kvm, /dev/vfio/*, etc.)
- [ ] Verify in browser using dev-browser skill

## Functional Requirements

- FR-1: Container runs libvirtd, virtlogd, and Go API server via s6-overlay process supervisor
- FR-2: Go API server connects to libvirt via local unix socket (`/var/run/libvirt/libvirt-sock`)
- FR-3: All VM operations go through libvirt API (no direct QEMU invocation)
- FR-4: Frontend is a React SPA embedded in Go binary via `embed.FS`
- FR-5: noVNC client connects to QEMU VNC via websockify WebSocket proxy
- FR-6: SPICE HTML5 client connects to QEMU SPICE via WebSocket proxy
- FR-7: Default NAT network (virbr0) created on first container start
- FR-8: Default storage pool (/var/lib/kvmd/images) created on first container start
- FR-9: ISO library stored at /var/lib/kvmd/isos
- FR-10: VM XML configs persisted in libvirt's default location (/etc/libvirt/qemu/)
- FR-11: UEFI boot via OVMF firmware (/usr/share/OVMF/)
- FR-12: WebSocket endpoint provides real-time VM state change events
- FR-13: OS templates provide sensible defaults (CPU, RAM, disk, boot mode) per OS type
- FR-14: GPU passthrough requires /dev/vfio/* devices mapped into container
- FR-15: Bridge networking attaches VM NIC directly to host bridge (br0)
- FR-16: Cloud-init seed ISOs generated at /var/lib/kvmd/cloud-init/

## Non-Goals

- No authentication/authorization (v1)
- No multi-host/cluster management -- local container only
- No live migration between hosts
- No built-in backup scheduling (snapshots only)
- No integration with Unraid's built-in VM Manager
- No Kubernetes/KubeVirt integration
- No VPN/overlay networking
- No Windows unattended install automation
- No API rate limiting or quotas

## Technical Considerations

- **Base image**: Debian bookworm-slim (best libvirt/QEMU packaging)
- **Process supervisor**: s6-overlay v3 (lightweight, container-native)
- **Backend**: Go 1.22+, chi router, `digitalocean/go-libvirt` or `libvirt/libvirt-go-module`
- **Frontend**: React 18, TypeScript, Vite, Tailwind CSS
- **Console**: noVNC 1.4+ and spice-html5
- **UEFI**: OVMF (edk2-ovmf package)
- **Networking**: dnsmasq for DHCP, iptables for NAT
- **VNC proxy**: websockify (Python or Go reimplementation)
- **Unraid**: Custom kernel with KVM modules; br0 is default bridge; Docker path typically /mnt/user/appdata/
- **Container size**: Target <500MB compressed image

## Success Metrics

- Container starts and is usable within 10 seconds
- VM creation from template to running in under 30 seconds
- noVNC console connects in under 2 seconds
- Web UI loads in under 1 second
- Zero host-level configuration required beyond Docker run command

## Open Questions

- Which Go libvirt binding? use `digitalocean/go-libvirt` (pure Go, no CGo)
- websockify in Python (standard) or Go reimplementation (single binary)? Let use single binary for now
- Should VM XML be editable via raw XML editor in UI? for now no but In the future it should be editable via a UI
- VirtIO drivers ISO auto-download for Windows VMs? use `virtio-win` project
- Unraid Community Apps template creation -- separate task or part of v1? not yet
