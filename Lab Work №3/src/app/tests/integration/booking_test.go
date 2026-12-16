package integration_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"roomy/lab3/internal/domain"
	"roomy/lab3/internal/httpapi"
	"roomy/lab3/internal/repository"
	"roomy/lab3/internal/usecase"
)

func TestReservePostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("задайте TEST_DATABASE_URL для интеграционного теста")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	admin, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer admin.Close()
	schema := fmt.Sprintf("roomy_lab3_%d", time.Now().UnixNano())
	if _, err = admin.Exec("CREATE SCHEMA " + schema); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := admin.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	}()
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := sql.Open("postgres", u.String())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, file := range []string{"../../sql/schema.sql", "../../sql/demo.sql"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(string(data)); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Now().UTC().Truncate(time.Second)
	h := httpapi.Routes(usecase.BookingUseCase{
		Repository: repository.NewPostgres(db),
		Policy:     domain.Policy{domain.IntervalRule{}, domain.QuotaRule{}},
		Now:        func() time.Time { return now },
	})
	request := func(offset time.Duration, ids ...int64) domain.Request {
		start := now.Add(offset)
		return domain.Request{Starts: start, Ends: start.Add(time.Hour), Resources: ids, Purpose: "Встреча"}
	}
	call := func(project int, token string, r domain.Request) (int, usecase.Receipt) {
		body, _ := json.Marshal(r)
		req := httptest.NewRequest("POST", fmt.Sprintf("/projects/%d/bookings", project), bytes.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		var out usecase.Receipt
		if w.Code == 201 {
			_ = json.Unmarshal(w.Body.Bytes(), &out)
		}
		return w.Code, out
	}
	expect := func(project int, token string, r domain.Request, want int) usecase.Receipt {
		t.Helper()
		got, out := call(project, token, r)
		if got != want {
			t.Fatalf("project=%d resources=%v got %d want %d", project, r.Resources, got, want)
		}
		return out
	}
	count := func(q string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	r := request(24*time.Hour, 10, 11)
	if out := expect(1, "member_demo", r, 201); out.Status != "confirmed" || out.ID <= 0 {
		t.Fatal(out)
	}
	expect(1, "member_demo", request(24*time.Hour, 11), 409)
	expect(1, "member_demo", request(25*time.Hour, 11), 201)
	if out := expect(1, "member_demo", request(25*time.Hour, 10), 201); !out.EquipmentWarning {
		t.Fatal("нет предупреждения о занятой технике")
	}
	if out := expect(2, "member_review", request(24*time.Hour, 10), 201); out.Status != "pending" {
		t.Fatal(out)
	}
	expect(2, "member_review", request(24*time.Hour, 10), 409)
	expect(2, "member_demo", request(26*time.Hour, 10), 401)
	expect(1, "member_demo", request(26*time.Hour, 13), 409)
	expect(1, "member_demo", request(26*time.Hour, 99), 403)
	exec("UPDATE project_member SET can_book=false WHERE project_id=1")
	expect(1, "member_demo", request(26*time.Hour, 10), 403)
	exec("UPDATE project_member SET can_book=true WHERE project_id=1")
	expect(1, "member_demo", request(366*24*time.Hour, 10), 409)
	long := request(48*time.Hour, 10)
	long.Ends = long.Starts.Add(3 * time.Hour)
	expect(1, "member_demo", long, 409)
	exec("UPDATE project SET active_limit=1 WHERE id=1")
	expect(1, "member_demo", request(26*time.Hour, 10), 409)
	exec("UPDATE project SET active_limit=500 WHERE id=1")
	guest := request(30*time.Hour, 10)
	expect(1, "", guest, 400)
	guest.Email = "guest@example.org"
	expect(2, "", guest, 403)
	guest.Resources = []int64{12}
	expect(1, "", guest, 403)
	guest.Resources = []int64{10}
	exec("ALTER TABLE guest_outbox ADD CONSTRAINT force_failure CHECK(false)")
	before := count("SELECT count(*) FROM booking")
	expect(1, "", guest, 500)
	if count("SELECT count(*) FROM booking") != before {
		t.Fatal("неполный откат")
	}
	exec("ALTER TABLE guest_outbox DROP CONSTRAINT force_failure")
	expect(1, "", guest, 201)
	if count("SELECT count(*) FROM guest_outbox o JOIN booking b USING(project_id) WHERE o.booking_id=b.id AND b.guest_hash=sha256(convert_to(o.link_token,'UTF8'))") != 1 {
		t.Fatal("не создано задание на гостевую ссылку")
	}
	before = count("SELECT count(*) FROM booking")
	items := count("SELECT count(*) FROM booking_item")
	events := count("SELECT count(*) FROM booking_event")
	for i := 0; i < 100; i++ {
		slot := time.Duration(100+i) * time.Hour
		r := request(slot, 10)
		results := make(chan int, 10)
		start := make(chan struct{})
		for j := 0; j < 10; j++ {
			go func() { <-start; code, _ := call(1, "member_demo", r); results <- code }()
		}
		close(start)
		wins := 0
		for j := 0; j < 10; j++ {
			switch code := <-results; code {
			case 201:
				wins++
			case 409:
			default:
				t.Fatalf("гонка: %d", code)
			}
		}
		if wins != 1 {
			t.Fatalf("слот %d, создано %d", i, wins)
		}
		expect(1, "member_demo", request(slot, 12, 10), 409)
	}
	if count("SELECT count(*) FROM booking") != before+100 || count("SELECT count(*) FROM booking_item") != items+100 || count("SELECT count(*) FROM booking_event") != events+100 {
		t.Fatal("обнаружены лишние записи")
	}
}
