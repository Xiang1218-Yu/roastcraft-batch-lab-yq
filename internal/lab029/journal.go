package lab029

type Journal struct{ Entries []string }

func (j *Journal) Record(id string) { j.Entries = append(j.Entries, id) }
