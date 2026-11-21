package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/ledger/internal/ledger"
	"example.com/ledger/internal/memstore"
)

func TestAPI(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := New(ledger.NewService(memstore.New()), logger)

	// 上から順に実行する。前のリクエストの結果を、次のリクエストが前提にする
	steps := []struct {
		name       string
		method     string
		path       string
		key        string
		body       string
		wantStatus int
		wantField  string // 応答のJSONで確かめるキー
		wantValue  any
	}{
		{"口座を作る", "POST", "/accounts", "", `{"id":"alice"}`, 201, "id", "alice"},
		{"もう1つ作る", "POST", "/accounts", "", `{"id":"bob"}`, 201, "id", "bob"},
		{"同じ口座は作れない", "POST", "/accounts", "", `{"id":"bob"}`, 409, "code", "account_exists"},
		{"入金する", "POST", "/deposits", "d1", `{"account":"alice","amount":1000}`, 201, "amount", 1000.0},
		{"送金する", "POST", "/transfers", "t1", `{"from":"alice","to":"bob","amount":300}`, 201, "amount", 300.0},
		{"同じキーでもう一度", "POST", "/transfers", "t1", `{"from":"alice","to":"bob","amount":300}`, 201, "id", "t1"},
		{"残高は1回ぶんだけ減る", "GET", "/accounts/alice", "", "", 200, "balance", 700.0},
		{"キーの使い回し", "POST", "/transfers", "t1", `{"from":"alice","to":"bob","amount":1}`, 409, "code", "idempotency_key_reused"},
		{"残高が足りない", "POST", "/transfers", "t2", `{"from":"alice","to":"bob","amount":9999}`, 422, "code", "insufficient_funds"},
		{"キーがない", "POST", "/transfers", "", `{"from":"alice","to":"bob","amount":1}`, 400, "code", "invalid_request"},
		{"JSONでない", "POST", "/transfers", "t3", `amount=1`, 400, "code", "invalid_json"},
		{"知らない口座", "GET", "/accounts/carol", "", "", 404, "code", "account_not_found"},
	}
	for _, st := range steps {
		t.Run(st.name, func(t *testing.T) {
			req := httptest.NewRequest(st.method, st.path, strings.NewReader(st.body))
			if st.key != "" {
				req.Header.Set("Idempotency-Key", st.key)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != st.wantStatus {
				t.Fatalf("status = %d, want %d（body: %s）", rec.Code, st.wantStatus, rec.Body)
			}
			var got map[string]any
			if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got[st.wantField] != st.wantValue {
				t.Errorf("%s = %v, want %v", st.wantField, got[st.wantField], st.wantValue)
			}
		})
	}

	// 一覧は配列で返る
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/accounts/alice/entries", nil))
	var entries []ledger.Entry
	if err := json.NewDecoder(rec.Body).Decode(&entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Errorf("aliceの記録 = %d件, want 2", len(entries))
	}
}
