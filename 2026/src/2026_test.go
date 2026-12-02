package src

import (
	"testing"

	"github.com/davidwrenner/aoc/2026/src/one"
	"github.com/davidwrenner/aoc/2026/src/two"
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
			fn:   one.A01,
			want: "186276",
		},
		{
			day:  1,
			part: B,
			f:    "01s.txt",
			fn:   one.B01,
			want: "193050",
		},
		{
			day:  2,
			part: A,
			f:    "02s.txt",
			fn:   two.A02,
			want: "16",
		},
		{
			day:  2,
			part: B,
			f:    "02s2.txt",
			fn:   two.B02,
			want: "32",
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
			fn:   one.A01,
		},
		{
			day:  1,
			part: B,
			f:    "01.txt",
			fn:   one.B01,
		},
		{
			day:  2,
			part: A,
			f:    "02.txt",
			fn:   two.A02,
		},
		{
			day:  2,
			part: B,
			f:    "02.txt",
			fn:   two.B02,
		},
	}
	for _, tt := range tests {
		got, err := tt.fn(tt.f)
		is.NoErr(err)
		t.Logf("2026.%d.%s: %s\n", tt.day, tt.part.String(), got)
	}
}
