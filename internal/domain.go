package internal

import (
	"errors"
	"time"
)

var (
	ErrSeatAlreadyBooked = errors.New("Seat already booked");
)
type Booking struct {
	ID        string
	MovieID   string
	SeatID    string
	UserID    string
	Status    string
	ExpiresAt time.Time
}
type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
type Movie struct {
	ID string
	Name string

}
type User struct {
	ID string
	Name string
}
type Seat struct {
	ID string
	Auditorium string
	SeatNumber string
}

