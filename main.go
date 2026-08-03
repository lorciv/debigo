package main

import (
	"database/sql"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID        int
	Name      string
	CreatedAt time.Time
}

func userList(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL)

	log.Print("connecting to db")
	db, err := sql.Open("sqlite", "db.sqlite")
	if err != nil {
		log.Printf("could not connect to database: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	log.Print("connected")

	var users []User
	rows, err := db.Query("SELECT user_id, name, created_at FROM user")
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.CreatedAt); err != nil {
			log.Printf("could not scan row: %s", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		users = append(users, u)
	}
	log.Printf("read %d users", len(users))

	t, err := template.ParseFiles("user_list.html")
	if err != nil {
		log.Printf("could not execute template: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	t.Execute(w, users)
}

func userGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	fmt.Fprintf(w, "User id=%s", id)
}

func transactionList(w http.ResponseWriter, r *http.Request) {
	n := 99
	fmt.Fprintf(w, "Transactions (total: %d)", n)
}

func transactionCreate(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Create transaction")
}

func main() {
	http.HandleFunc("GET /users/", userList)
	http.HandleFunc("GET /users/{id}", userGet)
	http.HandleFunc("GET /transactions/", transactionList)
	http.HandleFunc("POST /transactions/", transactionCreate)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
