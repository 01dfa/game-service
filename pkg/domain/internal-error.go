package domain

import (
	"fmt"
)

type ErrorCode string

const (
	ErrCodeInsertPiece         ErrorCode = "insert_piece"
	ErrCodeFindAllPiece        ErrorCode = "find_all_piece"
	ErrCodeInternalServerError ErrorCode = "internal_server_error"
	ErrCodeInvalidParams       ErrorCode = "invalid_params"
	ErrCodeNotFound            ErrorCode = "not_found"
	ErrCodeTimeout             ErrorCode = "timeout"
)

type InternalError struct {
	code ErrorCode
	err  error
}

func NewInternalError(code ErrorCode, err error) InternalError {
	return InternalError{
		code: code,
		err:  err,
	}
}

func (e InternalError) Error() string {
	return fmt.Sprintf("Code: %s - [%s]", e.code, e.err)
}

func (e InternalError) OrigErr() string {
	return e.err.Error()
}

func (e InternalError) Code() ErrorCode {
	return e.code
}
