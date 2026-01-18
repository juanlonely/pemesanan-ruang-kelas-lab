package handlers

import (
	"encoding/json"
	"net/http"


	"pemesanan-ruang-kelas-lab/models"
	"pemesanan-ruang-kelas-lab/repository"
)

type BookingHandler struct {
	Repo *repository.BookingRepository
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var booking models.Booking
	json.NewDecoder(r.Body).Decode(&booking)

	err := h.Repo.Create(&booking)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

