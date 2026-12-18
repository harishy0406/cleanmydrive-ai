import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { CleanupHistoryPage } from './CleanupHistoryPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    getCleanupHistory: vi.fn(),
    restoreQuarantineItem: vi.fn(),
  },
}));

describe('CleanupHistoryPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getCleanupHistory).mockResolvedValue([
      {
        cleanup_id: 'cln_1',
        batch_id: 'batch_1',
        operation_type: 'quarantine',
        original_path: 'C:\\Users\\Test\\AppData\\Local\\Temp\\Cache',
        quarantine_path: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\Quarantine\\cln_1\\Cache',
        target_size: 1024 ** 3,
        cleanup_status: 'success',
        rule_id: 'chrome-browser-cache',
        risk_tier: 'review',
        error_message: '',
        restored_at: '',
        timestamp: '2026-12-18T12:00:00Z',
        can_restore: true,
      },
    ]);
    vi.mocked(backendService.restoreQuarantineItem).mockResolvedValue();
  });

  it('renders audit history and triggers quarantine restore', async () => {
    render(<CleanupHistoryPage />);

    await waitFor(() => {
      expect(screen.getByText('chrome-browser-cache')).toBeInTheDocument();
      expect(screen.getByText('1.0 GB net reclaimed')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /restore/i }));
    await waitFor(() => {
      expect(backendService.restoreQuarantineItem).toHaveBeenCalledWith('cln_1');
    });
  });
});
