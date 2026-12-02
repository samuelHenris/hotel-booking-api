package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
)

type bookingRequest struct {
	RoomID   int    `json:"room_id"`
	Guest    string `json:"guest"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

func NewServer(s *Store) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /rooms", listRooms(s))
	mux.HandleFunc("POST /bookings", createBooking(s))
	mux.HandleFunc("GET /bookings/{id}", getBooking(s))
	mux.HandleFunc("DELETE /bookings/{id}", cancelBooking(s))
	return mux
}

func listRooms(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		checkIn, checkOut := q.Get("check_in"), q.Get("check_out")
		if checkIn == "" && checkOut == "" {
			writeJSON(w, http.StatusOK, s.Rooms())
			return
		}
		rooms, err := s.Available(checkIn, checkOut)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		writeJSON(w, http.StatusOK, rooms)
	}
}

func createBooking(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		var req bookingRequest
		if err := dec.Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid JSON body"))
			return
		}
		b, err := s.Book(req.RoomID, req.Guest, req.CheckIn, req.CheckOut)
		switch {
		case err == nil:
			writeJSON(w, http.StatusCreated, b)
		case errors.Is(err, ErrNoRoom):
			writeError(w, http.StatusNotFound, err)
		case errors.Is(err, ErrOverlap):
			writeError(w, http.StatusConflict, err)
		default:
			writeError(w, http.StatusBadRequest, err)
		}
	}
}

func getBooking(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid booking id"))
			return
		}
		b, ok := s.Booking(id)
		if !ok {
			writeError(w, http.StatusNotFound, errors.New("booking not found"))
			return
		}
		writeJSON(w, http.StatusOK, b)
	}
}

func cancelBooking(s *Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeError(w, http.StatusBadRequest, errors.New("invalid booking id"))
			return
		}
		if !s.Cancel(id) {
			writeError(w, http.StatusNotFound, errors.New("booking not found"))
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
