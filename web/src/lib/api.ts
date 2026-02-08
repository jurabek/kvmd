const API_BASE = '/api';

export interface VM {
  name: string;
  uuid: string;
  state: 'running' | 'stopped' | 'paused' | 'shutoff';
  cpu_count: number;
  ram_bytes: number;
  vnc_port: number;
}

export interface HostInfo {
  cpu_model: string;
  cpu_cores: number;
  ram_total: number;
  ram_free: number;
  libvirt_version: string;
  qemu_version: string;
  kvm_enabled: boolean;
  storage_pools: Array<{
    name: string;
    capacity: number;
    used: number;
    free: number;
  }>;
}

export interface OSTemplate {
  id: string;
  name: string;
  os_type: string;
  cpu_count: number;
  ram_mb: number;
  disk_size_gb: number;
  boot_mode: 'bios' | 'uefi';
  virtio_drivers: boolean;
  needs_cloud_init: boolean;
  description: string;
}

export interface ApiError {
  status: number;
  message: string;
}

async function fetchAPI<T>(endpoint: string, options?: RequestInit): Promise<T> {
  const url = `${API_BASE}${endpoint}`;
  const response = await fetch(url, {
    headers: {
      'Content-Type': 'application/json',
      ...options?.headers,
    },
    ...options,
  });

  if (!response.ok) {
    let message = 'An error occurred';
    try {
      const data = await response.json();
      message = data.error || message;
    } catch {
      message = response.statusText || message;
    }
    const error: ApiError = { status: response.status, message };
    throw error;
  }

  // For 204 No Content, return empty object
  if (response.status === 204) {
    return {} as T;
  }

  return response.json();
}

export const api = {
  // Health
  health: () => fetchAPI<{ status: string }>('/health'),

  // Host
  getHostInfo: () => fetchAPI<HostInfo>('/host'),

  // VMs
  listVMs: () => fetchAPI<VM[]>('/vms'),
  getVM: (id: string) => fetchAPI<VM>(`/vms/${id}`),

  // Templates
  getTemplates: () => fetchAPI<OSTemplate[]>('/templates'),
};

export default api;
