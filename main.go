package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

// func ConvertToJson() string {
// 	jsonBytes, err := json.Marshal(dataMap)
// 	if err != nil {
// 		panic(err)
// 	}
// 	jsonString := string(jsonBytes)
// 	return jsonString
// }

func InitializeDB(path string) *sql.DB {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		fmt.Println("Error opening database:", err)
	}

	EventTable := `CREATE TABLE IF NOT EXISTS events (
    	"event_name" TEXT,
    	"user_id" TEXT,
    	"occurred_at" Integer,
    	"properties" TEXT
	);`

	_, err = db.Exec(EventTable)
	if err != nil {
		fmt.Println("Failed to create table: ", err)
	}

	return db
}

func main() {
	path := "./pulse.db"
	db := InitializeDB(path)
	defer db.Close()
	repo := NewRepository(db)
	service := NewService(repo)
	api := NewAPI(service)

	http.HandleFunc("/events", api.HandlePostEvents)
	http.HandleFunc("/summary", api.HandleSummary)
	http.HandleFunc("/funnel", api.HandleGetFunnel)
	http.HandleFunc("/retention", api.HandleRetention)
	http.HandleFunc("/users/", api.HandleTimeline)

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal("ListenAndServe: ", err)
	}

}
