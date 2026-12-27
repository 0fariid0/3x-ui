import { useQuery } from '@tanstack/react-query';

import {z} from 'zod';

import { HttpUtil } from '@/utils';

export function useNetworkInterfaces(enabled: boolean) {
  return useQuery({
    enabled,
    queryKey: ['server','networkInterfaces'],
    queryFn: async () => {
      const msg = await HttpUtil.get('/panel/api/server/networkInterfaces', undefined, {
        silent: true,
      });
      if (!msg?.success) throw new Error(msg?.msg || 'Failed to load network interfaces');
      return z.object({interfaces:z.array(z.object({name:z.string(),up:z.boolean(),unknown:z.boolean().optional()})),automatic:z.string(),automaticError:z.string()}).parse(msg.obj);
    },
    staleTime: 10_000,
    refetchInterval: 15_000,
  });
}
