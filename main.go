package main

import (
	"encoding/json"
	"html/template"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"sync"
	"time"
)

type LocalizedString struct {
	Ru string `json:"ru"`
	En string `json:"en"`
	Kk string `json:"kk"`
}

type Concert struct {
	ID    int             `json:"id"`
	City  LocalizedString `json:"city"`
	Venue string          `json:"venue"`
	Date  string          `json:"date"`
}

type Artist struct {
	ID        int             `json:"id"`
	Name      LocalizedString `json:"name"`
	Image     string          `json:"image"`
	StartYear int             `json:"start_year"`
	Members   []string        `json:"members"`
	Concerts  []Concert       `json:"concerts"`
}

type ConcertResp struct {
	ConcertID int    `json:"concertId"`
	ArtistID  int    `json:"artistId"`
	Artist    string `json:"artist"`
	Image     string `json:"image"`
	City      string `json:"city"`
	Venue     string `json:"venue"`
	Date      string `json:"date"`
}

var (
	artists      []Artist
	mu           sync.RWMutex
	bookingsFile = "data/bookings.json"
)

func main() {
	if err := loadArtists("data/artists.json"); err != nil {
		log.Fatalf("failed to load artists: %v", err)
	}

	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/artist/", artistPageHandler)

	http.HandleFunc("/api/concerts", concertsAPIHandler)
	http.HandleFunc("/api/artist/", artistAPIHandler)
	http.HandleFunc("/api/buy", buyAPIHandler)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Payment endpoints (mock FreedomPay)
	http.HandleFunc("/create-payment", createPaymentHandler) // expects POST with booking
	http.HandleFunc("/mock-pay", mockPayPageHandler)         // mock payment gateway page
	http.HandleFunc("/mock-callback", mockCallbackHandler)   // simulates gateway calling our callback
	http.HandleFunc("/payment-result", paymentResultHandler) // show result after payment

	addr := ":8080"
	log.Printf("Server listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func loadArtists(fn string) error {
	b, err := os.ReadFile(fn)
	if err != nil {
		return err
	}
	var arr []Artist
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	mu.Lock()
	artists = arr
	mu.Unlock()
	return nil
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	f := path.Join("templates", "index.html")
	tmpl := template.Must(template.ParseFiles(f))
	if err := tmpl.Execute(w, nil); err != nil {
		log.Println("template execute:", err)
	}
}

func artistPageHandler(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/artist/")
	idStr = strings.Trim(idStr, "/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mu.RLock()
	var a *Artist
	for i := range artists {
		if artists[i].ID == id {
			a = &artists[i]
			break
		}
	}
	mu.RUnlock()
	if a == nil {
		http.NotFound(w, r)
		return
	}
	f := path.Join("templates", "artist.html")
	tmpl := template.Must(template.ParseFiles(f))
	if err := tmpl.Execute(w, struct{ Artist *Artist }{Artist: a}); err != nil {
		log.Println("template execute artist:", err)
	}
}

func concertsAPIHandler(w http.ResponseWriter, r *http.Request) {
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = "ru"
	}

	resp := []ConcertResp{}
	mu.RLock()
	for _, a := range artists {
		for _, c := range a.Concerts {
			city := pickLang(c.City, lang)
			artistName := pickLang(a.Name, lang)
			resp = append(resp, ConcertResp{
				ConcertID: c.ID,
				ArtistID:  a.ID,
				Artist:    artistName,
				Image:     a.Image,
				City:      city,
				Venue:     c.Venue,
				Date:      c.Date,
			})
		}
	}
	mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func artistAPIHandler(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/api/artist/")
	p = strings.Trim(p, "/")
	if p == "" {
		http.Error(w, "id required", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(p)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	lang := r.URL.Query().Get("lang")
	if lang == "" {
		lang = "ru"
	}
	mu.RLock()
	defer mu.RUnlock()
	for _, a := range artists {
		if a.ID == id {
			type ArtistResp struct {
				ID        int      `json:"id"`
				Name      string   `json:"name"`
				Image     string   `json:"image"`
				Members   []string `json:"members"`
				StartYear int      `json:"start_year"`
				Concerts  []struct {
					ID    int    `json:"id"`
					City  string `json:"city"`
					Venue string `json:"venue"`
					Date  string `json:"date"`
				} `json:"concerts"`
			}
			ar := ArtistResp{ID: a.ID, Name: pickLang(a.Name, lang), Image: a.Image, Members: a.Members, StartYear: a.StartYear}
			for _, c := range a.Concerts {
				ar.Concerts = append(ar.Concerts, struct {
					ID    int    `json:"id"`
					City  string `json:"city"`
					Venue string `json:"venue"`
					Date  string `json:"date"`
				}{ID: c.ID, City: pickLang(c.City, lang), Venue: c.Venue, Date: c.Date})
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(ar)
			return
		}
	}
	http.NotFound(w, r)
}

// Booking struct to save
type Booking struct {
	ConcertID int       `json:"concertId"`
	Artist    string    `json:"artist"`
	City      string    `json:"city"`
	Venue     string    `json:"venue"`
	Date      string    `json:"date"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Lang      string    `json:"lang"`
	Time      time.Time `json:"time"`
}

func buyAPIHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		ConcertID int    `json:"concertId"`
		Name      string `json:"name"`
		Email     string `json:"email"`
		Phone     string `json:"phone"`
		Lang      string `json:"lang"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	// validate
	if body.ConcertID == 0 || body.Name == "" || body.Email == "" {
		http.Error(w, "missing fields", http.StatusBadRequest)
		return
	}
	// find concert
	mu.RLock()
	var found bool
	var info ConcertResp
	for _, a := range artists {
		for _, c := range a.Concerts {
			if c.ID == body.ConcertID {
				found = true
				info = ConcertResp{ConcertID: c.ID, ArtistID: a.ID, Artist: pickLang(a.Name, body.Lang), Image: a.Image, City: pickLang(c.City, body.Lang), Venue: c.Venue, Date: c.Date}
				break
			}
		}
		if found {
			break
		}
	}
	mu.RUnlock()
	if !found {
		http.Error(w, "concert not found", http.StatusBadRequest)
		return
	}
	booking := Booking{
		ConcertID: body.ConcertID,
		Artist:    info.Artist,
		City:      info.City,
		Venue:     info.Venue,
		Date:      info.Date,
		Name:      body.Name,
		Email:     body.Email,
		Phone:     body.Phone,
		Lang:      body.Lang,
		Time:      time.Now(),
	}
	// append to file
	if err := appendBooking(booking); err != nil {
		log.Println("append booking err:", err)
		http.Error(w, "failed to save booking", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{"ok": true, "message": localizedMessage(body.Lang), "booking": booking})
}

func appendBooking(b Booking) error {
	mu.Lock()
	defer mu.Unlock()
	var arr []Booking
	if data, err := os.ReadFile(bookingsFile); err == nil {
		_ = json.Unmarshal(data, &arr)
	}
	arr = append(arr, b)
	buf, err := json.MarshalIndent(arr, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(bookingsFile, buf, 0644); err != nil {
		return err
	}
	return nil
}

func localizedMessage(lang string) string {
	switch lang {
	case "kk":
		return "Билет сәтті брондалды!"
	case "en":
		return "Ticket booked successfully!"
	default:
		return "Билет успешно забронирован!"
	}
}

func createPaymentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	var body struct {
		Booking map[string]interface{} `json:"booking"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	// create a mock payment session id
	session := randString(24)
	// store session mapping temporarily in a file (simple)
	sessFile := "data/payment_sessions.json"
	var sessions map[string]map[string]interface{}
	_ = sessions
	var arr map[string]map[string]interface{}
	arr = make(map[string]map[string]interface{})
	// read existing
	if data, err := os.ReadFile(sessFile); err == nil {
		json.Unmarshal(data, &arr)
	}
	arr[session] = body.Booking
	buf, _ := json.MarshalIndent(arr, "", "  ")
	os.WriteFile(sessFile, buf, 0644)
	// return payment_url (mock)
	payUrl := "/mock-pay?session=" + session
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"payment_url": payUrl})
}

func mockPayPageHandler(w http.ResponseWriter, r *http.Request) {
	session := r.URL.Query().Get("session")
	if session == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}
	// show simple payment page with Pay button
	html := `<html><head><meta name="viewport" content="width=device-width,initial-scale=1"><title>FreedomPay (mock)</title></head><body><h2>FreedomPay Mock Gateway</h2><p>Session: ` + session + `</p><form method="POST" action="/mock-callback"><input type="hidden" name="session" value="` + session + `"/><button type="submit">Pay (mock)</button></form></body></html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func mockCallbackHandler(w http.ResponseWriter, r *http.Request) {
	// gateway posts session and status
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	session := r.FormValue("session")
	if session == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}
	// read session booking
	sessFile := "data/payment_sessions.json"
	var arr map[string]map[string]interface{}
	arr = make(map[string]map[string]interface{})
	if data, err := os.ReadFile(sessFile); err == nil {
		json.Unmarshal(data, &arr)
	}
	booking, ok := arr[session]
	if !ok {
		http.Error(w, "session not found", http.StatusBadRequest)
		return
	}
	// simulate payment success: mark booking in bookings.json as paid by matching booking fields (email+concertId)
	email, _ := booking["email"].(string)
	concertIdF := booking["concertId"]
	concertId := 0
	switch v := concertIdF.(type) {
	case float64:
		concertId = int(v)
	case int:
		concertId = v
	}
	// update bookings.json
	bfile := "data/bookings.json"
	var arrB []map[string]interface{}
	if data, err := os.ReadFile(bfile); err == nil {
		json.Unmarshal(data, &arrB)
	}
	for i := range arrB {
		if arrB[i]["email"] == email && int(arrB[i]["concertId"].(float64)) == concertId {
			arrB[i]["status"] = "paid"
			arrB[i]["paid_at"] = time.Now().Format(time.RFC3339)
		}
	}
	buf, _ := json.MarshalIndent(arrB, "", "  ")
	os.WriteFile(bfile, buf, 0644)
	// redirect to payment result page
	http.Redirect(w, r, "/payment-result?session="+session, http.StatusSeeOther)
}

func paymentResultHandler(w http.ResponseWriter, r *http.Request) {
	session := r.URL.Query().Get("session")
	if session == "" {
		http.Error(w, "session required", http.StatusBadRequest)
		return
	}
	// simple page
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte("<html><body><h2>Payment successful (mock)</h2><p>Спасибо, оплата прошла успешно.</p><a href=\"/\">Back to site</a></body></html>"))
}

func randString(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	for i := range b {
		b[i] = "abcdefghijklmnopqrstuvwxyz0123456789"[int(b[i])%36]
	}
	return string(b)
}

func pickLang(s LocalizedString, lang string) string {
	switch lang {
	case "en":
		if s.En != "" {
			return s.En
		}
		return s.Ru
	case "kk":
		if s.Kk != "" {
			return s.Kk
		}
		return s.Ru
	default:
		return s.Ru
	}
}
