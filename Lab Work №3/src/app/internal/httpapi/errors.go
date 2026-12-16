package httpapi

import (
	"errors"
	"net/http"

	"roomy/lab3/internal/domain"
)

var bookingErrors = []struct {
	cause  error
	status int
}{
	{domain.ErrInput, http.StatusBadRequest},
	{domain.ErrAuth, http.StatusUnauthorized},
	{domain.ErrAccess, http.StatusForbidden},
	{domain.ErrBusy, http.StatusConflict},
	{domain.ErrState, http.StatusConflict},
	{domain.ErrPeriod, http.StatusConflict},
	{domain.ErrLimit, http.StatusConflict},
}

func writeBookingError(w http.ResponseWriter, err error) {
	for _, entry := range bookingErrors {
		if errors.Is(err, entry.cause) {
			if entry.status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", "Bearer")
			}
			http.Error(w, err.Error(), entry.status)
			return
		}
	}
	http.Error(w, "ошибка сохранения", http.StatusInternalServerError)
}
