package repository

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"

	"github.com/lib/pq"

	"roomy/lab3/internal/domain"
	"roomy/lab3/internal/usecase"
)

type Postgres struct{ db *sql.DB }

func NewPostgres(db *sql.DB) *Postgres {
	return &Postgres{db: db}
}

type reservation struct {
	tx      *sql.Tx
	project int64
	author  domain.Author
	req     domain.Request
	member  sql.NullInt64
	status  string
	warning bool
}

func (r *Postgres) Prepare(ctx context.Context, project int64, author domain.Author, req domain.Request, check func(domain.Limits) error) (usecase.Reservation, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, err
	}
	p := &reservation{tx: tx, project: project, author: author, req: req}
	if err := p.checkAvailability(ctx, check); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

func (p *reservation) Close() { _ = p.tx.Rollback() }

func (p *reservation) checkAvailability(ctx context.Context, check func(domain.Limits) error) error {
	// Один проект — одна точка сериализации создания заявок и проверки квоты.
	var limits domain.Limits
	var guests, approval bool
	err := p.tx.QueryRowContext(ctx, `SELECT guests_allowed,approval_required,duration_minutes,horizon_days,active_limit
 FROM project WHERE id=$1 FOR UPDATE`, p.project).Scan(&guests, &approval, &limits.DurationMinutes, &limits.HorizonDays, &limits.ActiveLimit)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrAccess
	}
	if err != nil {
		return err
	}

	if p.author.Session != nil {
		var allowed bool
		err = p.tx.QueryRowContext(ctx, "SELECT id,can_book FROM project_member WHERE project_id=$1 AND session_hash=$2 FOR SHARE", p.project, p.author.Session).Scan(&p.member, &allowed)
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrAuth
		}
		if err != nil {
			return err
		}
		if !allowed {
			return domain.ErrAccess
		}
	} else if !guests {
		return domain.ErrAccess
	}

	err = p.tx.QueryRowContext(ctx, `SELECT count(*) FROM booking WHERE project_id=$1 AND status IN ('pending','confirmed')
 AND ends_at > clock_timestamp() AND (member_id=$2 OR lower(guest_email)=lower($3))`, p.project, p.member, p.author.Email).Scan(&limits.ActiveCount)
	if err != nil {
		return err
	}
	if err = check(limits); err != nil {
		return err
	}
	if err = lockResources(ctx, p.tx, p.project, p.req.Resources, !p.member.Valid); err != nil {
		return err
	}

	var busy, warning bool
	err = p.tx.QueryRowContext(ctx, `WITH occupied AS (
 SELECT resource_id FROM active_occupancy WHERE project_id=$1 AND starts_at<$4 AND ends_at>$3
 )
 SELECT EXISTS (SELECT 1 FROM resource r JOIN occupied o ON o.resource_id IN (r.id,r.room_id)
   WHERE r.project_id=$1 AND r.id=ANY($2)),
 EXISTS (SELECT 1 FROM resource child JOIN occupied o ON o.resource_id=child.id
   WHERE child.project_id=$1 AND child.room_id=ANY($2))`, p.project, pq.Array(p.req.Resources), p.req.Starts, p.req.Ends).Scan(&busy, &warning)
	if err != nil {
		return err
	}
	if busy {
		return domain.ErrBusy
	}

	p.status = "confirmed"
	p.warning = warning
	if approval {
		p.status = "pending"
	}
	return nil
}

func (p *reservation) Save(ctx context.Context) (usecase.Receipt, error) {
	receipt := usecase.Receipt{Status: p.status, EquipmentWarning: p.warning}
	var token string
	var digest any
	if !p.member.Valid {
		var secret [32]byte
		if _, err := rand.Read(secret[:]); err != nil {
			return usecase.Receipt{}, err
		}
		token = base64.RawURLEncoding.EncodeToString(secret[:])
		hash := sha256.Sum256([]byte(token))
		digest = hash[:]
	}
	err := p.tx.QueryRowContext(ctx, `INSERT INTO booking(project_id,member_id,guest_email,guest_hash,starts_at,ends_at,purpose,status)
 VALUES($1,$2,NULLIF($3,''),$4,$5,$6,$7,$8) RETURNING id`, p.project, p.member, p.author.Email, digest, p.req.Starts, p.req.Ends, p.req.Purpose, receipt.Status).Scan(&receipt.ID)
	if err != nil {
		return usecase.Receipt{}, err
	}
	_, err = p.tx.ExecContext(ctx, "INSERT INTO booking_item SELECT $1,$2,unnest($3::bigint[])", p.project, receipt.ID, pq.Array(p.req.Resources))
	if err != nil {
		return usecase.Receipt{}, err
	}
	_, err = p.tx.ExecContext(ctx, "INSERT INTO booking_event(project_id,booking_id,new_status) VALUES($1,$2,$3)", p.project, receipt.ID, receipt.Status)
	if err != nil {
		return usecase.Receipt{}, err
	}
	if !p.member.Valid {
		_, err = p.tx.ExecContext(ctx, "INSERT INTO guest_outbox VALUES($1,$2,$3)", p.project, receipt.ID, token)
		if err != nil {
			return usecase.Receipt{}, err
		}
	}
	if err = p.tx.Commit(); err != nil {
		return usecase.Receipt{}, err
	}
	return receipt, nil
}

func lockResources(ctx context.Context, tx *sql.Tx, project int64, ids []int64, guest bool) error {
	rows, err := tx.QueryContext(ctx, `SELECT id=ANY($2), available, bookable, published FROM resource
 WHERE project_id=$1 AND (id=ANY($2) OR id IN
 (SELECT room_id FROM resource WHERE project_id=$1 AND id=ANY($2)))
 ORDER BY id FOR UPDATE`, project, pq.Array(ids))
	if err != nil {
		return err
	}
	defer rows.Close()
	found := 0
	for rows.Next() {
		var selected, available, bookable, published bool
		if err := rows.Scan(&selected, &available, &bookable, &published); err != nil {
			return err
		}
		if !selected {
			continue
		}
		found++
		if !bookable || guest && !published {
			return domain.ErrAccess
		}
		if !available {
			return domain.ErrState
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if found != len(ids) {
		return domain.ErrAccess
	}
	return nil
}
