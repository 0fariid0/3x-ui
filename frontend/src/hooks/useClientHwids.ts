import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { HttpUtil } from '@/utils';
import { normalizeClientHwids } from '@/lib/clients/hwid-log';

type Details = { devices: unknown[]; limit: number; hasSub: boolean };

export function useClientHwids(email: string | undefined, open: boolean, visible: boolean) {
  const [hwidsClearing, setHwidsClearing] = useState(false);
  const [deletingHwidId, setDeletingHwidId] = useState<number | null>(null);
  const url = '/panel/api/clients/hwids/' + encodeURIComponent(email ?? '');
  const query = useQuery({
    queryKey: ['client-hwid-details', email],
    enabled: open && !!email,
    gcTime: 0,
    retry: false,
    refetchInterval: open && visible ? 15000 : false,
    queryFn: async () => {
      const msg = await HttpUtil.post<Details>(url + '?details=1', undefined, { silent: true });
      if (!msg?.success || !Array.isArray(msg.obj?.devices)) throw Error('HWID');
      return { ...msg.obj, devices: normalizeClientHwids(msg.obj.devices) };
    },
  });
  const loadHwids = () => { if (email && open) void query.refetch(); };
  async function clearHwids() {
    if (!email) return;
    setHwidsClearing(true);
    try {
      if ((await HttpUtil.delete(url))?.success) await query.refetch();
    } finally { setHwidsClearing(false); }
  }
  async function deleteHwid(id: number) {
    if (!email) return;
    setDeletingHwidId(id);
    try {
      if ((await HttpUtil.delete(url + '/' + id))?.success) await query.refetch();
    } finally { setDeletingHwidId(null); }
  }
  return {
    clientHwids: query.data?.devices ?? [],
    activeLimit: query.data?.limit ?? 0,
    hasSub: query.data?.hasSub ?? true,
    hwidsError: query.isError,
    hwidsLoading: query.isLoading,
    hwidsClearing, deletingHwidId, loadHwids, clearHwids, deleteHwid,
  };
}
