import React from 'react';
import { Layers } from 'lucide-react';
import {
  Badge,
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from '../components/ui/primitives';

interface PlaceholderSectionPageProps {
  title: string;
  subtitle: string;
  phase: string;
  highlights: string[];
}

export const PlaceholderSectionPage: React.FC<PlaceholderSectionPageProps> = ({
  title,
  subtitle,
  phase,
  highlights,
}) => {
  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
          <p className="text-sm text-slate-500 dark:text-slate-400">{subtitle}</p>
        </div>
        <Badge variant="sky">{phase}</Badge>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2">
            <Layers className="h-4 w-4 text-sky-500" />
            Scheduled in {phase}
          </CardTitle>
          <CardDescription>
            Database tables and backend module boundaries for this view are already provisioned in
            Phase 1.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ul className="space-y-2 text-sm text-slate-600 dark:text-slate-300">
            {highlights.map((item) => (
              <li key={item} className="flex items-start gap-2">
                <span className="mt-1.5 h-1.5 w-1.5 shrink-0 rounded-full bg-sky-500" />
                <span>{item}</span>
              </li>
            ))}
          </ul>
        </CardContent>
      </Card>
    </div>
  );
};
