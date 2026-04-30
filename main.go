package main

import (
	"encoding/json"
	"math/rand"
	"net/http"
)

type Quote struct {
	Text   string `json:"text"`
	Author string `json:"author"`
}

var quotes = []Quote{
	{"Stay hungry, stay foolish", "Steve Jobs"},
	{"Code is like humor. When you have to explain it, it’s bad.", "Cory House"},
}

func home(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("🚀 Welcome to Smart Quote API"))
}

// GET all quotes
func getQuotes(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(quotes)
}

// GET random quote
func randomQuote(w http.ResponseWriter, r *http.Request) {
	q := quotes[rand.Intn(len(quotes))]
	json.NewEncoder(w).Encode(q)
}

// POST new quote
func addQuote(w http.ResponseWriter, r *http.Request) {
	var newQuote Quote
	json.NewDecoder(r.Body).Decode(&newQuote)
	quotes = append(quotes, newQuote)
	json.NewEncoder(w).Encode(newQuote)
}

func main() {
	http.HandleFunc("/", home)
	http.HandleFunc("/quotes", getQuotes)
	http.HandleFunc("/quotes/random", randomQuote)
	http.HandleFunc("/quotes/add", addQuote)

	http.ListenAndServe(":8080", nil)
}