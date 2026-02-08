export function Dashboard() {
  return (
    <div className="space-y-6">
      <h1 className="text-3xl font-bold text-slate-900">Dashboard</h1>
      <p className="text-slate-600">System overview and statistics</p>
      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
          <h2 className="text-lg font-semibold text-slate-700">Virtual Machines</h2>
          <p className="text-4xl font-bold text-blue-600 mt-2">0</p>
          <p className="text-sm text-slate-500 mt-1">Total VMs</p>
        </div>
        <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
          <h2 className="text-lg font-semibold text-slate-700">Running</h2>
          <p className="text-4xl font-bold text-green-600 mt-2">0</p>
          <p className="text-sm text-slate-500 mt-1">Active VMs</p>
        </div>
        <div className="bg-white p-6 rounded-lg shadow-sm border border-slate-200">
          <h2 className="text-lg font-semibold text-slate-700">Storage Pools</h2>
          <p className="text-4xl font-bold text-purple-600 mt-2">0</p>
          <p className="text-sm text-slate-500 mt-1">Available pools</p>
        </div>
      </div>
    </div>
  );
}
