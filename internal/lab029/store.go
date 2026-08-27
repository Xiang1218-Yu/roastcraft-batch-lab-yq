package lab029

type BatchStore struct{ Items []Batch }

func (s *BatchStore) Append(b Batch) error {
	if b.ID == "bad" {
		return ErrInvalid
	}
	s.Items = append(s.Items, b)
	return nil
}
