package three

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
)

func parse(fp string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return []string{}, err
	}
	return strings.Split(string(data), "\n"), nil
}

func isTree(a byte) bool {
	return cmp.Compare(a, byte('#')) == 0
}

func A(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	count := 0
	for i := range len(in) {
		for j := range len(in[0]) {
			if !isTree(in[i][j]) {
				continue
			}
			for k := 1; i+k < len(in) && j+k < len(in); k++ {
				if isTree(in[i][j+k]) && isTree(in[i+k][j]) && isTree(in[i+k][j+k]) {
					count++
				}
			}
		}
	}
	return count, nil
}

func B(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	count := 0
	for i := range len(in) {
		for j := range len(in[0]) {
			for k := 1; i+k < len(in) && j+k < len(in); k++ {
				for r := range len(in) {
					if i+r >= len(in) || j+r >= len(in) || i+k-r < 0 || j+k-r < 0 || r >= k {
						continue
					}
					if isTree(in[i][j+r]) && isTree(in[i+r][j+k]) && isTree(in[i+k-r][j]) && isTree(in[i+k][j+k-r]) {
						count++
					}
				}
			}
		}
	}
	return count, nil
}
