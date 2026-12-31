import { render, screen, waitFor } from '@testing-library/react';
import { describe, expect, it, vi, beforeEach } from 'vitest';
import { PreventiveOptimizationPage } from './PreventiveOptimizationPage';
import { backendService } from '../services/backend';

vi.mock('../services/backend', () => ({
  backendService: {
    getRelocationRecommendations: vi.fn(),
    getOptimizationWorkflows: vi.fn(),
  },
}));

describe('PreventiveOptimizationPage', () => {
  beforeEach(() => {
    vi.mocked(backendService.getRelocationRecommendations).mockResolvedValue([]);
    vi.mocked(backendService.getOptimizationWorkflows).mockResolvedValue([
      {
        id: 'wsl-compact',
        title: 'WSL2 Virtual Disk Compaction',
        category: 'developer',
        detected: true,
        estimated_bytes: 12 * 1024 ** 3,
        requires_elevation: true,
        reversible: true,
        summary: 'Found 1 WSL2 virtual disk.',
        steps: ['Run wsl --shutdown'],
        command: 'wsl --shutdown',
        warning: 'Requires admin privileges.',
      },
    ]);
  });

  it('renders guided system optimization workflows', async () => {
    render(<PreventiveOptimizationPage />);

    await waitFor(() => {
      expect(screen.getByText('WSL2 Virtual Disk Compaction')).toBeInTheDocument();
      expect(screen.getByText('Admin Required')).toBeInTheDocument();
    });
  });
});
