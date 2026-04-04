package booking

type BookingService struct {
	store BookingStore
}

func NewService(store BookingStore) *BookingService {
	return &BookingService{store}
}

func (s *BookingService) Book(b Booking) error {
	err := s.store.Book(b)
	if err != nil {
		return err
	}
	return nil
}
