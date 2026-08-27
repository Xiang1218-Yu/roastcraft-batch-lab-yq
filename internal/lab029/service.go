package lab029

type ImportService struct{ Store *BatchStore }

func (s ImportService) Run(items []Batch) error {
	for _, item := range items {
		if err := s.Store.Append(item); err != nil {
			return err
		}
	}
	return nil
}
