import { type ClassValue, clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

/**
 * Tailwind CSSのクラス名をマージするユーティリティ関数
 * clsxで条件付きクラスを処理し、tailwind-mergeで重複を解決
 */
export function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

/**
 * リスクレベルに応じた色クラスを返す
 */
export function getRiskLevelColor(level: string): string {
  switch (level) {
    case 'high':
      return 'text-red-600 bg-red-50 border-red-200';
    case 'medium':
      return 'text-yellow-600 bg-yellow-50 border-yellow-200';
    case 'low':
      return 'text-green-600 bg-green-50 border-green-200';
    case 'none':
      return 'text-gray-600 bg-gray-50 border-gray-200';
    default:
      return 'text-gray-400 bg-gray-50 border-gray-200';
  }
}

/**
 * リスクレベルに応じたバッジ色クラスを返す
 */
export function getRiskBadgeColor(level: string): string {
  switch (level) {
    case 'high':
      return 'bg-red-100 text-red-800';
    case 'medium':
      return 'bg-yellow-100 text-yellow-800';
    case 'low':
      return 'bg-green-100 text-green-800';
    case 'none':
      return 'bg-gray-100 text-gray-800';
    default:
      return 'bg-gray-100 text-gray-500';
  }
}
