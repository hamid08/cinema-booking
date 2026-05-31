package booking

import "context"

type MemoryStore struct {
	bookings map[string]Booking
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		bookings: map[string]Booking{},
	}
}

func (s *MemoryStore) Book(b Booking) (Booking, error) {
	if _, exists := s.bookings[b.SeatID]; exists {
		return Booking{}, ErrSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b
	return s.bookings[b.SeatID], nil
}

func (s *MemoryStore) ListBookings(movieID string) []Booking {
	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}

func (s *MemoryStore) Confirm(ctx context.Context, sessionID string, userID string) (Booking, error) {

	return Booking{}, nil
}
func (s *MemoryStore) Release(ctx context.Context, sessionID string, userID string) error {
	return nil

}
