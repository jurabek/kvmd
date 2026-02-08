import { Outlet } from 'react-router-dom';
import { Sidebar } from './Sidebar';
import type { NavItem } from '../types';

interface LayoutProps {
  navItems: NavItem[];
}

export function Layout({ navItems }: LayoutProps) {
  return (
    <div className="min-h-screen bg-slate-50">
      <Sidebar navItems={navItems} />
      <main className="ml-64 p-6">
        <Outlet />
      </main>
    </div>
  );
}
