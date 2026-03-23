import { useState } from 'react';
import { cn } from '../lib/utils';
import { ChevronDown, Plus } from 'lucide-react';

export default function Conflicts() {
  const [activeTab, setActiveTab] = useState('General');

  const tabs = ['General', 'Discovery', 'Assessment', 'Report', 'Advanced', 'Credentials'];

  return (
    <div className="max-w-6xl mx-auto bg-white rounded-lg border border-slate-200 shadow-sm min-h-[80vh] flex flex-col">
      {/* Header */}
      <div className="px-6 py-4 border-b border-slate-200 flex items-center justify-between">
        <h1 className="text-xl font-semibold text-slate-800 flex items-center gap-2">
          Resolve Conflict - Ghost Policy <span className="text-[#00558f] text-sm">#srv-sql-01</span>
        </h1>
        <div className="flex items-center gap-3">
          <button className="text-sm font-medium text-slate-600 hover:text-slate-800 px-3 py-1.5">Cancel</button>
          <button className="bg-[#00558f] hover:bg-[#004070] text-white px-4 py-1.5 rounded text-sm font-medium transition-colors shadow-sm">
            Save
          </button>
        </div>
      </div>

      <div className="flex flex-1 overflow-hidden">
        {/* Left Sidebar Tabs */}
        <div className="w-48 border-r border-slate-200 bg-slate-50/50 p-4">
          <div className="text-xs font-semibold text-slate-500 uppercase tracking-wider mb-3 px-3">Settings</div>
          <nav className="space-y-1">
            {tabs.map((tab) => (
              <button
                key={tab}
                onClick={() => setActiveTab(tab)}
                className={cn(
                  "w-full text-left px-3 py-2 rounded-md text-sm font-medium transition-colors",
                  activeTab === tab 
                    ? "bg-blue-50 text-[#00558f]" 
                    : "text-slate-600 hover:bg-slate-100 hover:text-slate-900"
                )}
              >
                {tab}
              </button>
            ))}
          </nav>
        </div>

        {/* Content Area */}
        <div className="flex-1 p-8 overflow-y-auto">
          <h2 className="text-lg font-medium text-slate-800 mb-6 border-b border-slate-200 pb-2">{activeTab}</h2>
          
          {activeTab === 'General' && (
            <div className="max-w-2xl space-y-6">
              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">
                  Name <span className="text-slate-400 font-normal ml-1 bg-slate-100 px-1 rounded">REQUIRED</span>
                </label>
                <input 
                  type="text" 
                  className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#00558f] focus:border-transparent"
                  defaultValue="LSA Protection Ghost Policy Resolution"
                />
              </div>

              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">
                  Description
                </label>
                <textarea 
                  rows={4}
                  className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#00558f] focus:border-transparent"
                  defaultValue="EDR reports ENABLED (0.85 conf), GPO reports DISABLED (0.60 conf). Swarm recommends enforcing via GPO."
                />
              </div>

              <div className="grid grid-cols-2 gap-6">
                <div>
                  <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">
                    Scanner Type
                  </label>
                  <div className="relative">
                    <select className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm appearance-none focus:outline-none focus:ring-2 focus:ring-[#00558f] bg-white">
                      <option>Cyvra Umpire Scanner</option>
                      <option>External EDR</option>
                    </select>
                    <ChevronDown className="w-4 h-4 text-slate-400 absolute right-3 top-2.5 pointer-events-none" />
                  </div>
                </div>
                <div>
                  <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">
                    Folder
                  </label>
                  <div className="relative">
                    <select className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm appearance-none focus:outline-none focus:ring-2 focus:ring-[#00558f] bg-white">
                      <option>My Resolutions</option>
                      <option>Team Inbox</option>
                    </select>
                    <ChevronDown className="w-4 h-4 text-slate-400 absolute right-3 top-2.5 pointer-events-none" />
                  </div>
                </div>
              </div>

              <div>
                <label className="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2 flex justify-between">
                  <span>Targets</span>
                  <Plus className="w-4 h-4 text-[#00558f] cursor-pointer" />
                </label>
                <textarea 
                  rows={3}
                  className="w-full border border-slate-300 rounded-md px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[#00558f] focus:border-transparent"
                  placeholder="Example: srv-sql-01, 192.168.1.1"
                  defaultValue="srv-sql-01"
                />
                <div className="mt-2">
                  <button className="text-sm text-[#00558f] hover:underline font-medium">Add File</button>
                </div>
              </div>
            </div>
          )}

          {activeTab !== 'General' && (
            <div className="text-slate-500 text-sm">
              Configuration options for {activeTab} will appear here.
            </div>
          )}
        </div>
      </div>
    </div>
  );
}
