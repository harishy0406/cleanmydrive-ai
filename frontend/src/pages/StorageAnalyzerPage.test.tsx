import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { StorageAnalyzerPage } from './StorageAnalyzerPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    startScan: vi.fn(),
    cancelScan: vi.fn(),
    getLatestScan: vi.fn(),
    getScanChildren: vi.fn(),
    onScanProgress: vi.fn(() => () => {}),
    onScanComplete: vi.fn(() => () => {}),
    onScanError: vi.fn(() => () => {}),
  },
}));

describe('StorageAnalyzerPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getLatestScan).mockResolvedValue({
      session: {
        scan_id: 'scan_1',
        drive_path: 'Quick Scan (User Directories)',
        scan_mode: 'quick',
        started_at: '2026-12-04T10:00:00Z',
        completed_at: '2026-12-04T10:00:02Z',
        status: 'completed',
        scan_duration_ms: 2000,
        files_scanned: 120,
        dirs_scanned: 14,
        inaccessible_count: 0,
        total_bytes: 500 * 1024 ** 2,
        error_message: '',
      },
      root_nodes: [
        {
          result_id: 'n1',
          scan_id: 'scan_1',
          parent_path: '',
          path: 'C:\\Users\\Test\\Downloads',
          name: 'Downloads',
          size_bytes: 500 * 1024 ** 2,
          own_size_bytes: 500 * 1024 ** 2,
          file_count: 120,
          dir_count: 14,
          last_modified: '2026-12-04T10:00:00Z',
          extensions: { '.zip': 500 * 1024 ** 2 },
          empty_dirs_count: 0,
          has_git_marker: false,
          is_reparse_point: false,
          scan_status: 'measured',
          category: '',
          rule_id: '',
          risk_tier: '',
          evidence_score: 0,
        },
      ],
      top_folders: [],
      largest_files: [],
      extension_totals: [{ extension: '.zip', size_bytes: 500 * 1024 ** 2 }],
    });
    vi.mocked(backendService.getScanChildren).mockResolvedValue([
      {
        result_id: 'n1',
        scan_id: 'scan_1',
        parent_path: '',
        path: 'C:\\Users\\Test\\Downloads',
        name: 'Downloads',
        size_bytes: 500 * 1024 ** 2,
        own_size_bytes: 500 * 1024 ** 2,
        file_count: 120,
        dir_count: 14,
        last_modified: '2026-12-04T10:00:00Z',
        extensions: { '.zip': 500 * 1024 ** 2 },
        empty_dirs_count: 0,
        has_git_marker: false,
        is_reparse_point: false,
        scan_status: 'measured',
        category: '',
        rule_id: '',
        risk_tier: '',
        evidence_score: 0,
      },
    ]);
    vi.mocked(backendService.startScan).mockResolvedValue('scan_2');
  });

  it('renders scan summary and starts a quick scan on click', async () => {
    render(<StorageAnalyzerPage drives={[]} directories={null} />);

    await waitFor(() => {
      expect(screen.getByText('C:\\Users\\Test\\Downloads')).toBeInTheDocument();
      expect(screen.getByText('completed')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /start scan/i }));
    await waitFor(() => {
      expect(backendService.startScan).toHaveBeenCalledWith('quick', '');
    });
  });
});
