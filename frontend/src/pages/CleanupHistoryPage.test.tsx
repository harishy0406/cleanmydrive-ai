import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { CleanupHistoryPage } from './CleanupHistoryPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    getCleanupHistoryFiltered: vi.fn(),
    getQuarantineVault: vi.fn(),
    restoreQuarantineItem: vi.fn(),
    deleteQuarantineItem: vi.fn(),
    purgeQuarantineExpired: vi.fn(),
  },
}));

describe('CleanupHistoryPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getCleanupHistoryFiltered).mockResolvedValue([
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
        timestamp: '2026-12-20T12:00:00Z',
        can_restore: true,
      },
    ]);
    vi.mocked(backendService.getQuarantineVault).mockResolvedValue({
      vault_dir: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\Quarantine',
      items: [
        {
          cleanup_id: 'cln_1',
          original_path: 'C:\\Users\\Test\\AppData\\Local\\Temp\\Cache',
          stored_path: 'C:\\Users\\Test\\AppData\\Local\\CleanMyDriveAI\\Quarantine\\cln_1\\Cache',
          size_bytes: 1024 ** 3,
          quarantined_at: '2026-12-20T12:00:00Z',
          expires_at: '2026-12-19T12:00:00Z',
          is_expired: true,
        },
      ],
      item_count: 1,
      total_bytes: 1024 ** 3,
      max_bytes: 10 * 1024 ** 3,
      expired_count: 1,
    });
    vi.mocked(backendService.restoreQuarantineItem).mockResolvedValue();
    vi.mocked(backendService.purgeQuarantineExpired).mockResolvedValue(1);
    vi.mocked(backendService.deleteQuarantineItem).mockResolvedValue();
  });

  it('renders audit history, quarantine vault, restore, and purge expired', async () => {
    render(<CleanupHistoryPage />);

    await waitFor(() => {
      expect(screen.getByText('chrome-browser-cache')).toBeInTheDocument();
      expect(screen.getByText('1.0 GB net reclaimed')).toBeInTheDocument();
      expect(screen.getByText('Expired')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Purge Expired/i }));
    await waitFor(() => {
      expect(backendService.purgeQuarantineExpired).toHaveBeenCalledTimes(1);
    });

    const restoreButtons = screen.getAllByRole('button', { name: /restore/i });
    fireEvent.click(restoreButtons[0]);
    await waitFor(() => {
      expect(backendService.restoreQuarantineItem).toHaveBeenCalledWith('cln_1');
    });
  });
});
