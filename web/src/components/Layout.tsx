import { useEffect, useState } from 'react';
import { Outlet } from 'react-router-dom';
import { Sidebar } from './Sidebar';
import { TopBar } from './TopBar';
import type { NavItem } from '../types';
import type { HostInfo } from '../lib/api';
import { api } from '../lib/api';

interface LayoutProps {
  navItems: NavItem[];
}

export function Layout({ navItems }: LayoutProps) {
  const [hostInfo, setHostInfo] = useState<HostInfo | null>(null);

  useEffect(() => {
    async function fetchHostInfo() {
      try {
        const data = await api.getHostInfo();
        setHostInfo(data);
      } catch {
        // Silently fail, TopBar will handle null state
      }
    }
    fetchHostInfo();
  }, []);

  return (
    <div className="min-h-screen bg-slate-50">
      <Sidebar navItems={navItems} />
      <main className="ml-64">
        <div className="sticky top-0 z-10 bg-slate-50 p-6 pb-0">
          <TopBar hostInfo={hostInfo} />
        </div>
        <div className="p-6">
          <Outlet />
        </div>
      </main>
    </div>
  );
}
