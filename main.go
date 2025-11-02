package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

type User struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	City        string `json:"city"`
	TotalOrders int    `json:"total_orders"`
}

func main() {
	connStr := "host=localhost port=5432 user=postgres password=12345678 dbname=usersdb sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		city := r.URL.Query().Get("city")
		limitStr := r.URL.Query().Get("limit")
		offsetStr := r.URL.Query().Get("offset")

		query := `
			SELECT u.id, u.name, u.city, COUNT(o.id) as total_orders
			FROM users u
			LEFT JOIN orders o ON u.id = o.user_id
		`

		var conditions []string
		var params []interface{}
		paramIndex := 1

		if city != "" {
			conditions = append(conditions, fmt.Sprintf("u.city = $%d", paramIndex))
			params = append(params, city)
			paramIndex++
		}

		if len(conditions) > 0 {
			query += " WHERE " + strings.Join(conditions, " AND ")
		}

		query += " GROUP BY u.id ORDER BY total_orders DESC, u.id DESC"

		if limitStr != "" {
			limit, _ := strconv.Atoi(limitStr)
			query += fmt.Sprintf(" LIMIT $%d", paramIndex)
			params = append(params, limit)
			paramIndex++
		}

		if offsetStr != "" {
			offset, _ := strconv.Atoi(offsetStr)
			query += fmt.Sprintf(" OFFSET $%d", paramIndex)
			params = append(params, offset)
		}

		rows, err := db.Query(query, params...)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var users []User
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.City, &u.TotalOrders); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			users = append(users, u)
		}

		duration := time.Since(start)
		w.Header().Set("X-Query-Time", duration.String())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(users)
	})

	fmt.Println("Server started at http://localhost:8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}

}
