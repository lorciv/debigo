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
	defer db.Close()
	log.Print("connected")

	var users []User
	rows, err := db.Query("SELECT user_id, name, created_at FROM user")
	if err != nil {
		log.Printf("could not read user list: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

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

type Expense struct {
	ID        int
	Name      string
	Amount    float64
	Payer     User
	CreatedAt time.Time
}

func expenseList(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL)

	log.Print("connecting to db")
	db, err := sql.Open("sqlite", "db.sqlite")
	if err != nil {
		log.Printf("could not connect to database: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer db.Close()
	log.Print("connected")

	var expenses []Expense
	query := "SELECT expense_id, expense.name, expense.amount, expense.payer_id, user.name, user.created_at, expense.created_at FROM expense JOIN user ON expense.payer_id = user.user_id"
	rows, err := db.Query(query)
	if err != nil {
		log.Printf("could not read expense list: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	for rows.Next() {
		var e Expense
		if err := rows.Scan(&e.ID, &e.Name, &e.Amount, &e.Payer.ID, &e.Payer.Name, &e.Payer.CreatedAt, &e.CreatedAt); err != nil {
			log.Printf("could not scan expense: %s", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		expenses = append(expenses, e)
	}
	log.Printf("read %d expenses", len(expenses))

	t, err := template.ParseFiles("expense_list.html")
	if err != nil {
		log.Printf("could not execute template: %s", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	t.Execute(w, expenses)
}

func main() {
	http.HandleFunc("GET /users/", userList)
	http.HandleFunc("GET /users/{id}", userGet)
	http.HandleFunc("GET /expenses/", expenseList)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
