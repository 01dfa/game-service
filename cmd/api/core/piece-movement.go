package core

import "time"

type CreatePieceMovementParams struct {
	CurrentUserId       string `json:"current_user_id" binding:"required,uuid"`
	PieceId             string `json:"piece_id" binding:"required,min=3,max=10"`
	OriginPosition      string `json:"origin_position" binding:"required,min=3,max=10"`
	DestinationPosition string `json:"destination_position" binding:"required,min=3,max=10"`
	OpponentUserId      string `json:"opponent_user_id" binding:"required,uuid"`
	OpponentPieceId     string `json:"opponent_piece_id" binding:"required,min=3,max=10"`
	Capture             string `json:"capture" binding:"required,min=1,max=1"`
}

type GetPieceMovementParams struct {
	UserId    string    `form:"userid" binding:"required,uuid"`
	Page      int       `form:"page" binding:"required,min=1,max=10"`
	StartDate time.Time `form:"start_date" binding:"required" time_format:"2006-01-02T15:04:05"`
	EndDate   time.Time `form:"end_date" binding:"required" time_format:"2006-01-02T15:04:05"`
}
