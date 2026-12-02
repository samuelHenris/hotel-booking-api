package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

func TestBookOverlapRules(t *testing.T) {
	s := NewStore()
	if _, err := s.Book(1, "Aino", "2026-12-10", "2026-12-12"); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		in, out string
		want    error
	}{
		{"same dates", "2026-12-10", "2026-12-12", ErrOverlap},
		{"overlaps the start", "2026-12-09", "2026-12-11", ErrOverlap},
		{"overlaps the end", "2026-12-11", "2026-12-13", ErrOverlap},
		{"inside the stay", "2026-12-10", "2026-12-11", ErrOverlap},
		{"starts on check-out day", "2026-12-12", "2026-12-14", nil},
		{"ends on check-in day", "2026-12-08", "2026-12-10", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.Book(1, "Mikko", c.in, c.out)
			if !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestBookValidation(t *testing.T) {
	s := NewStore()
	cases := []struct {
		name    string
		room    int
		guest   string
		in, out string
		want    error
	}{
		{"empty guest", 1, "  ", "2026-12-10", "2026-12-12", ErrNoGuest},
		{"bad date format", 1, "Aino", "10.12.2026", "12.12.2026", ErrBadDates},
		{"check-out before check-in", 1, "Aino", "2026-12-12", "2026-12-10", ErrBadDates},
		{"zero-night stay", 1, "Aino", "2026-12-10", "2026-12-10", ErrBadDates},
		{"unknown room", 99, "Aino", "2026-12-10", "2026-12-12", ErrNoRoom},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := s.Book(c.room, c.guest, c.in, c.out)
			if !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
}

func TestCancelFreesTheRoom(t *testing.T) {
	s := NewStore()
	b, err := s.Book(2, "Aino", "2026-12-10", "2026-12-12")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Cancel(b.ID) {
		t.Fatal("cancel reported booking missing")
	}
	if s.Cancel(b.ID) {
		t.Fatal("second cancel should report booking missing")
	}
	if _, err := s.Book(2, "Mikko", "2026-12-10", "2026-12-12"); err != nil {
		t.Fatalf("room should be free after cancel: %v", err)
	}
}

func TestAvailableSkipsBookedRooms(t *testing.T) {
	s := NewStore()
	if _, err := s.Book(1, "Aino", "2026-12-10", "2026-12-12"); err != nil {
		t.Fatal(err)
	}
	free, err := s.Available("2026-12-11", "2026-12-13")
	if err != nil {
		t.Fatal(err)
	}
	if len(free) != 2 {
		t.Fatalf("got %d free rooms, want 2", len(free))
	}
	for _, r := range free {
		if r.ID == 1 {
			t.Fatal("room 1 should not be listed as free")
		}
	}
}

func TestConcurrentBookingsOnlyOneWins(t *testing.T) {
	s := NewStore()
	var wins, conflicts int32
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.Book(1, "Guest", "2026-12-10", "2026-12-12")
			switch {
			case err == nil:
				atomic.AddInt32(&wins, 1)
			case errors.Is(err, ErrOverlap):
				atomic.AddInt32(&conflicts, 1)
			}
		}()
	}
	wg.Wait()
	if wins != 1 || conflicts != 49 {
		t.Fatalf("wins=%d conflicts=%d, want 1 and 49", wins, conflicts)
	}
}
