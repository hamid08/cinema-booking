package booking

import (
	"context"
	"sync"
)

type ConcurentStore struct {
	bookings map[string]Booking
	sync.RWMutex
}

func NewConcurentStore() *ConcurentStore {
	return &ConcurentStore{
		bookings: map[string]Booking{},
	}
}

func (s *ConcurentStore) Book(b Booking) (Booking, error) {
	s.Lock()
	defer s.Unlock()

	if _, exists := s.bookings[b.SeatID]; exists {
		return Booking{}, ErrSeatAlreadyBooked
	}

	s.bookings[b.SeatID] = b
	return Booking{}, nil
}

func (s *ConcurentStore) ListBookings(movieID string) []Booking {
	s.RLock()
	defer s.RUnlock()

	var result []Booking
	for _, b := range s.bookings {
		if b.MovieID == movieID {
			result = append(result, b)
		}
	}
	return result
}

func (s *ConcurentStore) Confirm(ctx context.Context, sessionID string, userID string) (Booking, error) {

	return Booking{}, nil
}
func (s *ConcurentStore) Release(ctx context.Context, sessionID string, userID string) error {
	return nil

}
