package repository

import (
	"sort"
	"strings"
	"time"

	"roastcraft-batch-lab-yq/internal/domain"
	"roastcraft-batch-lab-yq/pkg/errors"
)

type ProfileRepository struct {
	Store *Store
}

func (r ProfileRepository) Save(profile domain.ProfileVersion) domain.ProfileVersion {
	unlock := r.Store.Lock()
	defer unlock()
	r.Store.Profiles[profile.ID] = profile
	return profile
}

func (r ProfileRepository) Get(id string) (domain.ProfileVersion, error) {
	unlock := r.Store.Read()
	defer unlock()
	value, ok := r.Store.Profiles[id]
	if !ok {
		return domain.ProfileVersion{}, errors.ErrNotFound
	}
	return value, nil
}

func (r ProfileRepository) List(name string) []domain.ProfileVersion {
	unlock := r.Store.Read()
	defer unlock()
	result := make([]domain.ProfileVersion, 0)
	for _, profile := range r.Store.Profiles {
		if name == "" || strings.Contains(strings.ToLower(profile.Name), strings.ToLower(name)) {
			result = append(result, profile)
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].CreatedAt.After(result[j].CreatedAt) })
	return result
}

func (r ProfileRepository) Published() []domain.ProfileVersion {
	result := r.List("")
	published := make([]domain.ProfileVersion, 0)
	for _, profile := range result {
		if profile.Status == domain.ProfilePublished {
			published = append(published, profile)
		}
	}
	return published
}

func (r ProfileRepository) Family(name, roastLevel string) []domain.ProfileVersion {
	result := make([]domain.ProfileVersion, 0)
	for _, profile := range r.List(name) {
		if roastLevel == "" || profile.RoastLevel == roastLevel {
			result = append(result, profile)
		}
	}
	return result
}

func (r ProfileRepository) Latest(name string) (domain.ProfileVersion, error) {
	items := r.List(name)
	if len(items) == 0 {
		return domain.ProfileVersion{}, errors.ErrNotFound
	}
	return items[0], nil
}

func (r ProfileRepository) CreatedAfter(after time.Time) []domain.ProfileVersion {
	result := make([]domain.ProfileVersion, 0)
	for _, profile := range r.List("") {
		if profile.CreatedAt.After(after) {
			result = append(result, profile)
		}
	}
	return result
}
