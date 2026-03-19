package highlight

import (
	"github.com/eunomie/revue/internal/models"
)

// WordDiff computes character-level diff between two strings.
// Returns tokens for the old and new strings with change markers.
func WordDiff(oldStr, newStr string) (oldTokens []models.Token, newTokens []models.Token) {
	// Use a simple longest common subsequence approach
	// Split by words (whitespace-delimited) for better granularity
	oldWords := splitWords(oldStr)
	newWords := splitWords(newStr)

	lcs := computeLCS(oldWords, newWords)

	// Build old tokens: words not in LCS are marked as changed
	oi, li := 0, 0
	for oi < len(oldWords) {
		if li < len(lcs) && oldWords[oi] == lcs[li] {
			oldTokens = append(oldTokens, models.Token{Value: oldWords[oi]})
			li++
		} else {
			oldTokens = append(oldTokens, models.Token{Type: "word-del", Value: oldWords[oi]})
		}
		oi++
	}

	// Build new tokens: words not in LCS are marked as changed
	ni := 0
	li = 0
	for ni < len(newWords) {
		if li < len(lcs) && newWords[ni] == lcs[li] {
			newTokens = append(newTokens, models.Token{Value: newWords[ni]})
			li++
		} else {
			newTokens = append(newTokens, models.Token{Type: "word-add", Value: newWords[ni]})
		}
		ni++
	}

	return
}

// splitWords splits a string into words preserving whitespace as separate tokens.
func splitWords(s string) []string {
	var words []string
	current := ""
	inSpace := false
	for _, r := range s {
		isSpace := r == ' ' || r == '\t'
		if isSpace != inSpace {
			if current != "" {
				words = append(words, current)
			}
			current = string(r)
			inSpace = isSpace
		} else {
			current += string(r)
		}
	}
	if current != "" {
		words = append(words, current)
	}
	return words
}

func computeLCS(a, b []string) []string {
	m, n := len(a), len(b)
	dp := make([][]int, m+1)
	for i := range dp {
		dp[i] = make([]int, n+1)
	}
	for i := 1; i <= m; i++ {
		for j := 1; j <= n; j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
			} else {
				dp[i][j] = max(dp[i-1][j], dp[i][j-1])
			}
		}
	}

	// Backtrack to find LCS
	var lcs []string
	i, j := m, n
	for i > 0 && j > 0 {
		if a[i-1] == b[j-1] {
			lcs = append([]string{a[i-1]}, lcs...)
			i--
			j--
		} else if dp[i-1][j] > dp[i][j-1] {
			i--
		} else {
			j--
		}
	}
	return lcs
}
