package booking

type Memory struct {
	bookings map[string]Booking
}

func NewMemoryStore() *Memory{
	return &Memory{
		bookings: map[string]Booking{},
	}
}

func (s * Memory) Book(b Booking) error{
	if _,existe s.bookings[b.seatID];existe{
		return fmt.Errorf("the seat is not available")
	}
	s.bookings[b.seatID]= b
	return nil
}
func (s* Memory)  ListBookings(movieID string)[]Booking{
	list := []Booking{}
	for _, b := range s.bookings{
		if b.movieID == movieID{
			list = append(list,b)
		}
	}
	return list
}