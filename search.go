package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

func searchKey(s string) string { return strings.ToLower(norm.NFC.String(s)) }

func rankPhrases(rows []Phrase, query, order, locale string) []Phrase {
	tokens := strings.Fields(searchKey(query))
	query = strings.Join(tokens, " ")
	type match struct {
		phrase Phrase
		tier   int
	}
	matches := make([]match, 0, len(rows))
	for _, p := range rows {
		name := searchKey(p.Phrase)
		tier := 0
		if query != "" {
			body := searchKey(p.ExpandedText)
			allInName, found := true, true
			for _, token := range tokens {
				if strings.Contains(name, token) {
					continue
				}
				allInName = false
				if p.IsSkill {
					token = strings.TrimPrefix(token, "/")
				}
				if !strings.Contains(body, token) {
					found = false
					break
				}
			}
			if !found {
				continue
			}
			switch {
			case name == query:
			case strings.HasPrefix(name, query):
				tier = 1
			case strings.Contains(name, query):
				tier = 2
			case allInName:
				tier = 3
			default:
				tier = 4
			}
		}
		matches = append(matches, match{p, tier})
	}
	tag := language.Make(locale)
	ordering := collate.New(tag, collate.IgnoreCase, collate.IgnoreDiacritics)
	slices.SortStableFunc(matches, func(a, b match) int {
		if n := cmp.Compare(a.tier, b.tier); n != 0 {
			return n
		}
		if query != "" || order != "name" {
			if n := cmp.Compare(b.phrase.UsageCount, a.phrase.UsageCount); n != 0 {
				return n
			}
		}
		if n := ordering.CompareString(a.phrase.Phrase, b.phrase.Phrase); n != 0 {
			return n
		}
		return strings.Compare(fmt.Sprint(a.phrase.ID), fmt.Sprint(b.phrase.ID))
	})
	result := make([]Phrase, 0, len(matches))
	for _, m := range matches {
		result = append(result, m.phrase)
	}
	return result
}
