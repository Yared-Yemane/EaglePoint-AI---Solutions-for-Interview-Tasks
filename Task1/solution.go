package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// TextStats holds analysis results for a piece of text.
type TextStats struct {
	WordCount         int            `json:"word_count"`
	AverageWordLength float64        `json:"average_word_length"`
	LongestWords      []string       `json:"longest_words"`
	WordFrequency     map[string]int `json:"word_frequency"`
}

// AnalyzeText analyzes the input text and returns word statistics:
// - total word count
// - average word length (rounded to 2 decimals)
// - longest word(s) (all tied words, returned lowercase)
// - case-insensitive word frequency map (keys are lowercase)
func AnalyzeText(s string) TextStats {
	// Unicode-aware regex to capture words made of letters/numbers
	re := regexp.MustCompile(`[\p{L}\p{N}]+`)
	found := re.FindAllString(s, -1)

	freq := make(map[string]int)
	var totalRunes int
	maxLen := 0
	longestSet := make(map[string]struct{})

	for _, w := range found {
		lw := strings.ToLower(w)
		freq[lw]++
		l := utf8.RuneCountInString(w)
		totalRunes += l
		if l > maxLen {
			maxLen = l
			longestSet = map[string]struct{}{lw: {}}
		} else if l == maxLen {
			longestSet[lw] = struct{}{}
		}
	}

	total := len(found)
	avg := 0.0
	if total > 0 {
		avg = float64(totalRunes) / float64(total)
		avg = math.Round(avg*100) / 100 // round to 2 decimals
	}

	longest := make([]string, 0, len(longestSet))
	for w := range longestSet {
		longest = append(longest, w)
	}
	sort.Strings(longest)

	return TextStats{
		WordCount:         total,
		AverageWordLength: avg,
		LongestWords:      longest,
		WordFrequency:     freq,
	}
}

func main() {
	// Read input: prefer command-line args; otherwise read stdin.
	var input string
	if len(os.Args) > 1 {
		input = strings.Join(os.Args[1:], " ")
	} else {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error reading stdin:", err)
			os.Exit(1)
		}
		input = string(data)
	}

	// If still empty, print usage and exit with non-zero status.
	if strings.TrimSpace(input) == "" {
		fmt.Fprintln(os.Stderr, "usage: provide text via stdin or as program arguments")
		fmt.Fprintln(os.Stderr, "examples:")
		fmt.Fprintln(os.Stderr, "  echo \"The quick brown fox...\" | go run ./Task1/solution.go")
		fmt.Fprintln(os.Stderr, "  go run ./Task1/solution.go The quick brown fox jumps")
		os.Exit(2)
	}

	stats := AnalyzeText(input)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(&stats); err != nil {
		fmt.Fprintln(os.Stderr, "error encoding json:", err)
		os.Exit(1)
	}
}
