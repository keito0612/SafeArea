// リスクレベル
export type RiskLevel = 'high' | 'medium' | 'low' | 'none' | 'unknown';

// リスク種別
export type RiskType = 'earthquake' | 'liquefaction' | 'flood' | 'landslide' | 'tsunami';

// 座標
export interface Coordinates {
  lat: number;
  lng: number;
}

// 個別リスク項目
export interface RiskItem {
  type: RiskType;
  level: RiskLevel;
  description: string;
}

// 検索結果
export interface SearchResult {
  address: string;
  coordinates: Coordinates;
  overall_risk: RiskLevel;
  risks: RiskItem[] | null;
  tags: string[] | null;
  disaster_history_count: number;
}

// リスクレベルの表示用ラベル
export const RiskLevelLabels: Record<RiskLevel, string> = {
  high: '高',
  medium: '中',
  low: '低',
  none: 'なし',
  unknown: '不明',
};

// リスク種別の表示用ラベル
export const RiskTypeLabels: Record<RiskType, string> = {
  earthquake: '地震',
  liquefaction: '液状化',
  flood: '洪水',
  landslide: '土砂災害',
  tsunami: '津波',
};

// リスク種別のアイコン
export const RiskTypeIcons: Record<RiskType, string> = {
  earthquake: '🌋',
  liquefaction: '💧',
  flood: '🌊',
  landslide: '⛰️',
  tsunami: '🌊',
};
