import { apiClient } from '@/lib/api-client';
import { ApiResponse, SearchResult } from '@/types';

export const searchRepository = {
  /**
   * 住所からリスク情報を検索
   */
  async search(address: string): Promise<ApiResponse<SearchResult>> {
    const encodedAddress = encodeURIComponent(address);
    return apiClient.get<SearchResult>(`/api/search?address=${encodedAddress}`);
  },
};
