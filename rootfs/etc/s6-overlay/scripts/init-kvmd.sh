#!/bin/sh
set -e

# Wait for libvirtd socket to be ready
RETRIES=30
while [ $RETRIES -gt 0 ]; do
    if virsh connect qemu:///system 2>/dev/null; then
        break
    fi
    RETRIES=$((RETRIES - 1))
    sleep 1
done

if [ $RETRIES -eq 0 ]; then
    echo "init-kvmd: libvirtd not ready after 30s, skipping init"
    exit 1
fi

# Create default NAT network if not exists
if ! virsh net-info default >/dev/null 2>&1; then
    echo "init-kvmd: creating default NAT network"
    cat > /tmp/default-network.xml <<'EOF'
<network>
  <name>default</name>
  <forward mode="nat"/>
  <bridge name="virbr0" stp="on" delay="0"/>
  <ip address="192.168.122.1" netmask="255.255.255.0">
    <dhcp>
      <range start="192.168.122.2" end="192.168.122.254"/>
    </dhcp>
  </ip>
</network>
EOF
    virsh net-define /tmp/default-network.xml
    virsh net-autostart default
    virsh net-start default
    rm -f /tmp/default-network.xml
    echo "init-kvmd: default NAT network created"
else
    # Ensure network is started
    virsh net-start default 2>/dev/null || true
    echo "init-kvmd: default NAT network already exists"
fi

# Create default storage pool if not exists
if ! virsh pool-info default >/dev/null 2>&1; then
    echo "init-kvmd: creating default storage pool at /var/lib/kvmd/images"
    virsh pool-define-as default dir --target /var/lib/kvmd/images
    virsh pool-autostart default
    virsh pool-start default
    echo "init-kvmd: default storage pool created"
else
    # Ensure pool is started
    virsh pool-start default 2>/dev/null || true
    echo "init-kvmd: default storage pool already exists"
fi

# Ensure ISO directory exists
mkdir -p /var/lib/kvmd/isos

echo "init-kvmd: initialization complete"
