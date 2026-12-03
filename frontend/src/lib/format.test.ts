import { describe, expect, it } from 'vitest';
import { formatBytes, formatPercent } from './format';

describe('format utilities', () => {
  it('formats byte sizes cleanly', () => {
    expect(formatBytes(0)).toBe('0 B');
    expect(formatBytes(1024)).toBe('1.0 KB');
    expect(formatBytes(1024 ** 3 * 2.5)).toBe('2.5 GB');
  });

  it('formats percentages safely', () => {
    expect(formatPercent(72.345)).toBe('72.3%');
    expect(formatPercent(Number.NaN)).toBe('0.0%');
  });
});
