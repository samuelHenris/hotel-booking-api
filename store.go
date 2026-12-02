package main

import (
	"errors"
	"strings"
	"sync"
	"time"
)

const dateLayout = "2006-01-02"

var (
	ErrNoRoom   = errors.New("room not found")
	ErrOverlap  = errors.New("room is already booked for those dates")
	ErrBadDates = errors.New("dates must be YYYY-MM-DD and check_out must be after check_in")
	ErrNoGuest  = errors.New("guest name is required")
)

type Room struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Capacity      int    `json:"capacity"`
	PricePerNight int    `json:"price_per_night_eur"`
}

type Booking struct {
	ID       int    `json:"id"`
	RoomID   int    `json:"room_id"`
	Guest    string `json:"guest"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
}

// Store keeps rooms and bookings in memory. All methods are safe for
// concurrent use; the mutex makes the overlap check and the insert one step,
// so two requests cannot book the same room for the same night.
type Store struct {
	mu       sync.Mutex
	rooms    []Room
	bookings map[int]Booking
	nextID   int
}

func NewStore() *Store {
	return &Store{
		rooms: []Room{
			{ID: 1, Name: "Standard double", Capacity: 2, PricePerNight: 120},
			{ID: 2, Name: "Family room", Capacity: 4, PricePerNight: 170},
			{ID: 3, Name: "Suite", Capacity: 3, PricePerNight: 260},
		},
		bookings: make(map[int]Booking),
		nextID:   1,
	}
}

func parseRange(checkIn, checkOut string) (time.Time, time.Time, error) {
	in, err := time.Parse(dateLayout, checkIn)
	if err != nil {
		return time.Time{}, time.Time{}, ErrBadDates
	}
	out, err := time.Parse(dateLayout, checkOut)
	if err != nil || !out.After(in) {
		return time.Time{}, time.Time{}, ErrBadDates
	}
	return in, out, nil
}

// roomBusy reports whether any booking for the room overlaps [in, out).
// A guest checking out on the day another checks in is not an overlap.
// The caller must hold s.mu.
func (s *Store) roomBusy(roomID int, in, out time.Time) bool {
	for _, b := range s.bookings {
		if b.RoomID != roomID {
			continue
		}
		bIn, _ := time.Parse(dateLayout, b.CheckIn)
		bOut, _ := time.Parse(dateLayout, b.CheckOut)
		if bIn.Before(out) && in.Before(bOut) {
			return true
		}
	}
	return false
}

func (s *Store) roomExists(id int) bool {
	for _, r := range s.rooms {
		if r.ID == id {
			return true
		}
	}
	return false
}

func (s *Store) Rooms() []Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Room(nil), s.rooms...)
}

func (s *Store) Available(checkIn, checkOut string) ([]Room, error) {
	in, out, err := parseRange(checkIn, checkOut)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	free := []Room{}
	for _, r := range s.rooms {
		if !s.roomBusy(r.ID, in, out) {
			free = append(free, r)
		}
	}
	return free, nil
}

func (s *Store) Book(roomID int, guest, checkIn, checkOut string) (Booking, error) {
	guest = strings.TrimSpace(guest)
	if guest == "" {
		return Booking{}, ErrNoGuest
	}
	in, out, err := parseRange(checkIn, checkOut)
	if err != nil {
		return Booking{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.roomExists(roomID) {
		return Booking{}, ErrNoRoom
	}
	if s.roomBusy(roomID, in, out) {
		return Booking{}, ErrOverlap
	}
	b := Booking{ID: s.nextID, RoomID: roomID, Guest: guest, CheckIn: checkIn, CheckOut: checkOut}
	s.nextID++
	s.bookings[b.ID] = b
	return b, nil
}

func (s *Store) Booking(id int) (Booking, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bookings[id]
	return b, ok
}

func (s *Store) Cancel(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.bookings[id]
	delete(s.bookings, id)
	return ok
}
