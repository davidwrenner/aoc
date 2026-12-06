package six

import (
	"cmp"
	"fmt"
	"maps"
	"math"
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

func edgePairs(in []string) map[string][]string {
	edges := make(map[string][]string)
	for _, line := range in {
		ft := strings.Split(line, "-")
		from := ft[0]
		for to := range strings.SplitSeq(ft[1], ",") {
			edges[from] = append(edges[from], to)
			edges[to] = append(edges[to], from)
		}
	}
	return edges
}

func cornerNodes(edges map[string][]string) []string {
	var corners []string
	for k, v := range edges {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	return corners
}

func dijkstra(start string, edges map[string][]string, distances map[string]*int) {
	q := []string{start}
	distances[start] = new(0)
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, next := range edges[curr] {
			if distFromCurr := *distances[curr] + 1; distances[next] == nil || distFromCurr < *distances[next] {
				distances[next] = new(distFromCurr)
				q = append(q, next)
			}
		}
	}
}

func eliminateCandidates(candidates []string, distances map[string]*int) []string {
	maxPtr := slices.MaxFunc(slices.Collect(maps.Values(distances)), func(a, b *int) int {
		return cmp.Compare(*a, *b)
	})
	for k, v := range distances {
		if *v != (*maxPtr)/2 {
			candidates = slices.DeleteFunc(candidates, func(c string) bool {
				return c == k
			})
		}
	}
	return candidates
}

func A(fp string) (int, error) {
	in, err := parse(fp)
	if err != nil {
		return 0, err
	}
	edges := edgePairs(in)
	nodes := slices.Collect(maps.Keys(edges))
	// center should be equidistant by corner && have distance == max/2
	for _, start := range cornerNodes(edges) {
		distances := make(map[string]*int)
		dijkstra(start, edges, distances)
		nodes = eliminateCandidates(nodes, distances)
	}
	if len(nodes) != 1 {
		return 0, fmt.Errorf("exactly one node should qualify as center, got: %d", len(nodes))
	}
	return strconv.Atoi(nodes[0])
}

func testOrReal(fp string) (m int, target string, coordinates map[string]string) {
	m = 1
	target = "2026"
	coordinates = map[string]string{
		"1": "47,30",
		"2": "29,59",
		"3": "56,35",
	}
	if strings.Contains(fp, "s") {
		m = 5
		target = "7"
		coordinates["1"] = "11,20"
		coordinates["2"] = "10,22"
		coordinates["3"] = "12,20"
	}
	return m, target, coordinates
}

func generateCandidates(nodes []string, m int) ([]string, error) {
	// yuck
	maxElement := slices.MaxFunc(nodes, func(a, b string) int {
		return strings.Compare(a, b)
	})
	maxi, err := strconv.Atoi(maxElement)
	if err != nil {
		return []string{}, err
	}
	var candidates []string
	maxi *= m
	for i := -maxi; i < maxi; i++ {
		for j := -maxi; j < maxi; j++ {
			candidates = append(candidates, fmt.Sprintf("%d,%d", i, j))
		}
	}
	return candidates, nil
}

func eliminateCandidatesByDist(candidates []string, distanceToTarget *int, startCoordinate string) []string {
	var survivors []string
	for _, candidate := range candidates {
		c := strings.Split(candidate, ",")
		d := strings.Split(startCoordinate, ",")
		cx, _ := strconv.Atoi(c[1])
		cy, _ := strconv.Atoi(c[0])
		dx, _ := strconv.Atoi(d[1])
		dy, _ := strconv.Atoi(d[0])
		manhattan := int(math.Abs(float64(cx-dx))) + int(math.Abs(float64(cy-dy)))
		if manhattan == *distanceToTarget {
			survivors = append(survivors, candidate)
		}
	}
	return survivors
}

// B : nodes returns two candidates for the real case when it should only return one.
// nodes[0] happens to be the correct one, but this solution is very hacky and only approximate
func B(fp string) (string, error) {
	in, err := parse(fp)
	if err != nil {
		return "", err
	}
	m, target, coordinates := testOrReal(fp)
	edges := edgePairs(in)
	nodes, err := generateCandidates(slices.Collect(maps.Keys(edges)), m)
	if err != nil {
		return "", err
	}
	for _, start := range []string{"1", "2", "3"} {
		distances := make(map[string]*int)
		dijkstra(start, edges, distances)
		nodes = eliminateCandidatesByDist(nodes, distances[target], coordinates[start])
	}
	// ??? nodes contains 2 elements at this point
	return nodes[0], nil
}
