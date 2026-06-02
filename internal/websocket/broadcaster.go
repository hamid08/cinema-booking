package websocket

// SeatBroadcaster اینترفیسی که هندلر برای ارسال بروزرسانی به آن نیاز دارد
type SeatBroadcaster interface {
	BroadcastSeats(movieID string, seats interface{})
}
