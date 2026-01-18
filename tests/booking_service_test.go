package tests

import (
	"testing"

	"pemesanan-ruang-kelas-lab/models"
	"pemesanan-ruang-kelas-lab/services"
)

func TestIsBookingConflict(t *testing.T) {
	existing := []models.Booking{
		{
			RoomID:    1,
			Date:      "2026-01-20",
			StartTime: "09:00",
			EndTime:   "11:00",
			Status:    "approved",
		},
	}

	newBooking := models.Booking{
		RoomID:    1,
		Date:      "2026-01-20",
		StartTime: "10:00",
		EndTime:   "12:00",
	}

	conflict := services.IsBookingConflict(existing, newBooking)

	if !conflict {
		t.Error("Seharusnya bentrok, tapi dianggap tidak")
	}
}

