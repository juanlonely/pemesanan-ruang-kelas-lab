package models

type Booking struct {
	ID        int    `json:"id"`
	RoomID    int    `json:"room_id"`
	UserID    int    `json:"user_id"`
	Date      string `json:"date"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Purpose   string `json:"purpose"`
	Status    string `json:"status"` // pending / approved / rejected
}
