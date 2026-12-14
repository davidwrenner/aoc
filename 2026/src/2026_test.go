package src

import (
	"fmt"
	"testing"

	"github.com/davidwrenner/aoc/2026/src/eight"
	"github.com/davidwrenner/aoc/2026/src/five"
	"github.com/davidwrenner/aoc/2026/src/four"
	"github.com/davidwrenner/aoc/2026/src/one"
	"github.com/davidwrenner/aoc/2026/src/six"
	"github.com/davidwrenner/aoc/2026/src/three"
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
	tests := []struct {
		day   int
		part  section
		f     string // relative to ../input/
		fn    func(string) (int, error)
		fnStr func(string) (string, error)
		want  any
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
		{
			day:  3,
			part: A,
			f:    "03s.txt",
			fn:   three.A,
			want: 2,
		},
		{
			day:  3,
			part: A,
			f:    "03s2.txt",
			fn:   three.A,
			want: 5,
		},
		{
			day:  3,
			part: A,
			f:    "03s3.txt",
			fn:   three.A,
			want: 30,
		},
		{
			day:  3,
			part: A,
			f:    "03s4.txt",
			fn:   three.A,
			want: 1,
		},
		{
			day:  3,
			part: B,
			f:    "03s5.txt",
			fn:   three.B,
			want: 1,
		},
		{
			day:  3,
			part: B,
			f:    "03s6.txt",
			fn:   three.B,
			want: 5,
		},
		{
			day:  3,
			part: B,
			f:    "03s7.txt",
			fn:   three.B,
			want: 196,
		},
		{
			day:  3,
			part: B,
			f:    "03s8.txt",
			fn:   three.B,
			want: 6,
		},
		{
			day:  3,
			part: B,
			f:    "03s9.txt",
			fn:   three.B,
			want: 1,
		},
		{
			day:  3,
			part: B,
			f:    "03s10.txt",
			fn:   three.B,
			want: 6,
		},
		{
			day:  4,
			part: A,
			f:    "04s.txt",
			fn:   four.A,
			want: 16,
		},
		{
			day:  4,
			part: A,
			f:    "04s2.txt",
			fn:   four.B,
			want: 16,
		},
		{
			day:  5,
			part: A,
			f:    "05s.txt",
			fn:   five.A,
			want: 4268,
		},
		{
			day:  5,
			part: B,
			f:    "05s.txt",
			fn:   five.B,
			want: 35332647,
		},
		{
			day:  6,
			part: A,
			f:    "06s.txt",
			fn:   six.A,
			want: 6,
		},
		{
			day:   6,
			part:  B,
			f:     "06s.txt",
			fnStr: six.B,
			want:  "12,22",
		},
		{
			day:   8,
			part:  A,
			f:     "08s.txt",
			fnStr: eight.A,
			want:  "dceacbed",
		},
		{
			day:   8,
			part:  B,
			f:     "08s.txt",
			fnStr: eight.B,
			want:  "edebcaac",
		},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("2026.%d.%s", tt.day, tt.part.String()), func(t *testing.T) {
			is := is.New(t)
			if tt.fn != nil {
				got, err := tt.fn(tt.f)
				is.NoErr(err)
				is.Equal(got, tt.want)
			}
			if tt.fnStr != nil {
				got, err := tt.fnStr(tt.f)
				is.NoErr(err)
				is.Equal(got, tt.want)
			}
		})
	}
}

// Test_Real is intended to be run with -v
func Test_Real(t *testing.T) {
	tests := []struct {
		day   int
		part  section
		f     string // relative to ../input/
		fn    func(string) (int, error)
		fnStr func(string) (string, error)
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
		{
			day:  3,
			part: A,
			f:    "03.txt",
			fn:   three.A,
		},
		{
			day:  3,
			part: B,
			f:    "03.txt",
			fn:   three.B,
		},
		{
			day:  4,
			part: A,
			f:    "04.txt",
			fn:   four.A,
		},
		{
			day:  4,
			part: B,
			f:    "04.txt",
			fn:   four.B,
		},
		{
			day:  5,
			part: A,
			f:    "05.txt",
			fn:   five.A,
		},
		{
			day:  5,
			part: B,
			f:    "05.txt",
			fn:   five.B,
		},
		{
			day:  6,
			part: A,
			f:    "06.txt",
			fn:   six.A,
		},
		{
			day:   6,
			part:  B,
			f:     "06.txt",
			fnStr: six.B,
		},
		{
			day:   8,
			part:  A,
			f:     "08.txt",
			fnStr: eight.A,
		},
		{
			day:   8,
			part:  B,
			f:     "08.txt",
			fnStr: eight.B,
		},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("2026.%d.%s", tt.day, tt.part.String()), func(t *testing.T) {
			is := is.New(t)
			if tt.fn != nil {
				got, err := tt.fn(tt.f)
				is.NoErr(err)
				t.Logf("2026.%d.%s: %d\n", tt.day, tt.part.String(), got)
			}
			if tt.fnStr != nil {
				got, err := tt.fnStr(tt.f)
				is.NoErr(err)
				t.Logf("2026.%d.%s: %s\n", tt.day, tt.part.String(), got)
			}
		})
	}
}
