import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { RecommendationsPage } from './RecommendationsPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    runDetection: vi.fn(),
    getLatestDetection: vi.fn(),
    getRuleCatalog: vi.fn(),
    setRuleEnabled: vi.fn(),
    simulateCleanup: vi.fn(),
    simulateScenario: vi.fn(),
    getEvidenceForMatch: vi.fn(),
    buildCleanupPreview: vi.fn(),
    executeCleanup: vi.fn(),
    buildProjectCleanupPreview: vi.fn(),
    executeProjectCleanup: vi.fn(),
    recordCleanupRejection: vi.fn(),
  },
}));

describe('RecommendationsPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getLatestDetection).mockResolvedValue({
      generated_at: '2026-12-20T14:00:00Z',
      scan_id: 'scan_1',
      total_cleanable_bytes: 2 * 1024 ** 3,
      total_project_artifact_bytes: 500 * 1024 ** 2,
      rule_matches: [
        {
          match_id: 'm1',
          rule_id: 'chrome-browser-cache',
          rule_name: 'Google Chrome Cache',
          app_name: 'Google Chrome',
          category: 'browser',
          risk_tier: 'review',
          path: 'C:\\Users\\Test\\AppData\\Local\\Google\\Chrome\\User Data\\Default\\Cache',
          size_bytes: 2 * 1024 ** 3,
          file_count: 1500,
          last_modified: '2026-12-10T13:00:00Z',
          cleanup_method: 'quarantine',
          quarantine_supported: true,
          requires_elevation: false,
          active_process_detected: false,
          description: 'Chrome web cache.',
          reason: 'Regenerable cache.',
          regenerable: true,
          warnings: ['Close Chrome first.'],
          recommended_procedure: 'Quarantine cache.',
        },
      ],
      app_footprints: [
        {
          footprint_id: 'fp1',
          scan_id: 'scan_1',
          app_id: 'google-chrome',
          app_name: 'Google Chrome',
          install_path: '',
          total_bytes: 3 * 1024 ** 3,
          cleanable_bytes: 2 * 1024 ** 3,
          components: [
            {
              label: 'Google Chrome Cache',
              path: 'C:\\Users\\Test\\AppData\\Local\\Google\\Chrome\\User Data\\Default\\Cache',
              size_bytes: 2 * 1024 ** 3,
              kind: 'cache',
              cleanable: true,
              risk_tier: 'review',
            },
          ],
        },
      ],
      projects: [],
      ai_models: {
        assets: [],
        total_bytes: 0,
        duplicate_bytes: 0,
        duplicate_count: 0,
      },
    });
    vi.mocked(backendService.getRuleCatalog).mockResolvedValue([]);
    vi.mocked(backendService.getEvidenceForMatch).mockResolvedValue({
      score: 100,
      level: 'High',
      checks_passed: ['Matched verified bundled detection rule', 'No active file locks detected'],
      checks_failed: [],
      disclaimer: 'Deterministic evidence score.',
    });
  });

  it('renders recommendations, expands Evidence Checklist, and switches to App Footprints', async () => {
    render(<RecommendationsPage />);

    await waitFor(() => {
      expect(screen.getByText('Google Chrome Cache')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Details for Google Chrome Cache/i }));
    await waitFor(() => {
      expect(screen.getByText('Deterministic Evidence Assessment')).toBeInTheDocument();
      expect(screen.getByText('100/100 (High)')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: 'App Footprints' }));
    await waitFor(() => {
      expect(screen.getByText('Google Chrome')).toBeInTheDocument();
      expect(screen.getByText('2.0 GB cleanable')).toBeInTheDocument();
    });
  });
});
