package tests

import (
	"testing"

	"pemesanan-ruang-kelas-lab/models"
	"pemesanan-ruang-kelas-lab/services"
)

func TestCalculateTotalHours(t *testing.T) {
	bookings := []models.Booking{
		{StartTime: "09:00", EndTime: "11:00"},
		{StartTime: "13:00", EndTime: "15:00"},
	}

	total := services.CalculateTotalHours(bookings)
	if total != 4 {
		t.Errorf("expected 4, got %d", total)
	}
}
