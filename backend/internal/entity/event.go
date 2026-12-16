// Package entity holds the calendar's business objects and the rules that check them.
package entity

import (
	"strings"
	"time"
	"unicode/utf8"
)

// DateLayout is the only date format the calendar stores: YYYY-MM-DD.
const DateLayout = "2006-01-02"

// MonthLayout is the format of a month filter: YYYY-MM.
const MonthLayout = "2006-01"

const (
	maxTitleRunes       = 120
	maxDescriptionRunes = 1000
)

// Event is one entry on the calendar: a title on one day.
type Event struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Date        string    `json:"date"`
	CreatedAt   time.Time `json:"created_at"`
}

// Validate reports whether a new event may be stored. A failure is an InvalidError.
func Validate(title, description, date string) error {
	if strings.TrimSpace(title) == "" {
		return InvalidError{Message: "Judul wajib diisi."}
	}
	if utf8.RuneCountInString(title) > maxTitleRunes {
		return InvalidError{Message: "Judul maksimal 120 karakter."}
	}
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return InvalidError{Message: "Deskripsi maksimal 1000 karakter."}
	}
	if _, err := time.Parse(DateLayout, date); err != nil {
		return InvalidError{Message: "Tanggal harus berformat YYYY-MM-DD."}
	}
	return nil
}

// ValidateMonth reports whether month is a YYYY-MM value. A failure is an InvalidError.
func ValidateMonth(month string) error {
	if _, err := time.Parse(MonthLayout, month); err != nil {
		return InvalidError{Message: "Bulan harus berformat YYYY-MM."}
	}
	return nil
}
