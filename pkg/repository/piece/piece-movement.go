package piece

import (
	"context"
	"fmt"
	"game-service/pkg/domain"
	"game-service/pkg/port"
	"time"

	"github.com/jackc/pgx/v5"
)

var _ port.PieceMovementRepository = &Repository{}

type Repository struct {
	DB *pgx.Conn
}

func NewRepository(db *pgx.Conn) *Repository {
	return &Repository{
		DB: db,
	}
}

func (r *Repository) FindAllByUserId(ctx context.Context, filter *domain.GetPieceMovementInput) (players []*domain.PieceMovement, err error) {
	limit := 10

	query := `
	select		id,
				currentuserid,
				pieceid,
				originposition,
				destinationposition,
				opponentuserid,
				opponentpieceid,
				capture,
				createdat
	from 		find_pieces_movement($1, $2, $3, $4, $5);`

	fmt.Printf("Query: %s\n", query)

	rows, err := r.DB.Query(ctx, query,
		filter.UserId,
		filter.StartDate.Format(time.RFC3339),
		filter.EndDate.Format(time.RFC3339),
		filter.Page,
		limit)

	if err != nil {
		return nil,
			domain.NewInternalError(domain.ErrCodeFindAllPiece, fmt.Errorf("failed to query: %w", err))
	}

	defer rows.Close()

	piecesMovements := make([]*domain.PieceMovement, 0, limit)

	for rows.Next() {
		var piece domain.PieceMovement
		var created_at time.Time

		if err := rows.Scan(
			&piece.Id,
			&piece.CurrentUserId,
			&piece.PieceId,
			&piece.OriginPosition,
			&piece.DestinationPosition,
			&piece.OpponentUserId,
			&piece.OpponentPieceId,
			&piece.Capture,
			&created_at,
		); err != nil {
			return nil, domain.NewInternalError(
				domain.ErrCodeFindAllPiece, fmt.Errorf("failed to scan row: %w", err))
		}

		piece.Created_At = created_at.Format(time.RFC3339)

		piecesMovements = append(piecesMovements, &piece)
	}

	if err = rows.Err(); err != nil {
		return nil, domain.NewInternalError(
			domain.ErrCodeFindAllPiece, fmt.Errorf("error during row iteration: %w", err))

	}

	return piecesMovements, nil
}

func (r *Repository) Insert(ctx context.Context, piece *domain.CreatePieceMovementInput) (err error) {
	procedure := `
        CALL public.insert_piece_movement($1, $2, $3, $4, $5, $6, $7);`

	tag, err := r.DB.Exec(ctx, procedure,
		piece.CurrentUserId,
		piece.PieceId,
		piece.OriginPosition,
		piece.DestinationPosition,
		piece.OpponentUserId,
		piece.OpponentPieceId,
		piece.Capture)

	fmt.Printf("Tag: %s\n", tag)

	if err != nil {
		return domain.NewInternalError(domain.ErrCodeInsertPiece, err)
	}

	return nil
}
