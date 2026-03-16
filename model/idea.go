package model

import (
	"fmt"
	"regexp"
)

var dateRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

type Idea struct {
	ID        int64  `json:"id"`
	Date      string `json:"date"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func ValidateDate(date string) error {
	if !dateRe.MatchString(date) {
		return fmt.Errorf("date must be YYYY-MM-DD")
	}
	return nil
}
