package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/lib/pq"

	"roomy/lab3/internal/domain"
	"roomy/lab3/internal/httpapi"
	"roomy/lab3/internal/repository"
	"roomy/lab3/internal/usecase"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("задайте DATABASE_URL")
	}
	connector, err := pq.NewConnector(dsn)
	if err != nil {
		return err
	}
	db := sql.OpenDB(connector)
	defer db.Close()
	if err := db.Ping(); err != nil {
		return err
	}

	service := usecase.BookingUseCase{
		Repository: repository.NewPostgres(db),
		Policy:     domain.Policy{domain.IntervalRule{}, domain.QuotaRule{}},
		Now:        time.Now,
	}
	addr := os.Getenv("ROOMY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}
	server := http.Server{Addr: addr, Handler: httpapi.Routes(service), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("Roomy: %s", addr)
	return server.ListenAndServe()
}
