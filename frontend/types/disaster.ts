// 災害種別
export type DisasterType = 'earthquake' | 'tsunami' | 'flood' | 'landslide' | 'other';

// 災害履歴
export interface Disaster {
  id: number;
  type: DisasterType;
  name: string;
  year: number;
  damage: string;
}

// 災害履歴レスポンス
export interface DisasterResult {
  disasters: Disaster[];
}

// 災害種別の表示用ラベル
export const DisasterTypeLabels: Record<DisasterType, string> = {
  earthquake: '地震',
  tsunami: '津波',
  flood: '洪水',
  landslide: '土砂災害',
  other: 'その他',
};
