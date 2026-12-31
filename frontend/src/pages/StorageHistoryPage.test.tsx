import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { StorageHistoryPage } from './StorageHistoryPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    getStorageSnapshots: vi.fn(),
    compareStorageSnapshots: vi.fn(),
    analyzeSpaceLeaks: vi.fn(),
    getStorageBudgets: vi.fn(),
    updateStorageBudget: vi.fn(),
    forecastDriveExhaustion: vi.fn(),
    getStorageDigitalTwin: vi.fn(),
  },
}));

describe('StorageHistoryPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getStorageSnapshots).mockResolvedValue([]);
    vi.mocked(backendService.compareStorageSnapshots).mockResolvedValue({
      drive_id: 'C-1',
      window: '7d',
      baseline_snapshot: null,
      current_snapshot: null,
      baseline_incomplete: false,
      total_used_delta: 0,
      window_days: 7,
      top_growing: [],
      top_shrinking: [],
      insight: 'No snapshots recorded yet.',
    });
    vi.mocked(backendService.analyzeSpaceLeaks).mockResolvedValue([
      {
        leak_id: 'leak_1',
        path: 'C:\\Users\\Test\\AppData\\Local\\Docker',
        category: 'developer',
        app_name: 'Docker Desktop',
        growth_bytes: 19 * 1024 ** 3,
        growth_rate_per_day: 3.8 * 1024 ** 3,
        window_days: 7,
        regrowth_count: 1,
        suspected_process: 'dockerd.exe',
        explanation: 'Docker grew by 19 GB and regrew after cleanup.',
        detected_at: '2026-12-31T10:00:00Z',
      },
    ]);
    vi.mocked(backendService.getStorageBudgets).mockResolvedValue([
      {
        budget_id: 'b1',
        category: 'ai_ml',
        display_name: 'AI Models',
        limit_bytes: 50 * 1024 ** 3,
        alert_threshold_pct: 85,
        enabled: true,
        used_bytes: 45 * 1024 ** 3,
        used_percent: 90,
        status: 'warning',
        updated_at: '2026-12-31T10:00:00Z',
      },
    ]);
    vi.mocked(backendService.forecastDriveExhaustion).mockResolvedValue({
      drive_id: 'C-1',
      has_sufficient_data: false,
      snapshot_count: 1,
      span_days: 0,
      growth_bytes_per_day: 0,
      days_until_full: 0,
      uncertainty_days: 0,
      estimated_full_date: '',
      message: 'Insufficient history for forecast (need at least 4 snapshots spanning 3+ days).',
    });
    vi.mocked(backendService.getStorageDigitalTwin).mockResolvedValue({
      nodes: [
        { node_id: 'd1', node_type: 'drive', label: 'C:\\ (OS)', path: 'C:\\', size_bytes: 100, metadata: {}, updated_at: '' },
        { node_id: 'a1', node_type: 'app', label: 'Google Chrome', path: '', size_bytes: 50, metadata: {}, updated_at: '' },
      ],
      edges: [{ edge_id: 'e1', source_node_id: 'd1', target_node_id: 'a1', relation_type: 'installed_on' }],
      updated_at: '',
    });
  });

  it('renders forecast banner and switches across Leaks, Budgets, and Digital Twin tabs', async () => {
    render(<StorageHistoryPage drives={[]} />);

    await waitFor(() => {
      expect(screen.getByText(/Insufficient history for forecast/i)).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Space Leak Detective/i }));
    await waitFor(() => {
      expect(screen.getByText('Docker Desktop')).toBeInTheDocument();
      expect(screen.getByText('Regrew 1x')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Storage Budgets/i }));
    await waitFor(() => {
      expect(screen.getByText('AI Models')).toBeInTheDocument();
      expect(screen.getByText('warning')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Storage Digital Twin/i }));
    await waitFor(() => {
      expect(screen.getByText('Google Chrome')).toBeInTheDocument();
    });
  });
});
