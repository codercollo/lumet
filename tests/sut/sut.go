package sut

import "database/sql"

type SUT struct {
	BaseURL string
	DB      *sql.DB
}

func Start() (*SUT, error) {
	return &SUT{}, nil
}

func (s *SUT) Teardown() error {
	return nil
}
