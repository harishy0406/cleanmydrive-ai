import { render, screen, fireEvent, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { AskMyStoragePage } from './AskMyStoragePage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    getAIStatus: vi.fn(),
    listAIConversations: vi.fn(),
    getAIConversationMessages: vi.fn(),
    askMyStorage: vi.fn(),
    clearAIConversations: vi.fn(),
    investigateFolder: vi.fn(),
  },
}));

describe('AskMyStoragePage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getAIStatus).mockResolvedValue({
      state: 'unavailable',
      binary_path: '',
      binary_found: false,
      active_model_id: '',
      endpoint: '',
      installed_models_count: 0,
      message: 'Using grounded deterministic offline mode.',
    });
    vi.mocked(backendService.listAIConversations).mockResolvedValue([]);
    vi.mocked(backendService.askMyStorage).mockResolvedValue({
      conversation_id: 'conv_1',
      mode: 'deterministic_offline',
      verified_paths: ['C:\\Users\\Test\\AppData\\Local\\Google\\Chrome\\Cache'],
      ungrounded_paths: [],
      message: {
        message_id: 'msg_1',
        conversation_id: 'conv_1',
        role: 'assistant',
        content: 'Google Chrome is your top consumer (8.0 GB).',
        referenced_paths: ['C:\\Users\\Test\\AppData\\Local\\Google\\Chrome\\Cache'],
        created_at: '2026-12-20T17:00:00Z',
      },
    });
    vi.mocked(backendService.getAIConversationMessages).mockResolvedValue([
      {
        message_id: 'msg_u1',
        conversation_id: 'conv_1',
        role: 'user',
        content: 'Which application is consuming the most storage?',
        referenced_paths: [],
        created_at: '2026-12-20T17:00:00Z',
      },
      {
        message_id: 'msg_1',
        conversation_id: 'conv_1',
        role: 'assistant',
        content: 'Google Chrome is your top consumer (8.0 GB).',
        referenced_paths: ['C:\\Users\\Test\\AppData\\Local\\Google\\Chrome\\Cache'],
        created_at: '2026-12-20T17:00:00Z',
      },
    ]);
    vi.mocked(backendService.investigateFolder).mockResolvedValue({
      path: 'C:\\Unknown\\Cache',
      probable_purpose: 'Folder name suggests cached or temporary data.',
      confidence: 'medium',
      investigation_steps: ['Inspect parent directory'],
      safety_note: 'Do not delete unidentified folders automatically.',
      mode: 'deterministic_offline',
    });
  });

  it('sends a suggested prompt and investigates an unknown folder', async () => {
    render(<AskMyStoragePage />);

    await waitFor(() => {
      expect(screen.getByText('Deterministic Offline Mode')).toBeInTheDocument();
    });

    fireEvent.click(screen.getByRole('button', { name: /Which application is consuming/i }));
    await waitFor(() => {
      expect(screen.getByText('Google Chrome is your top consumer (8.0 GB).')).toBeInTheDocument();
    });

    fireEvent.change(screen.getByPlaceholderText(/SomeCache/i), {
      target: { value: 'C:\\Unknown\\Cache' },
    });
    fireEvent.click(screen.getByRole('button', { name: 'Investigate' }));
    await waitFor(() => {
      expect(screen.getByText(/Folder name suggests cached or temporary data/i)).toBeInTheDocument();
    });
  });
});
