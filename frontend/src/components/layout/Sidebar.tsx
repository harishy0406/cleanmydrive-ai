import React from 'react';
import {
  LayoutDashboard,
  FolderSearch,
  Sparkles,
  MessageSquareText,
  TrendingUp,
  Gauge,
  History,
  Settings,
  HardDrive,
  ShieldCheck,
} from 'lucide-react';
import { cn } from '../../lib/format';
import type { AppInfo, NavSection } from '../../types/app';

interface SidebarProps {
  active: NavSection;
  onNavigate: (section: NavSection) => void;
  appInfo: AppInfo | null;
}

const NAV_ITEMS: {
  id: NavSection;
  label: string;
  icon: React.FC<{ className?: string }>;
  badge?: string;
}[] = [
  { id: 'dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { id: 'analyzer', label: 'Storage Analyzer', icon: FolderSearch },
  { id: 'recommendations', label: 'Cleanup Recommendations', icon: Sparkles },
  { id: 'ask', label: 'Ask My Storage', icon: MessageSquareText, badge: 'AI' },
  { id: 'history', label: 'Storage History', icon: TrendingUp },
  { id: 'optimize', label: 'Preventive Optimization', icon: Gauge },
  { id: 'cleanup-history', label: 'Cleanup History', icon: History },
  { id: 'settings', label: 'Settings', icon: Settings },
];

export const Sidebar: React.FC<SidebarProps> = ({ active, onNavigate, appInfo }) => {
  return (
    <aside className="flex h-full w-64 shrink-0 flex-col border-r border-slate-200 bg-white dark:border-slate-800/80 dark:bg-slate-950/80">
      <div className="flex items-center gap-3 border-b border-slate-200 px-5 py-4 dark:border-slate-800/80">
        <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-sky-500/15 text-sky-600 dark:text-sky-400">
          <HardDrive className="h-5 w-5" />
        </div>
        <div>
          <div className="text-sm font-bold tracking-tight">CleanMyDrive AI</div>
          <div className="text-[11px] text-slate-500 dark:text-slate-400">
            Storage Intelligence
          </div>
        </div>
      </div>

      <nav className="flex-1 space-y-1 overflow-y-auto px-3 py-4" aria-label="Main Navigation">
        {NAV_ITEMS.map((item) => {
          const Icon = item.icon;
          const isActive = active === item.id;
          return (
            <button
              key={item.id}
              type="button"
              onClick={() => onNavigate(item.id)}
              className={cn(
                'flex w-full items-center justify-between rounded-lg px-3 py-2 text-left text-sm font-medium transition-colors cursor-pointer',
                isActive
                  ? 'bg-sky-500/12 text-sky-700 dark:bg-sky-500/15 dark:text-sky-300'
                  : 'text-slate-600 hover:bg-slate-100 hover:text-slate-900 dark:text-slate-400 dark:hover:bg-slate-900 dark:hover:text-slate-100'
              )}
            >
              <span className="flex items-center gap-2.5 truncate">
                <Icon className="h-4 w-4 shrink-0" />
                <span className="truncate">{item.label}</span>
              </span>
              {item.badge && (
                <span className="rounded bg-sky-500/15 px-1.5 py-0.5 text-[10px] font-semibold text-sky-600 dark:text-sky-300">
                  {item.badge}
                </span>
              )}
            </button>
          );
        })}
      </nav>

      <div className="border-t border-slate-200 p-4 dark:border-slate-800/80">
        <div className="flex items-center justify-between text-xs">
          <span className="flex items-center gap-1.5 text-slate-600 dark:text-slate-400">
            <ShieldCheck className="h-3.5 w-3.5 text-emerald-500" />
            Local-First Mode
          </span>
          <span
            className={cn(
              'h-2 w-2 rounded-full',
              appInfo?.db_healthy ? 'bg-emerald-500' : 'bg-amber-500'
            )}
            title={appInfo?.db_healthy ? 'SQLite Healthy' : 'SQLite Pending'}
          />
        </div>
        <div className="mt-1 truncate text-[11px] text-slate-500 dark:text-slate-500">
          {appInfo ? `${appInfo.version} • ${appInfo.os}/${appInfo.arch}` : 'Initializing...'}
        </div>
      </div>
    </aside>
  );
};
