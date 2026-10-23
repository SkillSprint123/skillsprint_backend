package model

type Overview struct {
	User     User     `json:"user"`
	Plan     Plan     `json:"plan"`
	Progress Progress `json:"progress"`
}
