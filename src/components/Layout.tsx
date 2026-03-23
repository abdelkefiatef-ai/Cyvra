import { Link, Outlet, useLocation } from 'react-router-dom';
import { 
  LayoutDashboard, 
  ShieldAlert, 
  Server, 
  Settings, 
  Search, 
  Bell, 
  HelpCircle, 
  Menu,
  ChevronRight,
  PlayCircle
} from 'lucide-react';
import { cn } from '../lib/utils';

export default function Layout() {
  const location = useLocation();

  const navItems = [
    { icon: LayoutDashboard, label: 'Dashboard', path: '/' },
    { icon: Server, label: 'Assets', path: '/assets' },
    { icon: ShieldAlert, label: 'Conflicts', path: '/conflicts' },
    { icon: Search, label: 'Remediation', path: '/remediation' },
    { icon: PlayCircle, label: 'Simulation', path: '/simulation' },
    { icon: Settings, label: 'Settings', path: '/settings' },
  ];

  return (
    <div className="flex h-screen bg-[#f8f9fa] font-sans text-slate-800">
      {/* Sidebar */}
      <aside className="w-16 flex flex-col items-center py-4 bg-white border-r border-slate-200 shadow-sm z-10">
        <div className="mb-8 text-[#00558f] cursor-pointer">
          <Menu className="w-6 h-6" />
        </div>
        <nav className="flex flex-col gap-4 w-full">
          {navItems.map((item) => {
            const isActive = location.pathname === item.path;
            return (
              <Link
                key={item.path}
                to={item.path}
                className={cn(
                  "relative flex items-center justify-center w-full h-12 group transition-colors",
                  isActive ? "text-[#00558f]" : "text-slate-500 hover:text-[#00558f]"
                )}
                title={item.label}
              >
                {isActive && (
                  <div className="absolute left-0 top-0 bottom-0 w-1 bg-[#00558f] rounded-r-md" />
                )}
                <item.icon className="w-5 h-5" />
              </Link>
            );
          })}
        </nav>
      </aside>

      {/* Main Content */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Topbar */}
        <header className="h-14 bg-white border-b border-slate-200 flex items-center justify-between px-6 shadow-sm z-10">
          <div className="flex items-center gap-2 text-sm text-slate-600">
            <span className="font-semibold text-slate-800 flex items-center gap-2">
              <div className="w-6 h-6 bg-[#00558f] rounded-full flex items-center justify-center text-white text-xs font-bold">C</div>
              Cyvra Platform
            </span>
            <ChevronRight className="w-4 h-4 text-slate-400" />
            <span className="text-[#00558f] hover:underline cursor-pointer">
              {location.pathname === '/' ? 'Dashboard' : location.pathname.substring(1).charAt(0).toUpperCase() + location.pathname.substring(2)}
            </span>
          </div>
          
          <div className="flex items-center gap-4 text-slate-500">
            <button className="hover:text-slate-800 transition-colors">
              <HelpCircle className="w-5 h-5" />
            </button>
            <button className="hover:text-slate-800 transition-colors relative">
              <Bell className="w-5 h-5" />
              <span className="absolute -top-1 -right-1 w-2 h-2 bg-red-500 rounded-full"></span>
            </button>
            <div className="w-8 h-8 bg-[#00558f] rounded-full flex items-center justify-center text-white cursor-pointer shadow-sm">
              <span className="text-sm font-medium">LB</span>
            </div>
          </div>
        </header>

        {/* Page Content */}
        <main className="flex-1 overflow-auto p-6">
          <Outlet />
        </main>
      </div>
    </div>
  );
}
