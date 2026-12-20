package response

import (
	"go.laravel.com/web"
)

type ErrorCode string

const (
	ErrorCodeValidation      ErrorCode = "VALIDATION_ERROR"
	ErrorCodeAddressNotFound ErrorCode = "ADDRESS_NOT_FOUND"
	ErrorCodeRiskDataNotFound ErrorCode = "RISK_DATA_NOT_FOUND"
	ErrorCodeExternalAPI     ErrorCode = "EXTERNAL_API_ERROR"
	ErrorCodeDatabase        ErrorCode = "DATABASE_ERROR"
	ErrorCodeInternal        ErrorCode = "INTERNAL_ERROR"
)

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorBody struct {
	Code    ErrorCode     `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"`
}

type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

type SuccessResponse struct {
	Success bool `json:"success"`
	Data    any  `json:"data"`
}

func errorCodeToHTTPStatus(code ErrorCode) int {
	switch code {
	case ErrorCodeValidation:
		return 400
	case ErrorCodeAddressNotFound, ErrorCodeRiskDataNotFound:
		return 404
	case ErrorCodeExternalAPI:
		return 502
	case ErrorCodeDatabase, ErrorCodeInternal:
		return 500
	default:
		return 500
	}
}

func WriteError(code ErrorCode, message string, details []ErrorDetail) *web.Response {
	return web.JSON(ErrorResponse{
		Success: false,
		Error: ErrorBody{
			Code:    code,
			Message: message,
			Details: details,
		},
	}).WithStatus(errorCodeToHTTPStatus(code))
}

func WriteValidationError(details []ErrorDetail) *web.Response {
	return WriteError(ErrorCodeValidation, "入力内容に問題があります", details)
}

func WriteAddressNotFoundError() *web.Response {
	return WriteError(ErrorCodeAddressNotFound, "住所が見つかりませんでした", nil)
}

func WriteRiskDataNotFoundError() *web.Response {
	return WriteError(ErrorCodeRiskDataNotFound, "リスクデータが見つかりませんでした", nil)
}

func WriteExternalAPIError(message string) *web.Response {
	return WriteError(ErrorCodeExternalAPI, message, nil)
}

func WriteDatabaseError() *web.Response {
	return WriteError(ErrorCodeDatabase, "データベースエラーが発生しました", nil)
}

func WriteInternalError() *web.Response {
	return WriteError(ErrorCodeInternal, "内部エラーが発生しました", nil)
}

func WriteSuccess(data any) *web.Response {
	return web.JSON(SuccessResponse{
		Success: true,
		Data:    data,
	})
}
