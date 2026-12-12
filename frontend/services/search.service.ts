import { searchRepository } from '@/repositories/search.repository';
import { SearchResult } from '@/types';

export const searchService = {
  /**
   * 住所からリスク情報を検索
   * @throws ApiClientError API呼び出しに失敗した場合
   */
  async search(address: string): Promise<SearchResult> {
    const response = await searchRepository.search(address);

    if (!response.success) {
      throw new Error(response.error?.message || '検索に失敗しました');
    }

    return response.data;
  },
};
