package internal

import "errors"

var (
	ErrSeatAlreadyBooked = errors.New("Seat already booked");
)
type Booking struct {
	ID string
	MovieID string
	SeatID string
	UserID string
	Status string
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

