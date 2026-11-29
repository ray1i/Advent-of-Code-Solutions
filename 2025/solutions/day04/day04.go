package day04

import (
	"slices"
	"solutions"
	"strings"
)

var dirs = [8][2]int{
	{-1, -1}, {0, -1}, {1, -1},
	{-1, 0}, {1, 0},
	{-1, 1}, {0, 1}, {1, 1},
}

func part1(input string) int {
	grid := strings.Fields(input)
	m, n := len(grid), len(grid[0])
	ans := 0
	for y, line := range grid {
		for x, c := range line {
			if c != '@' {
				continue
			}
			total := 0
			for _, d := range dirs {
				dx, dy := d[0], d[1]
				nx, ny := x+dx, y+dy
				if !(0 <= nx && nx < n && 0 <= ny && ny < m) {
					continue
				}
				if grid[ny][nx] == '@' {
					total++
				}
			}

			if total < 4 {
				ans++
			}
		}
	}

	return ans
}

func part2(input string) int {
	fields := strings.Fields(input)

	grid := [][]bool{}
	adj := [][][][2]int{}

	m, n := len(fields), len(fields[0])
	for range m {
		row := [][][2]int{}
		for range n {
			row = append(row, [][2]int{})

		}
		adj = append(adj, row)
	}

	for y, row := range fields {
		grid_r := []bool{}
		for x, c := range row {
			if c != '@' {
				grid_r = append(grid_r, false)
				continue
			}

			grid_r = append(grid_r, true)

			for _, d := range dirs {
				dx, dy := d[0], d[1]
				nx, ny := x+dx, y+dy
				if !(0 <= nx && nx < n && 0 <= ny && ny < m) {
					continue
				}
				if fields[ny][nx] == '@' {
					adj[ny][nx] = append(adj[ny][nx], [2]int{x, y})
				}
			}

		}
		grid = append(grid, grid_r)
	}

	ans := 0
	changed := true
	for changed {
		changed = false
		for y, row := range grid {
			for x, roll := range row {
				if !roll || len(adj[y][x]) >= 4 {
					continue
				}
				for _, a := range adj[y][x] {
					nx, ny := a[0], a[1]
					adj[ny][nx] = slices.DeleteFunc(adj[ny][nx], func(b [2]int) bool {
						return b == [2]int{x, y}
					})
				}
				adj[y][x] = [][2]int{}
				grid[y][x] = false
				ans += 1
				changed = true
			}
		}
	}

	return ans
}

var testInput = `..@@.@@@@.
@@@.@.@.@@
@@@@@.@.@@
@.@@@@..@.
@@.@@@@.@@
.@@@@@@@.@
.@.@.@.@@@
@.@@@.@@@@
.@@@@@@@@.
@.@.@@@.@.`

var part1tests = []solutions.PartTest{
	{
		Input:  testInput,
		Output: 13,
	},
}
var part2tests = []solutions.PartTest{
	{
		Input:  testInput,
		Output: 43,
	},
}

func init() { solutions.Register("04", part1, part2, part1tests, part2tests) }
