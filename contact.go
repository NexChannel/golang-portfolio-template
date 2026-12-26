package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Pesan dari halaman Contact disimpan di file ini (tidak dikirim lewat email).
// Folder "data" tidak disajikan ke publik dan diabaikan oleh git.
const messageFile = "data/pesan.jsonl"

var messageLock sync.Mutex

type contactPage struct {
	Title, Page          string
	Sent                 bool
	Error                string
	Nama, Balasan, Pesan string
}

type message struct {
	Waktu   time.Time `json:"waktu"`
	Nama    string    `json:"nama"`
	Balasan string    `json:"balasan"`
	Pesan   string    `json:"pesan"`
}

func contactHandler(w http.ResponseWriter, r *http.Request) {
	page := contactPage{Title: "Contact, Nexchannel", Page: "contact"}

	if r.Method != http.MethodPost {
		page.Sent = r.URL.Query().Get("terkirim") == "1"
		renderContact(w, http.StatusOK, page)
		return
	}

	// Tolak kiriman dari situs lain
	if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		page.Error = "Pesan terlalu besar atau tidak terbaca."
		renderContact(w, http.StatusBadRequest, page)
		return
	}
	page.Nama = strings.TrimSpace(r.PostFormValue("nama"))
	page.Balasan = strings.TrimSpace(r.PostFormValue("balasan"))
	page.Pesan = strings.TrimSpace(r.PostFormValue("pesan"))

	// Kolom jebakan: hanya bot yang mengisinya
	if r.PostFormValue("situs") != "" {
		http.Redirect(w, r, "/contact", http.StatusSeeOther)
		return
	}

	if !valid(page.Nama, 80) || !valid(page.Balasan, 120) || !valid(page.Pesan, 2000) {
		page.Error = "Isi ketiga kolom. Nama maksimal 80, kontak 120, pesan 2000 karakter."
		renderContact(w, http.StatusBadRequest, page)
		return
	}

	if err := saveMessage(message{time.Now(), page.Nama, page.Balasan, page.Pesan}); err != nil {
		log.Println(err)
		page.Error = "Pesan belum tersimpan. Coba lagi sebentar."
		renderContact(w, http.StatusInternalServerError, page)
		return
	}
	http.Redirect(w, r, "/contact?terkirim=1", http.StatusSeeOther)
}

func valid(s string, max int) bool {
	// textarea mengirim baris baru sebagai \r\n, hitung sebagai satu karakter
	n := utf8.RuneCountInString(strings.ReplaceAll(s, "\r\n", "\n"))
	return n > 0 && n <= max
}

func saveMessage(m message) error {
	messageLock.Lock()
	defer messageLock.Unlock()

	if err := os.MkdirAll(filepath.Dir(messageFile), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(messageFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(f).Encode(m); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func renderContact(w http.ResponseWriter, status int, page contactPage) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := parsedtemplates.ExecuteTemplate(w, "contact.html", page); err != nil {
		log.Println(err)
	}
}
