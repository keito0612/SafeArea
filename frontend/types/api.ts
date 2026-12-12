// APIレスポンス共通型
export interface ApiResponse<T> {
  success: boolean;
  data: T;
  error?: ApiError;
}

export interface ApiError {
  code: string;
  message: string;
  details?: ValidationErrorDetail[];
}

export interface ValidationErrorDetail {
  field: string;
  message: string;
}

// エラーコード
export const ErrorCodes = {
  VALIDATION_ERROR: 'VALIDATION_ERROR',
  ADDRESS_NOT_FOUND: 'ADDRESS_NOT_FOUND',
  RISK_DATA_NOT_FOUND: 'RISK_DATA_NOT_FOUND',
  EXTERNAL_API_ERROR: 'EXTERNAL_API_ERROR',
  DATABASE_ERROR: 'DATABASE_ERROR',
  INTERNAL_ERROR: 'INTERNAL_ERROR',
} as const;

export type ErrorCode = (typeof ErrorCodes)[keyof typeof ErrorCodes];
