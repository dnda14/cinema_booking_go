package booking

type Booking struct {
	ID string
	movieID string
	userID string
	seatID string
	status string
}

type BookingStore interface {
	Book(b Booking) error
	ListBookings(movieID string) []Booking
}
