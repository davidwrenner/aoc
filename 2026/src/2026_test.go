package src

import (
	"testing"

	"github.com/matryer/is"
)

type section string

const (
	A section = "A"
	B section = "B"
)

func (s section) String() string {
	return string(s)
}

func Test_Small(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		day  int
		part section
		f    string // relative to ../input/
		fn   func(string) (string, error)
		want string
	}{
		{
			day:  1,
			part: A,
			f:    "01s.txt",
			fn:   A01,
			want: "186276",
		},
		{
			day:  1,
			part: B,
			f:    "01s.txt",
			fn:   B01,
			want: "193050",
		},
	}
	for _, tt := range tests {
		got, err := tt.fn(tt.f)
		is.NoErr(err)
		is.Equal(got, tt.want)
	}
}

// Test_Real is intended to be run with -v
func Test_Real(t *testing.T) {
	is := is.New(t)
	tests := []struct {
		day  int
		part section
		f    string // relative to ../input/
		fn   func(string) (string, error)
	}{
		{
			day:  1,
			part: A,
			f:    "01.txt",
			fn:   A01,
		},
		{
			day:  1,
			part: B,
			f:    "01.txt",
			fn:   B01,
		},
	}
	for _, tt := range tests {
		got, err := tt.fn(tt.f)
		is.NoErr(err)
		t.Logf("2026.%d.%s: %s\n", tt.day, tt.part.String(), got)
	}
}
