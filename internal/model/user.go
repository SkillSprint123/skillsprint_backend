package model

import "time"

type User struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email,omitempty"`
	Headline string `json:"headline"`
	Timezone string `json:"timezone"`
	IsAdmin  bool   `json:"is_admin"`
}

func Location(u User) *time.Location {
	loc, err := time.LoadLocation(u.Timezone)
	if err != nil {
		return time.UTC
	}
	return loc
}
