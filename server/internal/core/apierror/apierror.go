// Package apierror holds the error codes and messages of SRS-0.5.
package apierror

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

type Error struct {
	Code    string
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Code }

var (
	SignedOut    = &Error{"signed_out", http.StatusUnauthorized, "Phiên làm việc đã hết. Hãy đăng nhập lại để tiếp tục."}
	VerifyAgain  = &Error{"verify_again", http.StatusForbidden, "Hãy xác minh lại để tiếp tục."}
	NotFound     = &Error{"not_found", http.StatusNotFound, "Không tìm thấy nội dung này hoặc bạn không có quyền xem."}
	NotAllowed   = &Error{"not_allowed", http.StatusForbidden, "Bạn không có quyền thực hiện thao tác này."}
	InvalidInput = &Error{"invalid_input", http.StatusUnprocessableEntity, "Hãy kiểm tra lại các ô được đánh dấu."}
	Changed      = &Error{"changed", http.StatusConflict, "Nội dung vừa được người khác thay đổi. Hãy xem lại trước khi lưu."}
	WrongState   = &Error{"wrong_state", http.StatusConflict, "Không thực hiện được vì trạng thái đã thay đổi."}
	RepeatedID   = &Error{"repeated_id", http.StatusConflict, "Yêu cầu bị trùng mã. Hãy tải lại trang và thử lại."}
	TooMany      = &Error{"too_many", http.StatusTooManyRequests, "Bạn đã thử quá nhiều lần. Hãy chờ rồi thử lại."}
	ReadOnly     = &Error{"read_only", http.StatusForbidden, "Doanh nghiệp đang ở chế độ chỉ xem."}
	System       = &Error{"system_error", http.StatusInternalServerError, "Có lỗi xảy ra. Thao tác chưa được xác nhận. Hãy kiểm tra lại trước khi thử lại."}
)

// RequestIDKey is the gin context key of the request code that support can look up.
const RequestIDKey = "request_id"

// CodeKey is the gin context key of the error code that was answered.
const CodeKey = "error_code"

// Cause describes an unexpected error or panic for the server log. The text of a PostgreSQL error may repeat a sent
// value, so only its code and place are named.
func Cause(cause any) slog.Attr {
	err, _ := cause.(error)
	if pg := (*pgconn.PgError)(nil); errors.As(err, &pg) {
		return slog.Group("postgres", "sqlstate", pg.Code, "table", pg.TableName, "constraint", pg.ConstraintName)
	}
	return slog.Any("cause", cause)
}

// Write answers with the error. An unknown error becomes system_error and its text goes only to the server log.
func Write(c *gin.Context, err error) {
	var known *Error
	if !errors.As(err, &known) {
		slog.ErrorContext(c.Request.Context(), "request failed", "request_id", c.GetString(RequestIDKey), Cause(err))
		known = System
	}
	c.Set(CodeKey, known.Code)
	c.AbortWithStatusJSON(known.Status, gin.H{"code": known.Code, "message": known.Message, "request_id": c.GetString(RequestIDKey)})
}
