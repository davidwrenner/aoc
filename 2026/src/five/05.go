package five

import (
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func parse(fp string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join("../input", fp))
	if err != nil {
		return nil, err
	}
	return strings.Split(string(data), "\n"), nil
}

func eval(key int, op string) int {
	switch {
	case strings.Contains(op, "bksp"):
		key = key / 10
	case strings.Contains(op, "oct"):
		key, _ = strconv.Atoi(strconv.FormatInt(int64(key), 8))
	case strings.Contains(op, "->"):
		key, _ = strconv.Atoi(strings.Replace(strconv.Itoa(key), string(op[1]), string(op[4]), -1))
	case strings.Contains(op, "*"):
		m, _ := strconv.Atoi(string(op[2]))
		key *= m
	case strings.Contains(op, "/"):
		m, _ := strconv.Atoi(string(op[2]))
		key /= m
	default:
		key, _ = strconv.Atoi(strconv.Itoa(key) + string(op[1]))
	}
	return key
}

func sumKeys(m map[int]bool) int {
	count := 0
	for key := range maps.Keys(m) {
		count += key
	}
	return count
}

func A(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	buttons := strings.Split(in[0], " ")
	seen := make(map[int]bool)
	for _, x := range buttons {
		for _, y := range buttons {
			for _, z := range buttons {
				key := 0
				key = eval(key, x)
				key = eval(key, y)
				key = eval(key, z)
				seen[key] = true
			}
		}
	}
	return sumKeys(seen), nil
}

func B(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	buttons := strings.Split(in[0], " ")
	seen := make(map[int]bool)
	q := []int{0}
	for len(q) > 0 {
		curr := q[len(q)-1]
		q = q[:len(q)-1]
		seen[curr] = true
		for _, b := range buttons {
			candidate := eval(curr, b)
			if candidate > 9999 || seen[candidate] {
				continue
			}
			q = append(q, candidate)
		}
	}
	return sumKeys(seen), nil
}
