package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"roomy/lab3/internal/domain"
	"roomy/lab3/internal/usecase"
)

type availabilityStub struct {
	reservation usecase.Reservation
	err         error
}

func (s availabilityStub) Prepare(context.Context, int64, domain.Author, domain.Request) (usecase.Reservation, error) {
	return s.reservation, s.err
}

type unusedReservation struct{ closed bool }

func (*unusedReservation) Save(context.Context) (usecase.Receipt, error) { panic("unexpected save") }
func (r *unusedReservation) Close()                                      { r.closed = true }

func TestAvailabilityMiddleware(t *testing.T) {
	for _, tc := range []struct {
		name     string
		err      error
		status   int
		wantNext bool
	}{
		{"busy", fmt.Errorf("проверка занятости: %w", domain.ErrBusy), http.StatusConflict, false},
		{"free", nil, http.StatusNoContent, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reservation := &unusedReservation{}
			called := false
			handler := withAvailability(availabilityStub{reservation, tc.err}, func(w http.ResponseWriter, _ *http.Request, prepared usecase.Reservation) {
				called = true
				if prepared != reservation {
					t.Fatal("другая заявка")
				}
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest("POST", "/projects/1/bookings", strings.NewReader("{}"))
			req.SetPathValue("project", "1")
			req.Header.Set("Authorization", "Bearer demo")
			w := httptest.NewRecorder()
			handler(w, req)
			if w.Code != tc.status || called != tc.wantNext || reservation.closed != tc.wantNext {
				t.Fatalf("status=%d next=%v close=%v", w.Code, called, reservation.closed)
			}
		})
	}
}
