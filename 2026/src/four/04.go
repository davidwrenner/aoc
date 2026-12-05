package four

import (
	"os"
	"path/filepath"
	"strings"
)

const illegible = "?"
const inf = 999999999999

func parse(fp string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return []string{}, nil
	}
	return strings.Split(string(data), "\n"), nil
}

func trySolveWithSize(barcode string, size int) int {
	conditions := make(map[int]string)
	for pos := range barcode {
		curr := string(barcode[pos])
		val, exists := conditions[pos%size]
		if !exists || val == illegible {
			conditions[pos%size] = curr
		} else if curr == val || curr == illegible {
			continue
		} else {
			return inf
		}
	}
	return size
}

func solve(barcode string) int {
	instructions := inf
	size := 1
	for instructions == inf {
		instructions = trySolveWithSize(barcode, size)
		size++
	}
	return instructions
}

func A(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	instructions := 0
	for _, barcode := range in {
		instructions += solve(barcode)
	}
	return instructions, nil
}

func B(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	return solve(strings.Join(in, "")), nil
}
