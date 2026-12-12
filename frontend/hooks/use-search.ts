import { useQuery } from '@tanstack/react-query';
import { searchService } from '@/services/search.service';
import { SearchResult } from '@/types';

interface UseSearchOptions {
  enabled?: boolean;
}

export function useSearch(address: string | null, options: UseSearchOptions = {}) {
  const { enabled = true } = options;

  return useQuery<SearchResult, Error>({
    queryKey: ['search', address],
    queryFn: () => searchService.search(address!),
    enabled: enabled && !!address && address.trim().length > 0,
  });
}
