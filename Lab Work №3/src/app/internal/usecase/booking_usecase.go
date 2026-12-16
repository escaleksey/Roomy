package usecase

import (
	"context"
	"time"

	"roomy/lab3/internal/domain"
)

type Receipt struct {
	ID               int64  `json:"id"`
	Status           string `json:"status"`
	EquipmentWarning bool   `json:"equipment_warning,omitempty"`
}

// Reservation удерживает проверенные ресурсы до Save или Close.
// Close освобождает блокировки, если заявка не была сохранена.
type Reservation interface {
	Save(context.Context) (Receipt, error)
	Close()
}

type Repository interface {
	Prepare(context.Context, int64, domain.Author, domain.Request, func(domain.Limits) error) (Reservation, error)
}
type BookingUseCase struct {
	Repository Repository
	Policy     domain.Policy
	Now        func() time.Time
}

func (s BookingUseCase) Prepare(ctx context.Context, project int64, a domain.Author, r domain.Request) (Reservation, error) {
	r.Starts = r.Starts.UTC().Truncate(time.Microsecond)
	r.Ends = r.Ends.UTC().Truncate(time.Microsecond)
	if err := r.Validate(); err != nil {
		return nil, err
	}
	return s.Repository.Prepare(ctx, project, a, r, func(l domain.Limits) error { return s.Policy.Check(r, l, s.Now().UTC()) })
}
