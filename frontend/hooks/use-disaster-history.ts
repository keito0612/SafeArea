import { useQuery } from '@tanstack/react-query';
import { disasterService } from '@/services/disaster.service';
import { Disaster } from '@/types';

interface UseDisasterHistoryOptions {
  enabled?: boolean;
}

export function useDisasterHistory(address: string | null, options: UseDisasterHistoryOptions = {}) {
  const { enabled = true } = options;

  return useQuery<Disaster[], Error>({
    queryKey: ['disasters', address],
    queryFn: () => disasterService.getDisasters(address!),
    enabled: enabled && !!address && address.trim().length > 0,
  });
}
