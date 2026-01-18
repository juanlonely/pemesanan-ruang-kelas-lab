package services

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"strconv"

	"pemesanan-ruang-kelas-lab/models"
	"pemesanan-ruang-kelas-lab/config"
)

// ==========================
// HELPER
// ==========================
func toHour(t string) int {
	return int(t[0]-'0')*10 + int(t[1]-'0')
}

// ==========================
// HITUNG TOTAL JAM
// ==========================
func CalculateTotalHours(bookings []models.Booking) int {
	total := 0
	for _, b := range bookings {
		start := toHour(b.StartTime)
		end := toHour(b.EndTime)
		total += end - start
	}
	return total
}

// ==========================
// GENERATE LAPORAN
// ==========================
func GenerateMonthlyReport(cfg *config.Config, bookings []models.Booking, ym string) error {

// JSON
jsonPath := cfg.ReportPath + "laporan_" + ym + ".json"
jsonFile, err := os.Create(jsonPath)
if err != nil {
	return err
}
defer jsonFile.Close()

if err := json.NewEncoder(jsonFile).Encode(bookings); err != nil {
	return err
}

// CSV ringkasan
summary := map[int]int{}
for _, b := range bookings {
	summary[b.RoomID] += toHour(b.EndTime) - toHour(b.StartTime)
}

csvPath := cfg.ReportPath + "laporan_" + ym + ".csv"
csvFile, err := os.Create(csvPath)
if err != nil {
	return err
}
defer csvFile.Close()

writer := csv.NewWriter(csvFile)
defer writer.Flush()

writer.Write([]string{"room_id", "total_jam"})
for roomID, jam := range summary {
	writer.Write([]string{
		strconv.Itoa(roomID),
		strconv.Itoa(jam),
	})
}

return nil
}