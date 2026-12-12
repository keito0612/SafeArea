import { apiClient } from '@/lib/api-client';
import { ApiResponse, DisasterResult } from '@/types';

export const disasterRepository = {
  /**
   * 住所から災害履歴を取得
   */
  async getDisasters(address: string): Promise<ApiResponse<DisasterResult>> {
    const encodedAddress = encodeURIComponent(address);
    return apiClient.get<DisasterResult>(`/api/search/disasters?address=${encodedAddress}`);
  },
};
