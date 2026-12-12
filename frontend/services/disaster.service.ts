import { disasterRepository } from '@/repositories/disaster.repository';
import { Disaster } from '@/types';

export const disasterService = {
  /**
   * 住所から災害履歴を取得
   * @throws ApiClientError API呼び出しに失敗した場合
   */
  async getDisasters(address: string): Promise<Disaster[]> {
    const response = await disasterRepository.getDisasters(address);

    if (!response.success) {
      throw new Error(response.error?.message || '災害履歴の取得に失敗しました');
    }

    return response.data.disasters;
  },
};
