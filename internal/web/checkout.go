package web

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/thanoslabs/shop/internal/notify"
)

type offerItem struct {
	ProductID          string `json:"product_id"`
	Quantity           int    `json:"quantity"`
	ProposedPriceCents int64  `json:"proposed_price_cents"`
}

type offerSubmission struct {
	Name    string      `json:"name"`
	Contact string      `json:"contact"`
	Note    string      `json:"note"`
	Company string      `json:"company"`
	Items   []offerItem `json:"items"`
}

var submitMu sync.Mutex

type rateWindow struct {
	start time.Time
	count int
}

var submitWindows = map[string]rateWindow{}

func (s *Site) submitOffer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !sameOrigin(r) {
		http.Error(w, "Origin check failed.", http.StatusForbidden)
		return
	}
	if !allowSubmit(r) {
		http.Error(w, "Too many submissions. Please wait a minute and try again.", http.StatusTooManyRequests)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	var submission offerSubmission
	if err := json.NewDecoder(r.Body).Decode(&submission); err != nil {
		http.Error(w, "Please check the offer form and try again.", http.StatusBadRequest)
		return
	}
	if submission.Company != "" {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	submission.Name = strings.TrimSpace(submission.Name)
	submission.Contact = strings.TrimSpace(submission.Contact)
	submission.Note = strings.TrimSpace(submission.Note)
	if submission.Name == "" || len(submission.Name) > 100 || submission.Contact == "" || len(submission.Contact) > 200 || len(submission.Note) > 1000 || len(submission.Items) == 0 || len(submission.Items) > 50 {
		http.Error(w, "Please add a name, contact, and at least one item.", http.StatusBadRequest)
		return
	}
	if strings.Contains(submission.Contact, "\r") || strings.Contains(submission.Contact, "\n") {
		http.Error(w, "Please enter a valid contact.", http.StatusBadRequest)
		return
	}
	if strings.Contains(submission.Contact, "@") {
		if _, err := mail.ParseAddress(submission.Contact); err != nil {
			http.Error(w, "Please enter a valid email address or contact handle.", http.StatusBadRequest)
			return
		}
	}
	catalogData := s.store.Snapshot()
	var message strings.Builder
	fmt.Fprintf(&message, "Wishlist offer from %s\nContact: %s\n", submission.Name, submission.Contact)
	if submission.Note != "" {
		fmt.Fprintf(&message, "\nNote: %s\n", submission.Note)
	}
	message.WriteString("\nItems:\n")
	for _, item := range submission.Items {
		product, ok := s.store.Product(item.ProductID)
		if !ok || !product.AcceptOffers || item.Quantity < 1 || item.Quantity > 50 || item.ProposedPriceCents < 1 || item.ProposedPriceCents > 100000000000 {
			http.Error(w, "One of those wishes changed. Refresh the page and try again.", http.StatusBadRequest)
			return
		}
		fmt.Fprintf(&message, "- %s × %d | desired %s | offer %s\n", product.Name, item.Quantity, price(product.DesiredPriceCents, catalogData.Settings.Currency), price(item.ProposedPriceCents, catalogData.Settings.Currency))
	}
	if err := notify.Send(r.Context(), message.String()); err != nil {
		log.Printf("offer delivery failed: %v", err)
		http.Error(w, "I couldn't send that just now. Please try again in a moment.", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_, _ = io.WriteString(w, `{"ok":true,"message":"Your offer has been sent. Thank you!"}`)
}

func (s *Site) uploadedFile(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/uploads/")
	if path == "" || strings.Contains(path, "..") {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, s.config.DataDir+"/uploads/"+path)
}

func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	return err == nil && parsed.Host == r.Host && (parsed.Scheme == "https" || parsed.Scheme == "http")
}

func allowSubmit(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	now := time.Now()
	submitMu.Lock()
	defer submitMu.Unlock()
	for key, window := range submitWindows {
		if now.Sub(window.start) > time.Minute {
			delete(submitWindows, key)
		}
	}
	window, ok := submitWindows[host]
	if !ok || now.Sub(window.start) >= time.Minute {
		window = rateWindow{start: now}
	}
	if window.count >= 5 {
		submitWindows[host] = window
		return false
	}
	window.count++
	submitWindows[host] = window
	return true
}
