package local

import (
	"context"
	"database/sql"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Passage ranking is ephemeral and uses the caller's existing SQLite driver.
// Nothing is written to the Knowledge Index or to a provider's persistent DB.
const (
	MaxRankPassages     = 4096
	MaxRankPassageBytes = 1 << 20
	MaxRankTextBytes    = 2 << 20
)

type TextPassage struct {
	Heading string
	Text    string
}

// SearchWords is the same Unicode word boundary used for safe FTS queries.
func SearchWords(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
}

// FTSExpression never accepts operators, column selectors or wildcards
// from input. Resource search uses AND; passage ranking uses OR.
func FTSExpression(query string, all bool) string {
	words := SearchWords(query)
	if len(words) > 16 {
		words = words[:16]
	}
	for i, word := range words {
		words[i] = "\"" + word + "\""
	}
	join := " OR "
	if all {
		join = " AND "
	}
	return strings.Join(words, join)
}

// RankTextPassages returns matching input indices ordered by BM25 with
// heading emphasis and deterministic tie breaking. Only the already
// authorized, bounded input is indexed in a private in-memory database.
func RankTextPassages(ctx context.Context, query string, passages []TextPassage, limit int) ([]int, error) {
	if !TextOK(query, protocol.MaxResourceContentQueryBytes) || len(passages) > MaxRankPassages || limit < 1 || limit > 16 {
		return nil, Invalid()
	}
	total := 0
	for _, passage := range passages {
		if !TextOK(passage.Text, MaxRankPassageBytes) || !TextOK(passage.Heading, protocol.MaxResourceContentHeadingBytes) {
			return nil, Invalid()
		}
		total += len(passage.Text) + len(passage.Heading)
		if total > MaxRankTextBytes {
			return nil, Invalid()
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	expression := FTSExpression(query, false)
	if expression == "" || len(passages) == 0 {
		return nil, nil
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, "PRAGMA temp_store=MEMORY"); err != nil {
		return nil, err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "CREATE VIRTUAL TABLE passages USING fts5(heading, body, tokenize='unicode61')"); err != nil {
		return nil, err
	}
	insert, err := tx.PrepareContext(ctx, "INSERT INTO passages(rowid,heading,body) VALUES(?,?,?)")
	if err != nil {
		return nil, err
	}
	defer insert.Close()
	for i, p := range passages {
		if _, err := insert.ExecContext(ctx, i+1, p.Heading, p.Text); err != nil {
			return nil, err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT rowid FROM passages WHERE passages MATCH ? ORDER BY bm25(passages,3.0,1.0),rowid LIMIT ?", expression, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []int
	for rows.Next() {
		var row int
		if err := rows.Scan(&row); err != nil {
			return nil, err
		}
		if row < 1 || row > len(passages) {
			return nil, Invalid()
		}
		result = append(result, row-1)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// unicode61 has no language-specific word segmentation. A bounded
	// substring fallback handles queries inside unsegmented Unicode text.
	if len(result) == 0 {
		words := SearchWords(strings.ToLower(query))
		type match struct{ index, score int }
		var matches []match
		for i, p := range passages {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			heading, body := strings.ToLower(p.Heading), strings.ToLower(p.Text)
			score := 0
			for _, word := range words {
				if strings.Contains(heading, word) {
					score += 3
				}
				if strings.Contains(body, word) {
					score++
				}
			}
			if score > 0 {
				matches = append(matches, match{i, score})
			}
		}
		sort.SliceStable(matches, func(i, j int) bool { return matches[i].score > matches[j].score })
		for _, match := range matches[:min(limit, len(matches))] {
			result = append(result, match.index)
		}
	}
	return result, ctx.Err()
}

// SelectTextPassages prefers matches, then bounded immediate neighbors.
// Without matches, retain the first source passages in original order.
func SelectTextPassages(ctx context.Context, query string, passages []TextPassage, limit int) ([]int, error) {
	ranked, err := RankTextPassages(ctx, query, passages, limit)
	if err != nil {
		return nil, err
	}
	if len(ranked) == 0 {
		for i := 0; i < min(limit, len(passages)); i++ {
			ranked = append(ranked, i)
		}
		return ranked, nil
	}
	seen := map[int]bool{}
	for _, i := range ranked {
		seen[i] = true
	}
	matches := append([]int(nil), ranked...)
	for _, i := range matches {
		for _, neighbor := range []int{i - 1, i + 1} {
			if len(ranked) == limit {
				return ranked, nil
			}
			if neighbor >= 0 && neighbor < len(passages) && !seen[neighbor] {
				seen[neighbor] = true
				ranked = append(ranked, neighbor)
			}
		}
	}
	return ranked, nil
}

// RelevantTextWindow retains a UTF-8 bounded window around the first
// matching word instead of always returning the beginning of a long block.
// The result is a view into the original normalized text, never FTS markup.
func RelevantTextWindow(value, query string, budget int) (string, bool) {
	if budget < 1 || !utf8.ValidString(value) {
		return "", value != ""
	}
	if len(value) <= budget {
		return value, false
	}
	start := 0
	words := SearchWords(query)
	// Lowercase only for matching, then map the chosen rune index back
	// into the original UTF-8 bytes (case conversion can change byte length).
	lower := strings.ToLower(value)
	bestLower := len(lower)
	for _, word := range words[:min(len(words), 16)] {
		if index := strings.Index(lower, strings.ToLower(word)); index >= 0 && index < bestLower {
			bestLower = index
		}
	}
	best := len(value)
	if bestLower < len(lower) {
		runes := utf8.RuneCountInString(lower[:bestLower])
		for offset := range value {
			if runes == 0 {
				best = offset
				break
			}
			runes--
		}
	}
	if best < len(value) {
		start = max(0, best-budget/4)
		for start < len(value) && !utf8.RuneStart(value[start]) {
			start++
		}
	}
	end := min(len(value), start+budget)
	for end > start && end < len(value) && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[start:end], true
}
