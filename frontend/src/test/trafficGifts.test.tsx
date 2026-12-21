import { expect, test, vi } from 'vitest';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import TrafficGifts from '@/pages/clients/TrafficGifts';
import { HttpUtil } from '@/utils';

vi.mock('@/utils', () => ({ HttpUtil: { get: vi.fn(), post: vi.fn() } }));

test('all pages, pinned first, exclusions survive search and unlimited never submitted', async () => {
  const rows = Array.from({ length: 32 }, (_, i) => ({
    id: i + 1,
    email: 'user' + i,
    total: i === 0 ? 0 : 2 ** 30,
    pinned: i === 31,
    used: 0,
    born: 1,
    enabled: true,
    expiry: 0,
    team: '',
  }));
  vi.mocked(HttpUtil.get).mockResolvedValue({
    success: true,
    msg: '',
    obj: { rows, history: [], token: 'abc', now: 1 },
  });
  vi.mocked(HttpUtil.post).mockResolvedValue({ success: true, msg: '', obj: { changed: 30 } });
  render(<TrafficGifts initial={[]} close={() => {}} />);
  fireEvent.click(await screen.findByText('انتخاب همه کانفیگ‌ها'));
  expect(document.querySelector('bdi')?.textContent).toBe('user31');
  fireEvent.click(screen.getByText('user31'));
  fireEvent.change(screen.getByPlaceholderText('جست‌وجوی نام یا گروه'), { target: { value: 'user29' } });
  fireEvent.click(screen.getByText('۵۰'));
  fireEvent.click(screen.getByText('بررسی و تأیید هدیه'));
  fireEvent.click(await screen.findByText('ثبت هدیه'));
  await waitFor(() => expect(HttpUtil.post).toHaveBeenCalledOnce());
  const body = vi.mocked(HttpUtil.post).mock.calls[0][1] as { targets: { id: number }[]; amount: number };
  expect(body.amount).toBe(50 * 2 ** 30);
  expect(body.targets.map((t) => t.id)).toEqual(rows.slice(1, 31).map((r) => r.id));
}, 15000);
