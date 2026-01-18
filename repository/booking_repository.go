package repository

import (
	"database/sql"
	"pemesanan-ruang-kelas-lab/models"
)

type BookingRepository struct {
	DB *sql.DB
}

// ==================
// GET semua booking (ADMIN)
// ==================
func (b *BookingRepository) GetAll() ([]models.Booking, error) {
	rows, err := b.DB.Query(
		`SELECT id, room_id, user_id, date, start_time, end_time, purpose, status
		 FROM bookings`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking

	for rows.Next() {
		var booking models.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.RoomID,
			&booking.UserID,
			&booking.Date,
			&booking.StartTime,
			&booking.EndTime,
			&booking.Purpose,
			&booking.Status, 
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	return bookings, nil
}

// ==================
// GET booking by user (DOSEN)
// ==================
func (b *BookingRepository) GetByUser(userID int) ([]models.Booking, error) {
	rows, err := b.DB.Query(
		`SELECT id, room_id, user_id, date, start_time, end_time, purpose, status
		 FROM bookings
		 WHERE user_id = ?`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking

	for rows.Next() {
		var booking models.Booking
		err := rows.Scan(
			&booking.ID,
			&booking.RoomID,
			&booking.UserID,
			&booking.Date,
			&booking.StartTime,
			&booking.EndTime,
			&booking.Purpose,
			&booking.Status,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}

	return bookings, nil
}

func (b *BookingRepository) Create(booking *models.Booking) error {
	query := `
		INSERT INTO bookings
		(room_id, user_id, date, start_time, end_time, purpose, status)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	_, err := b.DB.Exec(
		query,
		booking.RoomID,
		booking.UserID,
		booking.Date,
		booking.StartTime,
		booking.EndTime,
		booking.Purpose,
		booking.Status,
	)

	return err
}

func (r *BookingRepository) GetByMonth(year int, month int) ([]models.Booking, error) {
	query := `
		SELECT id, room_id, user_id, date, start_time, end_time, purpose, status
		FROM bookings
		WHERE YEAR(date)=? AND MONTH(date)=? AND status='approved'
	`
	rows, err := r.DB.Query(query, year, month)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var b models.Booking
		err := rows.Scan(
			&b.ID,
			&b.RoomID,
			&b.UserID,
			&b.Date,
			&b.StartTime,
			&b.EndTime,
			&b.Purpose,
			&b.Status,
		)
		if err != nil {
			return nil, err
		}
		bookings = append(bookings, b)
	}
	return bookings, nil
}

