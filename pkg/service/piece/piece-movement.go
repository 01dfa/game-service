package piece

import (
	"context"
	"game-service/pkg/domain"
	"game-service/pkg/port"
)

var _ port.PieceMovementService = &Service{}

type Service struct {
	Repository port.PieceMovementRepository
}

func NewService(repository port.PieceMovementRepository) *Service {
	return &Service{
		Repository: repository,
	}
}

func (s *Service) Create(ctx context.Context, piece *domain.CreatePieceMovementInput) (err error) {
	err = s.Repository.Insert(ctx, piece)

	return err
}

func (s *Service) GetAllByUserId(ctx context.Context, filter *domain.GetPieceMovementInput) (pieces []*domain.PieceMovement, err error) {
	pieces, err = s.Repository.FindAllByUserId(ctx, filter)

	return pieces, err
}
