package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

const goodBooking = `{"room_id":1,"guest":"Aino","check_in":"2026-12-10","check_out":"2026-12-12"}`

func TestCreateAndFetchBooking(t *testing.T) {
	h := NewServer(NewStore())

	rec := do(t, h, "POST", "/bookings", goodBooking)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: got %d, body %s", rec.Code, rec.Body)
	}
	var created Booking
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.ID != 1 || created.Guest != "Aino" {
		t.Fatalf("unexpected booking: %+v", created)
	}

	rec = do(t, h, "GET", "/bookings/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("get: got %d", rec.Code)
	}
}

func TestDoubleBookingReturns409(t *testing.T) {
	h := NewServer(NewStore())
	do(t, h, "POST", "/bookings", goodBooking)
	rec := do(t, h, "POST", "/bookings", goodBooking)
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409", rec.Code)
	}
}

func TestBookingErrorsMapToStatusCodes(t *testing.T) {
	h := NewServer(NewStore())
	cases := []struct {
		name string
		body string
		want int
	}{
		{"unknown room", `{"room_id":99,"guest":"Aino","check_in":"2026-12-10","check_out":"2026-12-12"}`, http.StatusNotFound},
		{"bad dates", `{"room_id":1,"guest":"Aino","check_in":"2026-12-12","check_out":"2026-12-10"}`, http.StatusBadRequest},
		{"missing guest", `{"room_id":1,"check_in":"2026-12-10","check_out":"2026-12-12"}`, http.StatusBadRequest},
		{"unknown field", `{"room_id":1,"guest":"Aino","check_in":"2026-12-10","check_out":"2026-12-12","vip":true}`, http.StatusBadRequest},
		{"not json", `hello`, http.StatusBadRequest},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := do(t, h, "POST", "/bookings", c.body)
			if rec.Code != c.want {
				t.Fatalf("got %d, want %d, body %s", rec.Code, c.want, rec.Body)
			}
		})
	}
}

func TestRoomsFilterByDates(t *testing.T) {
	h := NewServer(NewStore())
	do(t, h, "POST", "/bookings", goodBooking)

	rec := do(t, h, "GET", "/rooms?check_in=2026-12-11&check_out=2026-12-13", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d", rec.Code)
	}
	var rooms []Room
	if err := json.Unmarshal(rec.Body.Bytes(), &rooms); err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 2 {
		t.Fatalf("got %d rooms, want 2", len(rooms))
	}

	rec = do(t, h, "GET", "/rooms?check_in=2026-12-11", "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("half a date range: got %d, want 400", rec.Code)
	}
}

func TestCancelThenGetReturns404(t *testing.T) {
	h := NewServer(NewStore())
	do(t, h, "POST", "/bookings", goodBooking)

	if rec := do(t, h, "DELETE", "/bookings/1", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: got %d, want 204", rec.Code)
	}
	if rec := do(t, h, "GET", "/bookings/1", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want 404", rec.Code)
	}
	if rec := do(t, h, "GET", "/bookings/abc", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad id: got %d, want 400", rec.Code)
	}
}
