# Build stage for web assets
FROM node:22-alpine AS web-builder

WORKDIR /web

COPY web/package*.json ./
RUN npm ci

COPY web/ ./
RUN npm run build

# Build stage for Go binary
FROM golang:1.25-alpine AS go-builder

WORKDIR /src

# Copy go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
# Copy web assets from web-builder
COPY --from=web-builder /web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -o kvmd-api ./cmd/kvmd-api

# Runtime stage
FROM debian:bookworm-slim AS base

ARG S6_OVERLAY_VERSION=3.2.0.2
ARG TARGETARCH

# Install QEMU, libvirt, and dependencies
RUN apt-get update && apt-get install -y --no-install-recommends \
    qemu-system-x86 \
    libvirt-daemon-system \
    libvirt-clients \
    dnsmasq \
    ovmf \
    virtinst \
    xorriso \
    iproute2 \
    iptables \
    xz-utils \
    ca-certificates \
    curl \
    && rm -rf /var/lib/apt/lists/*

# Install s6-overlay v3
ADD https://github.com/just-containers/s6-overlay/releases/download/v${S6_OVERLAY_VERSION}/s6-overlay-noarch.tar.xz /tmp
RUN tar -C / -Jxpf /tmp/s6-overlay-noarch.tar.xz && rm /tmp/s6-overlay-noarch.tar.xz

ADD https://github.com/just-containers/s6-overlay/releases/download/v${S6_OVERLAY_VERSION}/s6-overlay-x86_64.tar.xz /tmp
RUN tar -C / -Jxpf /tmp/s6-overlay-x86_64.tar.xz && rm /tmp/s6-overlay-x86_64.tar.xz

# Copy Go binary from builder
COPY --from=go-builder /src/kvmd-api /usr/local/bin/kvmd-api

# Create required directories
RUN mkdir -p /var/lib/kvmd/images /var/lib/kvmd/isos /var/lib/kvmd/cloud-init

# s6 service: virtlogd
COPY rootfs/etc/s6-overlay/s6-rc.d/virtlogd/type /etc/s6-overlay/s6-rc.d/virtlogd/type
COPY rootfs/etc/s6-overlay/s6-rc.d/virtlogd/run /etc/s6-overlay/s6-rc.d/virtlogd/run
COPY rootfs/etc/s6-overlay/s6-rc.d/virtlogd/dependencies.d /etc/s6-overlay/s6-rc.d/virtlogd/dependencies.d
RUN touch /etc/s6-overlay/s6-rc.d/user/contents.d/virtlogd

# s6 service: libvirtd
COPY rootfs/etc/s6-overlay/s6-rc.d/libvirtd/type /etc/s6-overlay/s6-rc.d/libvirtd/type
COPY rootfs/etc/s6-overlay/s6-rc.d/libvirtd/run /etc/s6-overlay/s6-rc.d/libvirtd/run
COPY rootfs/etc/s6-overlay/s6-rc.d/libvirtd/dependencies.d /etc/s6-overlay/s6-rc.d/libvirtd/dependencies.d
RUN touch /etc/s6-overlay/s6-rc.d/user/contents.d/libvirtd

# s6 service: kvmd-api
COPY rootfs/etc/s6-overlay/s6-rc.d/kvmd-api/type /etc/s6-overlay/s6-rc.d/kvmd-api/type
COPY rootfs/etc/s6-overlay/s6-rc.d/kvmd-api/run /etc/s6-overlay/s6-rc.d/kvmd-api/run
COPY rootfs/etc/s6-overlay/s6-rc.d/kvmd-api/dependencies.d /etc/s6-overlay/s6-rc.d/kvmd-api/dependencies.d
RUN touch /etc/s6-overlay/s6-rc.d/user/contents.d/kvmd-api

# s6 oneshot: init-kvmd (creates default network and storage pool)
COPY rootfs/etc/s6-overlay/s6-rc.d/init-kvmd/type /etc/s6-overlay/s6-rc.d/init-kvmd/type
COPY rootfs/etc/s6-overlay/s6-rc.d/init-kvmd/up /etc/s6-overlay/s6-rc.d/init-kvmd/up
COPY rootfs/etc/s6-overlay/s6-rc.d/init-kvmd/dependencies.d /etc/s6-overlay/s6-rc.d/init-kvmd/dependencies.d
COPY rootfs/etc/s6-overlay/scripts/init-kvmd.sh /etc/s6-overlay/scripts/init-kvmd.sh
RUN chmod +x /etc/s6-overlay/scripts/init-kvmd.sh
RUN touch /etc/s6-overlay/s6-rc.d/user/contents.d/init-kvmd

EXPOSE 8080

ENTRYPOINT ["/init"]
