import { Route, Routes, Navigate } from 'react-router-dom';
import { Layout } from './components/Layout';
import { Dashboard, VirtualMachines, Storage, Networks, Settings } from './pages';
import type { NavItem } from './types';

const navItems: NavItem[] = [
  { path: '/', label: 'Dashboard', icon: '' },
  { path: '/vms', label: 'Virtual Machines', icon: '' },
  { path: '/storage', label: 'Storage', icon: '' },
  { path: '/networks', label: 'Networks', icon: '' },
  { path: '/settings', label: 'Settings', icon: '' },
];

function App() {
  return (
    <Routes>
      <Route path="/" element={<Layout navItems={navItems} />}>
        <Route index element={<Dashboard />} />
        <Route path="vms" element={<VirtualMachines />} />
        <Route path="storage" element={<Storage />} />
        <Route path="networks" element={<Networks />} />
        <Route path="settings" element={<Settings />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}

export default App;
