# Text Analysis Function — Documentation

This document describes the implementation, decisions, and usage of the `AnalyzeText` function implemented in `Task1/solution.go`.

---

**Important note about searches and sources**

- During the development of this code in this session I did NOT perform any external web searches, visits to Stack Overflow, or consult remote documentation interactively. Therefore there is no search history or browsing log to provide.
- Below are authoritative references you can consult for further reading (recommended, not visited during the session):
  - Go `regexp` package: https://pkg.go.dev/regexp
  - Unicode property class reference (used by Go regexp): https://www.regular-expressions.info/unicode.html
  - `unicode/utf8` package: https://pkg.go.dev/unicode/utf8
  - `math` package (Round): https://pkg.go.dev/math
  - `strings` package: https://pkg.go.dev/strings

---

**File**: `Task1/solution.go`

## Overview

`AnalyzeText` accepts an input `string` and returns a `TextStats` struct containing:

- `TotalWords int` — total number of words found.
- `AvgWordLength float64` — average word length measured in Unicode code points (runes), rounded to 2 decimals.
- `LongestWords []string` — list of the longest word(s) found (lowercased), includes all tied words.
- `Frequency map[string]int` — case-insensitive frequency map where keys are lowercased words.

The `main` function in the same file demonstrates usage and prints a sample output.

## What the code does (high level)

- Uses a Unicode-aware regular expression to find tokens considered words.
- Normalizes words to lowercase for frequency counting and deterministic longest-word reporting.
- Measures length using `utf8.RuneCountInString` to correctly count non-ASCII characters.
- Calculates average word length, rounded to two decimal places using `math.Round`.

## Key Implementation Details

- Word extraction regex: `([\p{L}\p{N}]+)` — matches one or more Unicode letters (`\p{L}`) or numbers (`\p{N}`).

  - Rationale: This is a conservative, language-agnostic word definition that captures alphabetic and numeric sequences across scripts. It excludes punctuation and most symbols.
  - Limitations: It does not treat apostrophes (e.g., "don't"), hyphenated words (e.g., "mother-in-law") or other locale-specific word boundaries as single words. If you need to include those, the regex should be adjusted.

- Case handling: The frequency map and longest-word collection store words lowercased via `strings.ToLower`.

- Word length: `utf8.RuneCountInString` is used instead of `len(string)` to count Unicode code points (user-visible characters), not bytes.

- Average length rounding: `avg = math.Round(avg*100) / 100` produces a numeric value rounded to two decimal places, as requested.

## Thought Process and Rationale

Goals from the user request:

- Provide total word count.
- Provide average word length (2 decimals).
- Provide longest word(s) including ties.
- Provide case-insensitive word frequency.

Constraints & considerations:

- Unicode support: text may contain multi-byte characters, so counting should be rune-aware.
- Case-insensitivity: frequencies should be stable across different capitalizations.
- Deterministic output for longest words: returning all tied words, sorted for predictability.

Why this approach:

- Using a single, Unicode-aware regex is concise and broadly correct for many languages and scripts.
- Counting runes ensures correct character counts for international text.
- Lowercasing before counting fulfills case-insensitive frequency with minimal overhead.

Alternatives considered (and why I didn't pick them):

- Using `strings.Fields` or `strings.FieldsFunc`: These functions split on whitespace and/or user-defined separators. They are simple but won't handle punctuation cleanly (words adjacent to punctuation remain attached) without extra processing.
- Using the Unicode word boundary algorithm (e.g., `\b` or more advanced Unicode segmentation): This is more accurate for languages and handling contractions and hyphens, but requires more complex handling and careful testing. Go's `regexp` `\\b` is byte-based and not always ideal for Unicode word boundaries.
- Using a specialized library for Unicode word segmentation (e.g., ICU-based) — more accurate but adds dependency complexity which was not requested.

Given the task and desire for a simple, robust solution without extra dependencies, the chosen regex + rune counting is a good tradeoff.

## Step-by-step solution process

1. Open `Task1/solution.go`.
2. Decide the file should provide a runnable demonstration: changed `package task1` to `package main` and added `main` function with a sample string.
3. Implement `TextStats` struct to hold results.
4. Implement `AnalyzeText`:
   - Compile regex `([\\p{L}\\p{N}]+)` using `regexp.MustCompile`.
   - Find all matching word tokens with `FindAllString`.
   - For each token:
     - Lowercase it and increment frequency in a `map[string]int`.
     - Count runes with `utf8.RuneCountInString` and accumulate total rune count.
     - Track the maximum word length and maintain a set of longest word(s).
   - Compute average word length: divide total runes by total words, round to two decimals.
   - Convert the longest-word set into a sorted slice for deterministic output.
5. Add `main` to execute `AnalyzeText` with a sample string supplied as part of the run command and print results sorted by word for readability.

### Problems encountered and fixes

- During iterative edits I changed the package name to `main` so `go run` would simply execute the demo.
- I initially attempted to apply a patch and corrected the patch metadata before it succeeded; this was an editing workflow hiccup and not related to program logic.

## How to run

From PowerShell on Windows, run:

```powershell
Set-Location '**path to solution file**\eaglepoint_Yared_Yemane\Task1'
echo 'The quick brown fox jumps over the lazy dog the fox' | go run .\Task1\solution.go
```

This prints:

- `word_count: <n>`
- `average_word_length: <x.xx>`
- `longest_words: [..]`
- `word_frequency:` (sorted list)

## Example (expected output from sample string mentioned in the `How to run` section above and the task 1 description) 

Sample output (values may vary depending on tokenization choices):

{
  "word_count": 11,
  "average_word_length": 3.73,
  "longest_words": [
    "brown",
    "jumps",
    "quick"
  ],
  "word_frequency": {
    "brown": 1,
    "dog": 1,
    "fox": 2,
    "jumps": 1,
    "lazy": 1,
    "over": 1,
    "quick": 1,
    "the": 3
  }
}

## Complexity and performance

- Let n be the number of characters in the input string and t be the number of tokens found.
- The regex scanning cost is generally O(n) for typical Go regexp engines for a simple token pattern.
- Building the frequency map and counting runes is O(t \* m) where m is average token size, equivalent to O(n) overall since tokens partition the input.
- Memory: O(t) for the frequency map and list of longest words.

This is efficient for typical text-processing workloads. For extremely large texts (hundreds of MBs), consider streaming-tokenization approaches to avoid storing all tokens at once.

## Edge cases and testing suggestions

- Empty string: should return zero counts and empty slices/maps.
- Strings with only punctuation: returns zero words.
- Non-ASCII characters: tested implicitly via rune counting; ensure emoji or combined characters behave as you expect (rune count counts code points, not grapheme clusters).
- Contractions and hyphenated words: current regex splits at apostrophes and hyphens. If you need "don't" to be one token, update the regex to allow `'` or `-` inside words (careful with leading/trailing punctuation).

## Limitations and possible improvements

- Word definition: currently limited to letter/number sequences. To handle apostrophes, hyphens, or locale-specific rules, extend the regex accordingly or use a Unicode segmentation library.
- Grapheme clusters: `utf8.RuneCountInString` counts code points; composite graphemes (like some emoji sequences) may be multiple runes. If you want grapheme counts, use a grapheme-aware library.
- Streaming: for very large inputs convert to a streaming tokenizer rather than storing all matches.

## Why this solution is a good fit

- It satisfies all user requirements with minimal, idiomatic Go code and no external dependencies.
- It handles Unicode characters properly for length measurement and token detection across many scripts.
- It is straightforward to adapt if you need different token rules (the regex is the single point of change).

