export function VirtualMachines() {
  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold text-slate-900">Virtual Machines</h1>
        <button className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors">
          Create VM
        </button>
      </div>
      <p className="text-slate-600">Manage your virtual machines</p>
      <div className="bg-white rounded-lg shadow-sm border border-slate-200 p-8 text-center text-slate-500">
        No VMs found. Create your first VM to get started.
      </div>
    </div>
  );
}
