package handlers

import (
	"encoding/json"
	"net/http"

	"pemesanan-ruang-kelas-lab/repository"
)

type RoomHandler struct {
	Repo *repository.RoomRepository
}

func (h *RoomHandler) GetRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.Repo.GetAll()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(rooms)
}
