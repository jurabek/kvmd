import { useEffect, useState } from 'react';
import type { HostInfo, VM } from '../lib/api';
import { api } from '../lib/api';

interface VMStats {
  total: number;
  running: number;
  stopped: number;
  paused: number;
}

function Gauge({ value, max, label, color }: { value: number; max: number; label: string; color: 'blue' | 'green' | 'purple' }) {
  const percentage = max > 0 ? Math.round((value / max) * 100) : 0;
  const colorClasses = {
    blue: 'bg-blue-500',
    green: 'bg-green-500',
    purple: 'bg-purple-500',
  };

  return (
    <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
      <h2 className="text-lg font-semibold text-slate-700 mb-4">{label}</h2>
      <div className="relative pt-1">
        <div className="flex items-center justify-between mb-2">
          <span className="text-sm text-slate-600">Usage</span>
          <span className="text-sm font-semibold text-slate-700">{percentage}%</span>
        </div>
        <div className="overflow-hidden h-3 text-xs flex rounded bg-slate-200">
          <div
            style={{ width: `${percentage}%` }}
            className={`shadow-none flex flex-col text-center whitespace-nowrap text-white justify-center ${colorClasses[color]} transition-all duration-500`}
          />
        </div>
        <div className="flex justify-between mt-2 text-xs text-slate-500">
          <span>{formatBytes(value)} used</span>
          <span>{formatBytes(max)} total</span>
        </div>
      </div>
    </div>
  );
}

function formatBytes(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  let value = bytes;
  let unitIndex = 0;
  while (value >= 1024 && unitIndex < units.length - 1) {
    value /= 1024;
    unitIndex++;
  }
  return `${value.toFixed(1)} ${units[unitIndex]}`;
}

export function Dashboard() {
  const [hostInfo, setHostInfo] = useState<HostInfo | null>(null);
  const [vms, setVMs] = useState<VM[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    async function loadData() {
      try {
        setLoading(true);
        const [hostData, vmsData] = await Promise.all([
          api.getHostInfo(),
          api.listVMs(),
        ]);
        setHostInfo(hostData);
        setVMs(vmsData);
        setError(null);
      } catch (e) {
        setError(e instanceof Error ? e.message : 'Failed to load dashboard data');
      } finally {
        setLoading(false);
      }
    }
    loadData();
  }, []);

  const vmStats: VMStats = vms.reduce(
    (acc, vm) => {
      acc.total++;
      if (vm.state === 'running') acc.running++;
      else if (vm.state === 'stopped' || vm.state === 'shutoff') acc.stopped++;
      else if (vm.state === 'paused') acc.paused++;
      return acc;
    },
    { total: 0, running: 0, stopped: 0, paused: 0 }
  );

  const totalStorage = hostInfo?.storage_pools.reduce((sum, pool) => sum + pool.capacity_bytes, 0) ?? 0;
  const usedStorage = hostInfo?.storage_pools.reduce((sum, pool) => sum + pool.allocation_bytes, 0) ?? 0;
  const usedRam = hostInfo ? hostInfo.total_ram_bytes - hostInfo.free_ram_bytes : 0;

  if (loading) {
    return (
      <div className="space-y-6">
        <h1 className="text-3xl font-bold text-slate-900">Dashboard</h1>
        <div className="flex items-center justify-center py-12">
          <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600" />
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="space-y-6">
        <h1 className="text-3xl font-bold text-slate-900">Dashboard</h1>
        <div className="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded">
          {error}
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-slate-900">Dashboard</h1>
      <p className="text-slate-600">System overview and statistics</p>

      {/* System Resources */}
      <div>
        <h2 className="text-xl font-semibold text-slate-800 mb-4">System Resources</h2>
        <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
          <Gauge
            value={usedRam}
            max={hostInfo?.total_ram_bytes ?? 1}
            label="Memory"
            color="blue"
          />
          <Gauge
            value={usedStorage}
            max={totalStorage}
            label="Storage"
            color="green"
          />
          <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
            <h2 className="text-lg font-semibold text-slate-700 mb-4">CPU</h2>
            <div className="flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-600">Model</p>
                <p className="text-sm font-medium text-slate-800 truncate max-w-[150px]" title={hostInfo?.cpu_model}>
                  {hostInfo?.cpu_model ?? 'Unknown'}
                </p>
              </div>
              <div className="text-right">
                <p className="text-sm text-slate-600">Cores</p>
                <p className="text-2xl font-bold text-slate-800">{hostInfo?.cpu_cores ?? 0}</p>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* VM Statistics */}
      <div>
        <h2 className="text-xl font-semibold text-slate-800 mb-4">Virtual Machines</h2>
        <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
          <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
            <p className="text-sm text-slate-600">Total VMs</p>
            <p className="text-3xl font-bold text-blue-600 mt-2">{vmStats.total}</p>
          </div>
          <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
            <p className="text-sm text-slate-600">Running</p>
            <p className="text-3xl font-bold text-green-600 mt-2">{vmStats.running}</p>
          </div>
          <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
            <p className="text-sm text-slate-600">Stopped</p>
            <p className="text-3xl font-bold text-slate-400 mt-2">{vmStats.stopped}</p>
          </div>
          <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
            <p className="text-sm text-slate-600">Paused</p>
            <p className="text-3xl font-bold text-yellow-600 mt-2">{vmStats.paused}</p>
          </div>
        </div>
      </div>

      {/* Storage Pools */}
      {hostInfo?.storage_pools && hostInfo.storage_pools.length > 0 && (
        <div>
          <h2 className="text-xl font-semibold text-slate-800 mb-4">Storage Pools</h2>
          <div className="bg-white rounded-lg shadow-sm border border-slate-200 overflow-hidden">
            <table className="min-w-full divide-y divide-slate-200">
              <thead className="bg-slate-50">
                <tr>
                  <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Name</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Capacity</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Used</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Free</th>
                  <th className="px-6 py-3 text-left text-xs font-medium text-slate-500 uppercase tracking-wider">Usage</th>
                </tr>
              </thead>
              <tbody className="bg-white divide-y divide-slate-200">
                {hostInfo.storage_pools.map((pool) => {
                  const usagePercent = pool.capacity_bytes > 0 ? Math.round((pool.allocation_bytes / pool.capacity_bytes) * 100) : 0;
                  return (
                    <tr key={pool.name}>
                      <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-slate-900">{pool.name}</td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-slate-600">{formatBytes(pool.capacity_bytes)}</td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-slate-600">{formatBytes(pool.allocation_bytes)}</td>
                      <td className="px-6 py-4 whitespace-nowrap text-sm text-slate-600">{formatBytes(pool.available_bytes)}</td>
                      <td className="px-6 py-4 whitespace-nowrap">
                        <div className="flex items-center">
                          <div className="w-24 bg-slate-200 rounded-full h-2 mr-2">
                            <div
                              className={`h-2 rounded-full ${
                                usagePercent > 80 ? 'bg-red-500' : usagePercent > 60 ? 'bg-yellow-500' : 'bg-green-500'
                              }`}
                              style={{ width: `${usagePercent}%` }}
                            />
                          </div>
                          <span className="text-sm text-slate-600">{usagePercent}%</span>
                        </div>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
