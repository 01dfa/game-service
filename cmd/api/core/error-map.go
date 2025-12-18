package core

import (
	"game-service/pkg/domain"
	"net/http"
	"sync"
)

var (
	errorResponse *ErrorResponse
	once          sync.Once
)

type mapErrorValue struct {
	status int
}

type ErrorResponse struct {
	errMap map[domain.ErrorCode]mapErrorValue
}

func (m *ErrorResponse) Find(key domain.ErrorCode) (mapErrorValue, bool) {
	v, ok := m.errMap[key]

	return v, ok
}

func CreateErrorReponse() *ErrorResponse {
	once.Do(func() {
		errorResponse = &ErrorResponse{
			errMap: map[domain.ErrorCode]mapErrorValue{
				domain.ErrCodeInvalidParams:       {status: http.StatusBadRequest},
				domain.ErrCodeInsertPiece:         {status: http.StatusBadRequest},
				domain.ErrCodeFindAllPiece:        {status: http.StatusNotFound},
				domain.ErrCodeNotFound:            {status: http.StatusNotFound},
				domain.ErrCodeInternalServerError: {status: http.StatusInternalServerError},
				domain.ErrCodeTimeout:             {status: http.StatusRequestTimeout},
			},
		}
	})

	return errorResponse
}
