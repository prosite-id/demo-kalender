package entity

import (
	"errors"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		title       string
		description string
		date        string
		wantErr     bool
	}{
		{name: "valid", title: "Ujian tengah semester", date: "2027-03-15"},
		{name: "blank title", title: "   ", date: "2027-03-15", wantErr: true},
		{name: "title too long", title: strings.Repeat("a", 121), date: "2027-03-15", wantErr: true},
		{name: "description too long", title: "Rapat", description: strings.Repeat("b", 1001), date: "2027-03-15", wantErr: true},
		{name: "wrong date format", title: "Libur", date: "15-03-2027", wantErr: true},
		{name: "impossible date", title: "Libur", date: "2027-02-30", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := Validate(tt.title, tt.description, tt.date)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalid) {
				t.Fatalf("Validate() error %v does not match ErrInvalid", err)
			}
		})
	}
}

func TestValidateMonth(t *testing.T) {
	t.Parallel()
	if err := ValidateMonth("2027-01"); err != nil {
		t.Fatalf("ValidateMonth(2027-01) = %v, want nil", err)
	}
	if err := ValidateMonth("2027-13"); !errors.Is(err, ErrInvalid) {
		t.Fatalf("ValidateMonth(2027-13) = %v, want ErrInvalid", err)
	}
}
