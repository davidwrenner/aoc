package two

import (
	"cmp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const waypoints = "roygbv"

func parse(fp string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return []string{}, err
	}
	return strings.Split(string(data), "\n"), nil
}

func dist(from, to string) int {
	f := strings.Index(waypoints, from)
	t := strings.Index(waypoints, to)
	d := 0
	for f != t || d == 0 {
		d += 1
		f += 1
		f %= len(waypoints)
	}
	return d
}

func A02(fp string) (string, error) {
	in, err := parse(fp)
	if err != nil {
		return "", err
	}
	distance := 0
	for _, op := range in[0] {
		distance += dist(string(waypoints[distance%len(waypoints)]), string(op))
	}
	return strconv.Itoa(distance), nil
}

var priority = map[string]int{
	"o": 5,
	"y": 4,
	"g": 3,
	"b": 2,
	"v": 1,
	"r": 0,
}

func optimalProgram(src string) string {
	chars := strings.Split(src, "")
	sorted := slices.SortedFunc(slices.Values(chars), func(a, b string) int {
		return cmp.Compare(priority[a], priority[b])
	})
	return strings.Join(sorted, "")
}

func B02(fp string) (string, error) {
	in, err := parse(fp)
	if err != nil {
		return "", err
	}
	distance := 0
	for _, op := range optimalProgram(in[0]) {
		distance += dist(string(waypoints[distance%len(waypoints)]), string(op))
	}
	return strconv.Itoa(distance), nil
}
