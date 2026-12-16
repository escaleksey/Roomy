package httpapi

import (
	"encoding/json"
	"net/http"

	"roomy/lab3/internal/usecase"
)

func Routes(service AvailabilityChecker) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /projects/{project}/bookings", withAvailability(service, createBooking))
	return mux
}

func createBooking(w http.ResponseWriter, r *http.Request, reservation usecase.Reservation) {
	receipt, err := reservation.Save(r.Context())
	if err != nil {
		writeBookingError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(receipt)
}
