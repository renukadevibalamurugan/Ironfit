package handlers

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// ── Template helpers ──────────────────────────────────────────────────────────

// render executes a named template with the given data.
// Every page shares base.html (navbar + footer) and then its own content block.
func render(w http.ResponseWriter, name string, data any) {
	files := []string{
		filepath.Join("templates", "base.html"),
		filepath.Join("templates", name),
	}
	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		log.Printf("template parse error (%s): %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		log.Printf("template exec error (%s): %v", name, err)
	}
}

// jsonError writes a JSON error response.
func jsonError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// jsonOK writes a JSON success response.
func jsonOK(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payload)
}

// ── Page data structs ─────────────────────────────────────────────────────────

type PageData struct {
	Title       string
	ActiveNav   string
	User        *User // nil when logged out
	Flash       string
	FlashType   string // "success" | "error"
	Data        any
}

type User struct {
	Name  string
	Email string
}

// ── Page handlers ─────────────────────────────────────────────────────────────

func HomePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	render(w, "home.html", PageData{Title: "IRONFIT — Unleash Your Inner Strength", ActiveNav: "home"})
}

func AboutPage(w http.ResponseWriter, r *http.Request) {
	render(w, "about.html", PageData{Title: "About — IRONFIT", ActiveNav: "about"})
}

func ProgramsPage(w http.ResponseWriter, r *http.Request) {
	render(w, "programs.html", PageData{Title: "Programs — IRONFIT", ActiveNav: "programs"})
}

func TrainersPage(w http.ResponseWriter, r *http.Request) {
	render(w, "trainers.html", PageData{Title: "Trainers — IRONFIT", ActiveNav: "trainers"})
}

func PricingPage(w http.ResponseWriter, r *http.Request) {
	render(w, "pricing.html", PageData{Title: "Pricing — IRONFIT", ActiveNav: "pricing"})
}

func BlogPage(w http.ResponseWriter, r *http.Request) {
	render(w, "blog.html", PageData{Title: "Blog — IRONFIT", ActiveNav: "blog"})
}

func ContactPage(w http.ResponseWriter, r *http.Request) {
	render(w, "contact.html", PageData{Title: "Contact — IRONFIT", ActiveNav: "contact"})
}

func LoginPage(w http.ResponseWriter, r *http.Request) {
	render(w, "login.html", PageData{Title: "Login — IRONFIT"})
}

func SignupPage(w http.ResponseWriter, r *http.Request) {
	render(w, "signup.html", PageData{Title: "Join IRONFIT"})
}

func BookingPage(w http.ResponseWriter, r *http.Request) {
	render(w, "booking.html", PageData{Title: "Book a Session — IRONFIT"})
}

func DashboardPage(w http.ResponseWriter, r *http.Request) {
	// TODO: check session cookie; redirect to /login if not authenticated
	render(w, "dashboard.html", PageData{Title: "Dashboard — IRONFIT"})
}

// ── Form / API handlers ───────────────────────────────────────────────────────

type ContactRequest struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func ContactSubmit(w http.ResponseWriter, r *http.Request) {
	var req ContactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Email == "" || req.Message == "" {
		jsonError(w, "Name, email and message are required", http.StatusBadRequest)
		return
	}

	// TODO: send email via SMTP / save to DB
	log.Printf("Contact form: from=%s email=%s subject=%s", req.Name, req.Email, req.Subject)

	jsonOK(w, map[string]string{"message": "Message sent successfully!"})
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"` // signup only
}

func LoginSubmit(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	// TODO: validate credentials against DB (bcrypt compare)
	// TODO: set session cookie on success
	log.Printf("Login attempt: email=%s", req.Email)

	jsonOK(w, map[string]string{"message": "Login successful", "redirect": "/dashboard"})
}

func SignupSubmit(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		jsonError(w, "All fields are required", http.StatusBadRequest)
		return
	}
	// TODO: hash password with bcrypt, store in DB
	log.Printf("New signup: name=%s email=%s", req.Name, req.Email)

	jsonOK(w, map[string]string{"message": "Account created!", "redirect": "/dashboard"})
}

type BookingRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Service  string `json:"service"`
	Trainer  string `json:"trainer"`
	Date     string `json:"date"`
	Time     string `json:"time"`
	Notes    string `json:"notes"`
}

func BookingSubmit(w http.ResponseWriter, r *http.Request) {
	var req BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	// TODO: save booking to DB, send confirmation email
	log.Printf("Booking: name=%s service=%s date=%s", req.Name, req.Service, req.Date)

	jsonOK(w, map[string]string{"message": "Session booked successfully!"})
}

func Logout(w http.ResponseWriter, r *http.Request) {
	// TODO: clear session cookie
	http.SetCookie(w, &http.Cookie{Name: "session", MaxAge: -1})
	jsonOK(w, map[string]string{"redirect": "/"})
}
