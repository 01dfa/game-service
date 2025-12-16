package domain

import "time"

type PieceMovement struct {
	Id                  int    `json:"id"`
	CurrentUserId       string `json:"current_user_id"`
	PieceId             string `json:"piece_id"`
	OriginPosition      string `json:"origin_position"`
	DestinationPosition string `json:"destination_position"`
	OpponentUserId      string `json:"opponent_user_id"`
	OpponentPieceId     string `json:"opponent_piece_id"`
	Capture             string `json:"capture"`
	Created_At          string `json:"created_at"`
}

type CreatePieceMovementInput struct {
	CurrentUserId       string
	PieceId             string
	OriginPosition      string
	DestinationPosition string
	OpponentUserId      string
	OpponentPieceId     string
	Capture             string
}

type GetPieceMovementInput struct {
	UserId    string
	Page      int
	StartDate time.Time
	EndDate   time.Time
}
