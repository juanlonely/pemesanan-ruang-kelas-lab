package repository

import (
	"database/sql"
	"pemesanan-ruang-kelas-lab/models"
)

type RoomRepository struct {
	DB *sql.DB
}

func (r *RoomRepository) GetAll() ([]models.Room, error) {
	rows, err := r.DB.Query(`
		SELECT id, name, type, capacity, is_active
		FROM rooms
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []models.Room

	for rows.Next() {
		var room models.Room
		err := rows.Scan(
			&room.ID,
			&room.Name,
			&room.Type,
			&room.Capacity,
			&room.IsActive,
		)
		if err != nil {
			return nil, err
		}
		rooms = append(rooms, room)
	}

	return rooms, nil
}


func (r *RoomRepository) Create(room *models.Room) error {
	query := `
		INSERT INTO rooms (name, type, capacity, is_active)
		VALUES (?, ?, ?, ?)
	`

	_, err := r.DB.Exec(
		query,
		room.Name,
		room.Type,
		room.Capacity,
		room.IsActive,
	)

	return err
}


func (r *RoomRepository) Update(room *models.Room) error {
	query := `
		UPDATE rooms
		SET name = ?, type = ?, capacity = ?, is_active = ?
		WHERE id = ?
	`

	_, err := r.DB.Exec(
		query,
		room.Name,
		room.Type,
		room.Capacity,
		room.IsActive,
		room.ID,
	)

	return err
}


func (r *RoomRepository) Delete(id int) error {
	_, err := r.DB.Exec("DELETE FROM rooms WHERE id = ?", id)
	return err
}

