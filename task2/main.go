package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

func Tokenize(s string) []string {
	words := strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	for i, w := range words {
		words[i] = strings.ToLower(w)
	}
	return words
}

func BuildIndex(titles map[int]string) map[string][]int {
	index := make(map[string][]int)
	for id, title := range titles {
		seen := make(map[string]bool)
		for _, w := range Tokenize(title) {
			if !seen[w] {
				seen[w] = true
				index[w] = append(index[w], id)
			}
		}
	}
	for _, ids := range index {
		slices.Sort(ids)
	}
	return index
}

func Search(index map[string][]int, query string) []int {
	result := []int{}
	words := Tokenize(query)
	if len(words) == 0 {
		return result
	}
	for _, id := range index[words[0]] {
		inAll := true
		for _, w := range words[1:] {
			if !slices.Contains(index[w], id) {
				inAll = false
				break
			}
		}
		if inAll {
			result = append(result, id)
		}
	}
	return result
}

func TopWords(index map[string][]int, n int) []string {
	words := slices.Collect(maps.Keys(index))
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(len(index[b]), len(index[a])),
			cmp.Compare(a, b),
		)
	})
	var top []string
	for _, w := range words[:min(n, len(words))] {
		top = append(top, fmt.Sprintf("%s(%d)", w, len(index[w])))
	}
	return top
}

func main() {
	titles := map[int]string{
		1: "Learning Go: Basics and Beyond",
		2: "Concurrency in Go",
		3: "Web Development with Go and Gin",
		4: "Databases for Go Developers",
		5: "Testing Web Applications",
		6: "Go Concurrency Patterns",
	}
	index := BuildIndex(titles)

	fmt.Println("distinct words:", len(index))
	fmt.Printf("index[%q]: %v\n", "go", index["go"])
	for _, q := range []string{"go concurrency", "WEB", "gin, go!", "rust", " "} {
		fmt.Printf("search %q: %v\n", q, Search(index, q))
	}
	fmt.Println("top 4:", TopWords(index, 4))
}
