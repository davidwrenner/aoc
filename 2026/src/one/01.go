package one

import (
	"cmp"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func parse(fp string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return []string{}, err
	}
	return strings.Split(string(data), "\n"), nil
}

func countElements(in []string) (map[int]int, error) {
	counts := make(map[int]int)
	for _, str := range in {
		e, err := strconv.Atoi(str)
		if err != nil {
			return nil, err
		}
		counts[e] += 1
	}
	return counts, nil
}

func A(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	counts, err := countElements(in)
	if err != nil {
		return 0, err
	}
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})
	return sorted[0] * sorted[1] * sorted[2], nil
}

func B(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	counts, err := countElements(in)
	if err != nil {
		return 0, err
	}
	sorted := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		return cmp.Compare(counts[a], counts[b])
	})
	return sorted[0] * sorted[1] * sorted[2], nil
}
