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
		fn   func(string) (int, error)
		want int
	}{
		{
			day:  1,
			part: A,
			f:    "01s.txt",
			fn:   one.A,
			want: 186276,
		},
		{
			day:  1,
			part: B,
			f:    "01s.txt",
			fn:   one.B,
			want: 193050,
		},
		{
			day:  2,
			part: A,
			f:    "02s.txt",
			fn:   two.A,
			want: 16,
		},
		{
			day:  2,
			part: B,
			f:    "02s2.txt",
			fn:   two.B,
			want: 32,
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
		fn   func(string) (int, error)
	}{
		{
			day:  1,
			part: A,
			f:    "01.txt",
			fn:   one.A,
		},
		{
			day:  1,
			part: B,
			f:    "01.txt",
			fn:   one.B,
		},
		{
			day:  2,
			part: A,
			f:    "02.txt",
			fn:   two.A,
		},
		{
			day:  2,
			part: B,
			f:    "02.txt",
			fn:   two.B,
		},
	}
	for _, tt := range tests {
		got, err := tt.fn(tt.f)
		is.NoErr(err)
		t.Logf("2026.%d.%s: %d\n", tt.day, tt.part.String(), got)
	}
}
