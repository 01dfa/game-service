package core

import (
	"errors"
	"fmt"
	"game-service/pkg/domain"
	"time"

	"github.com/gin-gonic/gin"
)

var errResponse = CreateErrorReponse()

func ErrorHandler(c *gin.Context, err error) {
	c.Header("Content-Type", "application/json")

	var internalError domain.InternalError
	timestamp := time.Now()
	errCode := domain.ErrCodeInternalServerError
	status := 500
	path := c.Request.URL.Path

	fmt.Printf("Error: [%s]\n", err.Error())

	if errors.As(err, &internalError) {
		if value, ok := errResponse.Find(internalError.Code()); ok {
			errCode = internalError.Code()
			status = value.status
		}
	}

	c.JSON(status, gin.H{
		"timestamp": timestamp,
		"error":     errCode,
		"status":    status,
		"path":      path})
}
