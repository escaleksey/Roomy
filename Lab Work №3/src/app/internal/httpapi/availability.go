package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"roomy/lab3/internal/domain"
	"roomy/lab3/internal/usecase"
)

type AvailabilityChecker interface {
	Prepare(context.Context, int64, domain.Author, domain.Request) (usecase.Reservation, error)
}

func withAvailability(service AvailabilityChecker, next func(http.ResponseWriter, *http.Request, usecase.Reservation)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		project, err := strconv.ParseInt(r.PathValue("project"), 10, 64)
		var input domain.Request
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
		dec.DisallowUnknownFields()
		if err != nil || project <= 0 || dec.Decode(&input) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "некорректный запрос", http.StatusBadRequest)
			return
		}
		author, err := Identify(r.Header.Get("Authorization"), input.Email)
		if err != nil {
			writeBookingError(w, err)
			return
		}
		reservation, err := service.Prepare(r.Context(), project, author, input)
		if err != nil {
			writeBookingError(w, err)
			return
		}
		defer reservation.Close()
		next(w, r, reservation)
	}
}
