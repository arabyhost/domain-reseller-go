package domainreseller

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type seen struct{ method, uri, auth, body string }

// serve answers each call in turn; an empty answer closes the connection without one.
func serve(t *testing.T, answers ...string) (*Client, *[]seen) {
	t.Helper()
	calls := []seen{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		calls = append(calls, seen{r.Method, r.URL.RequestURI(), r.Header.Get("Authorization"), string(body)})
		if len(answers) == 0 {
			t.Errorf("one call too many: %s %s", r.Method, r.URL)

			return
		}
		answer := answers[0]
		answers = answers[1:]
		if answer == "" {
			connection, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)

				return
			}
			connection.Close()

			return
		}
		if strings.HasPrefix(answer, `{"error"`) {
			w.WriteHeader(http.StatusPaymentRequired)
		}
		if strings.HasPrefix(answer, "<") {
			w.WriteHeader(http.StatusBadGateway)
		}
		io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)
	client, err := New("ahdp_test")
	if err != nil {
		t.Fatal(err)
	}
	client.base = server.URL

	return client, &calls
}

func equal(t *testing.T, want, got any) {
	t.Helper()
	if want != got {
		t.Errorf("want %v, got %v", want, got)
	}
}

func TestCheck(t *testing.T) {
	client, calls := serve(t, `{"data":[{"domain":"example.com","available":true,"reason":null,"price":{"register":"13.37","currency":"USD"}},{"domain":"taken.com","available":null,"reason":"try_again"}]}`)
	rows, err := client.Check(context.Background(), "example.com", "taken.com")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, true, rows[0].Available)
	equal(t, "13.37", rows[0].Price.Register)
	equal(t, false, rows[1].Available)
	equal(t, "try_again", rows[1].Reason)
	equal(t, seen{"POST", "/domains/check", "Bearer ahdp_test", `{"domains":["example.com","taken.com"]}`}, (*calls)[0])
}

func TestPurchaseWithoutAnswerIsSentAgainWithTheSameID(t *testing.T) {
	client, calls := serve(t, "", `{"data":{"order":{"id":381,"status":"pending"},"domain":null,"balance":"1.00","warnings":[]}}`)
	placed, err := client.Register(context.Background(), Registration{Domain: "example.com", RequestID: "invoice-1", Contact: Contact{Name: "Omar Said", Country: "EG"}})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, int64(381), placed.Order.ID)
	equal(t, true, placed.Pending())
	equal(t, 2, len(*calls))
	equal(t, (*calls)[0].body, (*calls)[1].body)
	equal(t, true, strings.Contains((*calls)[1].body, `"request_id":"invoice-1"`))
}

func TestPurchaseNeedsARequestID(t *testing.T) {
	client, calls := serve(t)
	if _, err := client.Renew(context.Background(), "example.com", 1, " "); err == nil {
		t.Error("it was accepted")
	}
	equal(t, 0, len(*calls))
}

func TestErrorKeepsItsCodeAndIsNotSentAgain(t *testing.T) {
	client, calls := serve(t, `{"error":{"code":"insufficient_balance","message":"Too low.","balance":"4.10"}}`)
	_, err := client.Renew(context.Background(), "example.com", 1, "invoice-2")
	equal(t, "insufficient_balance", Code(err))
	equal(t, "4.10", err.(*Error).Details["balance"])
	equal(t, 1, len(*calls))
}

func TestAnswerThatIsNotJSON(t *testing.T) {
	client, _ := serve(t, "<html>Bad gateway</html>")
	_, err := client.Account(context.Background())
	equal(t, "http_502", Code(err))
}

func TestSettings(t *testing.T) {
	client, calls := serve(t,
		`{"data":{"domain":"example.com","active":true,"records":[{"type":"MX","host":"@","value":"mail.example.com","priority":0}],"forward":null,"nameservers":[]}}`,
		`{"data":{"domain":"example.com","active":true,"records":[],"forward":null,"nameservers":[]}}`,
		`{"data":{"defaults":null}}`,
		`{"data":{"domain":"example.com","auth_code":"EPP-1","locked":false}}`,
		`{"data":[{"domain":"a.com","status":"active","expires_at":null,"dns":null}],"meta":{"page":1,"per_page":100,"total":1,"last_page":1}}`,
	)
	ctx := context.Background()
	zero := 0
	state, err := client.SetDNS(ctx, "example.com", DNS{Records: []Record{{Type: "MX", Host: "@", Value: "mail.example.com", Priority: &zero}}})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "mail.example.com", state.Records[0].Value)
	equal(t, `{"records":[{"type":"MX","host":"@","value":"mail.example.com","priority":0}],"forward":null}`, (*calls)[0].body)
	if _, err := client.SetDNS(ctx, "example.com", DNS{}); err != nil {
		t.Fatal(err)
	}
	equal(t, `{"records":[],"forward":null}`, (*calls)[1].body)
	if err := client.SetDefaults(ctx, nil); err != nil {
		t.Fatal(err)
	}
	equal(t, `{"mode":null}`, (*calls)[2].body)
	code, err := client.AuthCode(ctx, "example.com")
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "EPP-1", code)
	rows, page, err := client.Domains(ctx, "active", 1)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "a.com", rows[0].Domain)
	equal(t, 1, page.LastPage)
	equal(t, "/domains?page=1&per_page=100&status=active", (*calls)[4].uri)
}

func TestOneRecord(t *testing.T) {
	client, calls := serve(t,
		`{"data":{"domain":"example.com","record":{"id":"01KD4X9Q7M3R5T8V0W2Y4Z6B8C","type":"TXT","host":"_acme-challenge","value":"abc"}}}`,
		`{"data":{"domain":"example.com","removed":"01KD4X9Q7M3R5T8V0W2Y4Z6B8C"}}`,
		`{"data":{"domain":"example.com","active":true,"records":[],"forward":null,"nameservers":[]}}`,
	)
	ctx := context.Background()
	record, err := client.AddRecord(ctx, "example.com", Record{ID: "never sent", Type: "TXT", Host: "_acme-challenge", Value: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	equal(t, "01KD4X9Q7M3R5T8V0W2Y4Z6B8C", record.ID)
	equal(t, "/domains/example.com/dns/records", (*calls)[0].uri)
	equal(t, `{"type":"TXT","host":"_acme-challenge","value":"abc"}`, (*calls)[0].body)
	if err := client.RemoveRecord(ctx, "example.com", record.ID); err != nil {
		t.Fatal(err)
	}
	equal(t, "DELETE", (*calls)[1].method)
	equal(t, "/domains/example.com/dns/records/01KD4X9Q7M3R5T8V0W2Y4Z6B8C", (*calls)[1].uri)
	read := []Record{*record}
	if _, err := client.SetDNS(ctx, "example.com", DNS{Records: read}); err != nil {
		t.Fatal(err)
	}
	equal(t, `{"records":[{"type":"TXT","host":"_acme-challenge","value":"abc"}],"forward":null}`, (*calls)[2].body)
	equal(t, "01KD4X9Q7M3R5T8V0W2Y4Z6B8C", read[0].ID)
}

func TestAKeyOfAnotherKindIsRefused(t *testing.T) {
	if _, err := New("ah_other"); err == nil {
		t.Error("it was accepted")
	}
}
