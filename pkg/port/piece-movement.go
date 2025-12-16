package port

import (
	"context"
	"game-service/pkg/domain"
)

type PieceMovementService interface {
	Create(ctx context.Context, piece *domain.CreatePieceMovementInput) (err error)
	GetAllByUserId(ctx context.Context, filter *domain.GetPieceMovementInput) (pieces []*domain.PieceMovement, err error)
}

type PieceMovementRepository interface {
	Insert(ctx context.Context, piece *domain.CreatePieceMovementInput) (err error)
	FindAllByUserId(ctx context.Context, filter *domain.GetPieceMovementInput) (pieces []*domain.PieceMovement, err error)
}
