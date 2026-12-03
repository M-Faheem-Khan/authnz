package main

import (
	"log"
	"m-faheem-khan/oauth2/pkg/client"
	database "m-faheem-khan/oauth2/pkg/db"
	"net/http"
	"time"
)

func main() {
	srv_addr := ":8080"

	db, err := database.New("./oauth2.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	client.NewStore(db).SetupClientTable()

	ch := client.NewClientHandler(db.Write)

	rootMux := http.NewServeMux()
	rootMux.Handle("/client/", http.StripPrefix("/client", ch.Routes()))

	server := &http.Server{
		Addr:         srv_addr,
		Handler:      rootMux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Starting Server(%s).\n", srv_addr)
	log.Fatal(server.ListenAndServe())
}
