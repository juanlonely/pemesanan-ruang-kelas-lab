package services

import "pemesanan-ruang-kelas-lab/models"

// true = BENTROK
func IsBookingConflict(existing []models.Booking, newB models.Booking) bool {
	for _, b := range existing {
		// hanya cek yang SUDAH approved
		if b.Status != "approved" {
			continue
		}

		// tanggal & ruang sama
		if b.Date == newB.Date && b.RoomID == newB.RoomID {
			// cek overlap waktu
			if !(newB.EndTime <= b.StartTime || newB.StartTime >= b.EndTime) {
				return true
			}
		}
	}
	return false
}

