package client

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"uuid"
)

type ClientHandler struct {
	db *sql.DB
}

// NewAdminHandler acts as a constructor for dependency injection
func NewClientHandler(db *sql.DB) *ClientHandler {
	return &ClientHandler{db: db}
}

// Routes encapsulates all endpoints and middleware for this group
func (ch *ClientHandler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", ch.GetClient)
	mux.HandleFunc("POST /{$}", ch.RegisterClient)
	mux.HandleFunc("DELETE /{$}", ch.DeleteClient)

	return mux
}

func (ch ClientHandler) DeleteClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	params := r.URL.Query()
	param_client_id := params.Get("client_id")

	log.Printf("DELETE client_id=%s", param_client_id)

	if param_client_id == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("No client_id provided."))
		return
	}

	err := DeleteClient(r.Context(), ch.db, param_client_id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Error deleting client_id(%s).", param_client_id)))
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(fmt.Sprintf("client_id(%s) successfully deleted.", param_client_id)))
	return
}

func (ch ClientHandler) GetClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	params := r.URL.Query()
	param_client_id := params.Get("client_id")

	log.Printf("GET client_id=%s", param_client_id)

	if param_client_id == "" {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("No client_id provided."))
		return
	}

	c, err := GetClient(r.Context(), ch.db, param_client_id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf("Error fetching client_id(%s) details.", param_client_id)))
		return
	}

	clientData, err := json.Marshal(c)
	if err != nil {
		log.Fatal(err)
		w.Write([]byte("Error parsing client_id details."))

	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(clientData))
	return
}

func (ch ClientHandler) RegisterClient(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var c Client
	// unmarshal request payload
	err := json.NewDecoder(r.Body).Decode(&c)
	if err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Create a client_id & client_secret
	c.ClientId = uuid.NewV4().String()
	c.ClientSecret = rand.Text()

	err = RegisterClient(r.Context(), ch.db, c)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		log.Println(err)
		return
	}

	clientData, err := json.Marshal(c)
	if err != nil {
		log.Fatal(err)
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(clientData))
	return
}
