package main

import (
	"log"
	"net/http"

	"ironfit/handlers"
)

func main() {
	mux := http.NewServeMux()

	// Static files (CSS, JS, images)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Page routes
	mux.HandleFunc("/", handlers.HomePage)
	mux.HandleFunc("/about", handlers.AboutPage)
	mux.HandleFunc("/programs", handlers.ProgramsPage)
	mux.HandleFunc("/trainers", handlers.TrainersPage)
	mux.HandleFunc("/pricing", handlers.PricingPage)
	mux.HandleFunc("/blog", handlers.BlogPage)
	mux.HandleFunc("/contact", handlers.ContactPage)
	mux.HandleFunc("/login", handlers.LoginPage)
	mux.HandleFunc("/signup", handlers.SignupPage)
	mux.HandleFunc("/booking", handlers.BookingPage)
	mux.HandleFunc("/dashboard", handlers.DashboardPage)

	// API / form handlers
	mux.HandleFunc("POST /api/contact", handlers.ContactSubmit)
	mux.HandleFunc("POST /api/login", handlers.LoginSubmit)
	mux.HandleFunc("POST /api/signup", handlers.SignupSubmit)
	mux.HandleFunc("POST /api/booking", handlers.BookingSubmit)
	mux.HandleFunc("POST /api/logout", handlers.Logout)

	log.Println("IRONFIT server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
