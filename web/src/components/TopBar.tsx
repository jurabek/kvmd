import { useEffect, useState } from 'react';
import type { HostInfo } from '../lib/api';
import { api } from '../lib/api';

interface TopBarProps {
  hostInfo: HostInfo | null;
}

export function TopBar({ hostInfo: initialHostInfo }: TopBarProps) {
  const [hostInfo, setHostInfo] = useState<HostInfo | null>(initialHostInfo);

  useEffect(() => {
    async function fetchHostInfo() {
      try {
        const data = await api.getHostInfo();
        setHostInfo(data);
      } catch {
        // Silently fail on error, last known state will remain
      }
    }

    // Initial fetch if no data
    if (!hostInfo) {
      fetchHostInfo();
    }

    // Poll every 5 seconds
    const interval = setInterval(fetchHostInfo, 5000);

    return () => clearInterval(interval);
  }, []);

  if (!hostInfo) {
    return (
      <div className="bg-white border-b border-slate-200 px-6 py-3 mb-6 rounded-lg shadow-sm">
        <div className="flex items-center gap-6">
          <div className="animate-pulse flex space-x-4">
            <div className="h-4 bg-slate-200 rounded w-32"></div>
            <div className="h-4 bg-slate-200 rounded w-32"></div>
          </div>
        </div>
      </div>
    );
  }

  const usedRam = hostInfo.total_ram_bytes - hostInfo.free_ram_bytes;
  const ramPercent = hostInfo.total_ram_bytes > 0
    ? Math.round((usedRam / hostInfo.total_ram_bytes) * 100)
    : 0;

  // CPU usage - we don't have real-time CPU usage from the API yet,
  // so showing CPU info instead
  return (
    <div className="bg-white border-b border-slate-200 px-6 py-3 mb-6 rounded-lg shadow-sm">
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-6">
          {/* CPU Info */}
          <div className="flex items-center gap-2">
            <svg className="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 3v2m6-2v2M9 19v2m6-2v2M5 9H3m2 6H3m18-6h-2m2 6h-2M7 19h10a2 2 0 002-2V7a2 2 0 00-2-2H7a2 2 0 00-2 2v10a2 2 0 002 2zM9 9h6v6H9V9z" />
            </svg>
            <span className="text-sm text-slate-600">CPU: </span>
            <span className="text-sm font-medium text-slate-800">{hostInfo.cpu_cores} cores</span>
            <span className="text-xs text-slate-500 truncate max-w-[150px]" title={hostInfo.cpu_model}>
              {hostInfo.cpu_model}
            </span>
          </div>

          <div className="h-4 w-px bg-slate-300"></div>

          {/* RAM Usage */}
          <div className="flex items-center gap-2">
            <svg className="w-5 h-5 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6V4m0 2a2 2 0 100 4m0-4a2 2 0 110 4m-6 8a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4m6 6v10m6-2a2 2 0 100-4m0 4a2 2 0 110-4m0 4v2m0-6V4" />
            </svg>
            <span className="text-sm text-slate-600">RAM: </span>
            <span className={`text-sm font-medium ${ramPercent > 80 ? 'text-red-600' : ramPercent > 60 ? 'text-yellow-600' : 'text-slate-800'}`}>
              {ramPercent}%
            </span>
            <span className="text-xs text-slate-500">
              ({formatBytes(usedRam)} / {formatBytes(hostInfo.total_ram_bytes)})
            </span>
          </div>
        </div>

        {/* Last updated indicator */}
        <div className="text-xs text-slate-400">
          Auto-refreshing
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
