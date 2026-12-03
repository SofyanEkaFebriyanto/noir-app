package api

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestSubmitKantorCommand menguji pengiriman perintah ke Kantor AI:
// sukses (200 + ok + id), gagal HTTP 500, dan gagal tidak terjangkau.
// Jalur gagal di sini yang dipakai handlePerintah untuk pesan suara
// "Perintah gagal terkirim, coba lagi."
func TestSubmitKantorCommand(t *testing.T) {
	old := kantorCommandsURL
	defer func() { kantorCommandsURL = old }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Sukses: server palsu balas ok + id perintah.
	okSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, mau POST", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("content-type = %s, mau application/json", ct)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"command":{"id":"cmd-tes123","status":"baru"}}`)
	}))
	defer okSrv.Close()
	kantorCommandsURL = okSrv.URL + "/api/commands"
	id, err := submitKantorCommand(ctx, "[TES] perintah suara noir-web")
	if err != nil {
		t.Fatalf("kasus sukses: %v", err)
	}
	if id != "cmd-tes123" {
		t.Fatalf("id = %q, mau cmd-tes123", id)
	}

	// Gagal: HTTP 500 dari Kantor.
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer badSrv.Close()
	kantorCommandsURL = badSrv.URL + "/api/commands"
	if _, err := submitKantorCommand(ctx, "tes"); err == nil {
		t.Fatal("HTTP 500 harus mengembalikan error")
	}

	// Gagal: endpoint tidak terjangkau (connection refused).
	kantorCommandsURL = "http://127.0.0.1:9/tidak-ada"
	if _, err := submitKantorCommand(ctx, "tes"); err == nil {
		t.Fatal("connection refused harus mengembalikan error")
	}
}
