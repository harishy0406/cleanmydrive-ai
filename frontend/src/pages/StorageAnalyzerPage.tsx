import React from 'react';
import { FolderOpen, Sparkles } from 'lucide-react';
import {
  Badge,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/primitives';
import type { UserDirectories } from '../types/app';

interface StorageAnalyzerPageProps {
  directories: UserDirectories | null;
}

export const StorageAnalyzerPage: React.FC<StorageAnalyzerPageProps> = ({ directories }) => {
  const entries: { label: string; key: keyof UserDirectories; tag: string }[] = [
    { label: 'User Profile', key: 'user_profile', tag: 'ENV' },
    { label: 'Local AppData', key: 'local_app_data', tag: 'ENV' },
    { label: 'Roaming AppData', key: 'app_data', tag: 'ENV' },
    { label: 'ProgramData', key: 'program_data', tag: 'ENV' },
    { label: 'User Temp', key: 'temp', tag: 'TEMP' },
    { label: 'Downloads', key: 'downloads', tag: 'Known Folder' },
    { label: 'Documents', key: 'documents', tag: 'Known Folder' },
    { label: 'Desktop', key: 'desktop', tag: 'Known Folder' },
    { label: 'Pictures', key: 'pictures', tag: 'Known Folder' },
    { label: 'Videos', key: 'videos', tag: 'Known Folder' },
    { label: 'System Drive', key: 'system_drive', tag: 'OS' },
    { label: 'Windows Directory', key: 'windows_dir', tag: 'OS' },
  ];

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Storage Analyzer</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">
            Dynamically resolved Windows user directories ready for Phase 2 deep scanning
          </p>
        </div>
        <Badge variant="sky">Phase 2 Scanner Target Registry</Badge>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-sky-500" />
            Recursive Disk Scanner Coming in Phase 2
          </CardTitle>
          <CardDescription>
            Concurrent directory traversal, reparse-point loop guards, extension distribution, and
            real-time cancellation will attach to the discovered locations below.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
            {entries.map((item) => {
              const value = directories?.[item.key] || 'Not resolved';
              return (
                <div
                  key={item.key}
                  className="flex items-start justify-between gap-3 rounded-lg border border-slate-200 bg-slate-50/60 p-3 dark:border-slate-800 dark:bg-slate-950/50"
                >
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <FolderOpen className="h-3.5 w-3.5 shrink-0 text-sky-500" />
                      <span className="text-xs font-semibold">{item.label}</span>
                    </div>
                    <div className="mt-1 truncate font-mono text-xs text-slate-600 dark:text-slate-300" title={value}>
                      {value}
                    </div>
                  </div>
                  <Badge variant="outline">{item.tag}</Badge>
                </div>
              );
            })}
          </div>
        </CardContent>
      </Card>
    </div>
  );
};
