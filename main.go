package main

import (
	"fmt"
	"log"

	"pemesanan-ruang-kelas-lab/config"
	"pemesanan-ruang-kelas-lab/models"
	"pemesanan-ruang-kelas-lab/repository"
	"pemesanan-ruang-kelas-lab/services"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	db, err := config.ConnectDB(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	bookingRepo := repository.BookingRepository{DB: db}

	// ===============================
	// 1️⃣ TEST CREATE BOOKING
	// ===============================
	newBooking := models.Booking{
		RoomID:    1,
		UserID:    2,
		Date:      "2026-01-20",
		StartTime: "09:00",
		EndTime:   "11:00",
		Purpose:   "Praktikum Basis Data",
		Status:    "pending",
	}

	err = bookingRepo.Create(&newBooking)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Booking berhasil dibuat (status: pending)")

	// ===============================
	// 2️⃣ TEST GENERATE LAPORAN BULANAN
	// ===============================
	bookings, err := bookingRepo.GetByMonth(2026, 1)
	if err != nil {
		log.Fatal(err)
	}

	err = services.GenerateMonthlyReport(cfg, bookings, "202601")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Laporan Januari 2026 berhasil dibuat")
}
