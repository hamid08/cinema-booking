package booking

import (
	"cinema-booking/internal/utils"
	"cinema-booking/internal/websocket"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

type handler struct {
	svc *Service
	hub *websocket.Hub
}

func NewHandler(svc *Service, hub *websocket.Hub) *handler {
	return &handler{svc, hub}
}

type holdSeatRequest struct {
	UserID string `json:"user_id"`
}

func (h *handler) broadcastSeats(movieID string) {
	bookings := h.svc.ListBookings(movieID)
	seats := make([]seatInfo, 0, len(bookings))
	for _, b := range bookings {
		seats = append(seats, seatInfo{
			SeatID:    b.SeatID,
			UserID:    b.UserID,
			Booked:    b.Status != "waiting",
			Confirmed: b.Status == "confirmed",
		})
	}
	h.hub.BroadcastSeats(movieID, seats)
}

func (h *handler) HoldSeat(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")
	seatID := r.PathValue("seatID")

	var req holdSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: "invalid request"})
		return
	}

	data := Booking{
		UserID:    req.UserID,
		SeatID:    seatID,
		MovieID:   movieID,
		ExpiresAt: time.Now().Add(10 * time.Second),
		Status:    "waiting",
	}

	session, err := h.svc.Book(data)
	if err != nil {
		log.Println(err)
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: err.Error()})
		return
	}

	// پخش بروزرسانی به همه کاربرانی که این فیلم را تماشا می‌کنند
	h.broadcastSeats(movieID)

	type holdResponse struct {
		SessionID string `json:"session_id"`
		MovieID   string `json:"movieID"`
		SeatID    string `json:"seat_id"`
		ExpiresAt string `json:"expires_at"`
	}

	utils.WriteJSON(w, http.StatusCreated, holdResponse{
		SeatID:    seatID,
		MovieID:   session.MovieID,
		SessionID: session.ID,
		ExpiresAt: session.ExpiresAt.Format(time.RFC3339),
	})
}

func (h *handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	movieID := r.PathValue("movieID")

	bookings := h.svc.ListBookings(movieID)

	seats := make([]seatInfo, 0, len(bookings))
	for _, b := range bookings {
		seats = append(seats, seatInfo{
			SeatID:    b.SeatID,
			UserID:    b.UserID,
			Booked:    b.Status != "waiting",
			Confirmed: b.Status == "confirmed",
		})
	}

	utils.WriteJSON(w, http.StatusOK, seats)
}

type seatInfo struct {
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Booked    bool   `json:"booked"`
	Confirmed bool   `json:"confirmed"`
}

type errorResponse struct {
	Message string `json:"message"`
}

func (h *handler) ConfirmSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	var req holdSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: "invalid request"})
		return
	}
	if req.UserID == "" {
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: "user_id required"})
		return
	}

	session, err := h.svc.ConfirmSeat(r.Context(), sessionID, req.UserID)
	if err != nil {
		utils.WriteJSON(w, http.StatusConflict, errorResponse{Message: err.Error()})
		return
	}

	// پخش بروزرسانی برای فیلم مربوطه
	h.broadcastSeats(session.MovieID)

	utils.WriteJSON(w, http.StatusOK, sessionResponse{
		SessionID: session.ID,
		MovieID:   session.MovieID,
		SeatID:    session.SeatID,
		UserID:    req.UserID,
		Status:    session.Status,
	})
}

type sessionResponse struct {
	SessionID string `json:"session_id"`
	MovieID   string `json:"movie_id"`
	SeatID    string `json:"seat_id"`
	UserID    string `json:"user_id"`
	Status    string `json:"status"`
	ExpiresAt string `json:"expires_at,omitempty"`
}

func (h *handler) ReleaseSession(w http.ResponseWriter, r *http.Request) {
	sessionID := r.PathValue("sessionID")

	var req holdSeatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Println(err)
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: "invalid request"})
		return
	}
	if req.UserID == "" {
		utils.WriteJSON(w, http.StatusBadRequest, errorResponse{Message: "user_id required"})
		return
	}

	session, _, err := h.svc.GetSession(r.Context(), sessionID, req.UserID) // نیاز به پیاده‌سازی این متد در سرویس
	if err != nil {
		log.Println(err)
		utils.WriteJSON(w, http.StatusNotFound, errorResponse{Message: "session not found"})
		return
	}

	err2 := h.svc.ReleaseSeat(r.Context(), sessionID, req.UserID)
	if err2 != nil {
		log.Println(err2)
		utils.WriteJSON(w, http.StatusConflict, errorResponse{Message: err2.Error()})
		return
	}

	// پخش بروزرسانی برای فیلم مربوطه
	h.broadcastSeats(session.MovieID)

	w.WriteHeader(http.StatusNoContent)
}
