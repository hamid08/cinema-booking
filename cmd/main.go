package main

import (
	"cinema-booking/internal/adapters/redis"
	"cinema-booking/internal/booking"
	"cinema-booking/internal/utils"
	"fmt"
	"log"
	"net/http"

	internal_ws "cinema-booking/internal/websocket"

	"github.com/gorilla/websocket"
	"github.com/joho/godotenv"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func serveWs(hub *internal_ws.Hub, w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	// خواندن پیام subscribe
	var msg struct {
		Type    string `json:"type"`
		MovieID string `json:"movie_id"`
	}
	if err := conn.ReadJSON(&msg); err != nil || msg.Type != "subscribe" || msg.MovieID == "" {
		conn.Close()
		return
	}
	client := &internal_ws.Client{
		Hub:     hub,
		Conn:    conn,
		Send:    make(chan []byte, 256),
		MovieID: msg.MovieID,
	}
	hub.Register <- client
	go client.WritePump()
	go client.ReadPump()
}

func main() {

	if err := godotenv.Load("../.env"); err != nil {
		log.Println("No .env file found")
	}

	hub := internal_ws.NewHub()
	go hub.Run()

	mux := http.NewServeMux() // use for routing : Get,Post,...

	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index2.html")
	})

	store := booking.NewRedisStore(redis.NewClient())
	// store := booking.NewMemoryStore()
	// store := booking.NewConcurentStore()
	svc := booking.NewService(store)

	bookingHandler := booking.NewHandler(svc, hub)

	mux.HandleFunc("GET /movies", listMovies)
	mux.HandleFunc("GET /movies/{movieID}/seats", bookingHandler.ListSeats)
	mux.HandleFunc("POST /movies/{movieID}/seats/{seatID}/hold", bookingHandler.HoldSeat)

	mux.HandleFunc("PUT /sessions/{sessionID}/confirm", bookingHandler.ConfirmSession)
	mux.HandleFunc("DELETE /sessions/{sessionID}", bookingHandler.ReleaseSession)

	// WebSocket endpoint
	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	fmt.Println("app running on port 9090!")
	if err := http.ListenAndServe(":9090", mux); err != nil {
		log.Fatal(err)
	}
}

var movies = []movieResponse{
	{ID: "inception", Title: "Inception", Rows: 5, SeatsPerRow: 8},
	{ID: "dune", Title: "Dune: Part Two", Rows: 4, SeatsPerRow: 6},
}

func listMovies(w http.ResponseWriter, r *http.Request) {
	utils.WriteJSON(w, http.StatusOK, movies)
}

type movieResponse struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Rows        int    `json:"rows"`
	SeatsPerRow int    `json:"seats_per_row"`
}
