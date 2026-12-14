package eight

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func parse(fp string) (string, int, int, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return "", 0, 0, err
	}
	in := strings.Split(string(data), "\n")
	seed := strings.Split(in[0], " ")[1]
	s := strings.Split(in[1], " ")[2]
	start, err := strconv.Atoi(s)
	if err != nil {
		return "", 0, 0, err
	}
	l := strings.Split(in[2], " ")[2]
	length, err := strconv.Atoi(l)
	if err != nil {
		return "", 0, 0, err
	}
	return seed, start, length, nil
}

func A(fp string) (string, error) {
	seed, start, length, err := parse(fp)
	if err != nil {
		return "", err
	}
	nn := 1
	for n := 1; len(seed) < length+start; n++ {
		sub := []rune(seed[n-1 : nn])
		nn += 2
		slices.Reverse(sub)
		seed += string(sub)
	}
	return seed[start-1 : start+length-1], nil
}

func B(fp string) (string, error) {
	seed, start, length, err := parse(fp)
	if err != nil {
		return "", err
	}
	big := 100_000_000_000_000 + start
	n := 1
	for ; n*(n+1) < 2*(length+big); n++ {
		// min n to satisfy sum of first `n` natural numbers formula
	}
	lenExpanded := len(seed) + n*(n+1)/2
	offset := lenExpanded - (big + length)
	ee := 1
	for e := 1; len(seed) < length+offset+n; e++ {
		sub := []rune(seed[e-1 : ee])
		ee += 2
		slices.Reverse(sub)
		seed += string(sub)
	}
	runes := []rune(seed[n+offset : n+offset+length])
	slices.Reverse(runes)
	return string(runes), nil
}
