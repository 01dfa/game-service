package piece

import (
	"context"
	"game-service/cmd/api/core"
	"game-service/pkg/domain"
	"game-service/pkg/port"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	PieceMovementService port.PieceMovementService
}

func NewHandler(pieceMovementService port.PieceMovementService) *Handler {
	return &Handler{
		PieceMovementService: pieceMovementService,
	}
}

func (h Handler) Create(c *gin.Context) {
	var pieceParams core.CreatePieceMovementParams

	if err := c.ShouldBindJSON(&pieceParams); err != nil {
		core.ErrorHandler(
			c,
			domain.NewInternalError(domain.ErrCodeInvalidParams, err))
		return
	}

	piece := &domain.CreatePieceMovementInput{
		CurrentUserId:       pieceParams.CurrentUserId,
		PieceId:             pieceParams.PieceId,
		OriginPosition:      pieceParams.OriginPosition,
		DestinationPosition: pieceParams.DestinationPosition,
		OpponentUserId:      pieceParams.OpponentUserId,
		OpponentPieceId:     pieceParams.OpponentPieceId,
		Capture:             pieceParams.Capture,
	}

	err := h.PieceMovementService.Create(context.Background(), piece)

	if err != nil {
		core.ErrorHandler(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"code": "ok", "message": "created"})
}

func (h Handler) GetAllByUserId(c *gin.Context) {
	var pieceParams core.GetPieceMovementParams

	if err := c.ShouldBindQuery(&pieceParams); err != nil {
		core.ErrorHandler(
			c,
			domain.NewInternalError(domain.ErrCodeInvalidParams, err))
		return
	}

	pieces, err := h.PieceMovementService.GetAllByUserId(context.Background(),
		&domain.GetPieceMovementInput{
			UserId:    pieceParams.UserId,
			Page:      pieceParams.Page,
			StartDate: pieceParams.StartDate,
			EndDate:   pieceParams.EndDate,
		})

	if err != nil {
		core.ErrorHandler(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": "ok", "content": pieces})
}
