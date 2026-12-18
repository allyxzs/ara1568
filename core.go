
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// ARA 1568 Academic Integrity Guide — citation-habits scorer.
// It is not a plagiarism detector and cannot judge originality.

type Work struct {
	ID                  string  `json:"id"`
	Title               string  `json:"title"`
	TotalClaims         int     `json:"totalClaims"`
	CitedClaims         int     `json:"citedClaims"`
	Paraphrases         int     `json:"paraphrases"`
	ParaphrasesCited    int     `json:"paraphrasesCited"`
	TotalWords          int     `json:"totalWords"`
	QuotedWords         int     `json:"quotedWords"`
	Sources             int     `json:"sources"`
	PeerReviewedSources int     `json:"peerReviewedSources"`
	SimilarityPct       float64 `json:"similarityPct"`
	AIUsed              bool    `json:"aiUsed"`
	AIDisclosed         bool    `json:"aiDisclosed"`
}

type Item struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Score   float64        `json:"score"`
	Status  string         `json:"status"`
	Flags   []string       `json:"flags"`
	Metrics map[string]any `json:"metrics"`
}

type Summary struct {
	Count           int      `json:"count"`
	AverageScore    float64  `json:"averageScore"`
	Flagged         int      `json:"flagged"`
	Top             string   `json:"top"`
	Recommendations []string `json:"recommendations"`
}

type Result struct {
	Items   []Item  `json:"items"`
	Summary Summary `json:"summary"`
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func validateWork(w Work, i int) (Work, error) {
	if strings.TrimSpace(w.Title) == "" {
		return w, fmt.Errorf("title must be a non-empty string")
	}
	if w.ID == "" {
		w.ID = fmt.Sprintf("W%d", i+1)
	}
	nonNeg := map[string]int{"totalClaims": w.TotalClaims, "citedClaims": w.CitedClaims,
		"paraphrases": w.Paraphrases, "paraphrasesCited": w.ParaphrasesCited,
		"totalWords": w.TotalWords, "quotedWords": w.QuotedWords,
		"sources": w.Sources, "peerReviewedSources": w.PeerReviewedSources}
	for name, v := range nonNeg {
		if v < 0 {
			return w, fmt.Errorf("%s must be >= 0", name)
		}
	}
	if w.CitedClaims > w.TotalClaims {
		return w, fmt.Errorf("citedClaims cannot exceed totalClaims")
	}
	if w.ParaphrasesCited > w.Paraphrases {
		return w, fmt.Errorf("paraphrasesCited cannot exceed paraphrases")
	}
	if w.QuotedWords > w.TotalWords && w.TotalWords > 0 {
		return w, fmt.Errorf("quotedWords cannot exceed totalWords")
	}
	if w.PeerReviewedSources > w.Sources {
		return w, fmt.Errorf("peerReviewedSources cannot exceed sources")
	}
	if w.SimilarityPct < 0 || w.SimilarityPct > 100 {
		return w, fmt.Errorf("similarityPct must be 0..100")
	}
	return w, nil
}

func ratio(num, den int) float64 {
	if den <= 0 {
		return 1
	}
	return float64(num) / float64(den)
}

func Review(works []Work) (Result, error) {
	if len(works) == 0 {
		return Result{}, fmt.Errorf("expected {\"works\":[...]} with at least one work")
	}
	items := make([]Item, 0, len(works))
	for i, raw := range works {
		w, err := validateWork(raw, i)
		if err != nil {
			return Result{}, err
		}
		flags := []string{}
		citeCov := ratio(w.CitedClaims, w.TotalClaims)
		paraCov := ratio(w.ParaphrasesCited, w.Paraphrases)
		peerRatio := ratio(w.PeerReviewedSources, w.Sources)
		quoteRatio := 0.0
		if w.TotalWords > 0 {
			quoteRatio = float64(w.QuotedWords) / float64(w.TotalWords)
		}
		score := 35*citeCov + 20*paraCov + 15*peerRatio
		if quoteRatio <= 0.15 {
			score += 15
		} else if quoteRatio <= 0.30 {
			score += 8
		}
		score += 10 * (1 - w.SimilarityPct/100)
		if !w.AIUsed || w.AIDisclosed {
			score += 5
		}
		if w.TotalClaims > 0 && citeCov < 0.9 {
			flags = append(flags, "uncited_claims")
		}
		if w.Paraphrases > 0 && paraCov < 1 {
			flags = append(flags, "uncited_paraphrase")
		}
		if w.SimilarityPct >= 25 {
			flags = append(flags, "high_similarity")
		}
		if quoteRatio > 0.30 {
			flags = append(flags, "quote_heavy")
		}
		if w.Sources == 0 {
			flags = append(flags, "no_sources")
		} else if peerRatio < 0.4 {
			flags = append(flags, "weak_sources")
		}
		if w.AIUsed && !w.AIDisclosed {
			flags = append(flags, "ai_undisclosed")
		}
		score = math.Max(0, math.Min(100, round2(score)))
		status := "sound"
		if score < 55 || w.SimilarityPct >= 40 {
			status = "flagged"
		} else if score < 80 {
			status = "review"
		}
		items = append(items, Item{ID: w.ID, Name: w.Title, Score: score, Status: status, Flags: flags,
			Metrics: map[string]any{
				"citationCoveragePct": round2(citeCov * 100),
				"paraphraseCitedPct":  round2(paraCov * 100),
				"peerReviewedPct":     round2(peerRatio * 100),
				"quoteRatioPct":       round2(quoteRatio * 100),
				"similarityPct":       w.SimilarityPct,
				"sources":             w.Sources,
			}})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Score != items[j].Score {
			return items[i].Score < items[j].Score
		}
		return items[i].ID < items[j].ID
	})
	recSet := map[string]bool{}
	add := func(r string) { recSet[r] = true }
	flagged := 0
	total := 0.0
	top := items[0]
	for _, it := range items {
		total += it.Score
		if it.Status != "sound" {
			flagged++
		}
		if it.Score > top.Score {
			top = it
		}
		for _, f := range it.Flags {
			switch f {
			case "uncited_claims", "no_sources":
				add("cite_claims")
			case "uncited_paraphrase":
				add("cite_paraphrases")
			case "weak_sources":
				add("add_peer_sources")
			case "quote_heavy":
				add("reduce_quotes")
			case "ai_undisclosed":
				add("disclose_ai")
			case "high_similarity":
				add("consult_instructor")
			}
		}
	}
	add("consult_instructor")
	order := []string{"cite_claims", "cite_paraphrases", "add_peer_sources", "reduce_quotes", "disclose_ai", "consult_instructor"}
	recs := []string{}
	for _, r := range order {
		if recSet[r] {
			recs = append(recs, r)
		}
	}
	return Result{Items: items, Summary: Summary{
		Count: len(items), AverageScore: round2(total / float64(len(items))),
		Flagged: flagged, Top: top.Name, Recommendations: recs}}, nil
}

func DemoWorks() []Work {
	return []Work{
		{ID: "W1", Title: "Rivers and Cities (fictional)", TotalClaims: 40, CitedClaims: 38, Paraphrases: 14, ParaphrasesCited: 14, TotalWords: 3200, QuotedWords: 220, Sources: 16, PeerReviewedSources: 12, SimilarityPct: 7, AIUsed: true, AIDisclosed: true},
		{ID: "W2", Title: "Copy-paste essay (fictional)", TotalClaims: 30, CitedClaims: 9, Paraphrases: 18, ParaphrasesCited: 3, TotalWords: 1800, QuotedWords: 760, Sources: 4, PeerReviewedSources: 0, SimilarityPct: 46, AIUsed: true, AIDisclosed: false},
		{ID: "W3", Title: "First-year report (fictional)", TotalClaims: 25, CitedClaims: 20, Paraphrases: 10, ParaphrasesCited: 8, TotalWords: 1500, QuotedWords: 260, Sources: 9, PeerReviewedSources: 4, SimilarityPct: 14, AIUsed: false},
		{ID: "W4", Title: "Literature review (fictional)", TotalClaims: 60, CitedClaims: 59, Paraphrases: 30, ParaphrasesCited: 30, TotalWords: 5400, QuotedWords: 430, Sources: 34, PeerReviewedSources: 29, SimilarityPct: 5, AIUsed: true, AIDisclosed: true},
		{ID: "W5", Title: "Blog-style analysis (fictional)", TotalClaims: 22, CitedClaims: 15, Paraphrases: 8, ParaphrasesCited: 8, TotalWords: 1200, QuotedWords: 90, Sources: 7, PeerReviewedSources: 1, SimilarityPct: 11, AIUsed: true, AIDisclosed: false},
		{ID: "W6", Title: "Lab notebook summary (fictional)", TotalClaims: 18, CitedClaims: 18, Paraphrases: 6, ParaphrasesCited: 6, TotalWords: 900, QuotedWords: 60, Sources: 11, PeerReviewedSources: 9, SimilarityPct: 4, AIUsed: false},
	}
}

func Demo() Result {
	r, _ := Review(DemoWorks())
	return r
}
