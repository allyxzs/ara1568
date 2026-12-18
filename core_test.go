
package main

import (
	"strings"
	"testing"
)

func goodWork() Work {
	return Work{ID: "W", Title: "Good", TotalClaims: 40, CitedClaims: 40, Paraphrases: 10,
		ParaphrasesCited: 10, TotalWords: 2000, QuotedWords: 100, Sources: 10,
		PeerReviewedSources: 10, SimilarityPct: 0, AIUsed: true, AIDisclosed: true}
}

func TestSoundWorkScoresHigh(t *testing.T) {
	r, err := Review([]Work{goodWork()})
	if err != nil {
		t.Fatal(err)
	}
	if r.Items[0].Status != "sound" || r.Items[0].Score < 95 {
		t.Fatalf("got %+v", r.Items[0])
	}
}

func TestUncitedParaphraseFlagged(t *testing.T) {
	w := goodWork()
	w.ParaphrasesCited = 2
	r, _ := Review([]Work{w})
	found := false
	for _, f := range r.Items[0].Flags {
		if f == "uncited_paraphrase" {
			found = true
		}
	}
	if !found {
		t.Fatalf("flags %v", r.Items[0].Flags)
	}
}

func TestHighSimilarityAndUndisclosedAI(t *testing.T) {
	w := goodWork()
	w.SimilarityPct = 46
	w.AIDisclosed = false
	r, _ := Review([]Work{w})
	if r.Items[0].Status != "flagged" {
		t.Fatalf("status %s", r.Items[0].Status)
	}
	joined := strings.Join(r.Items[0].Flags, ",")
	if !strings.Contains(joined, "high_similarity") || !strings.Contains(joined, "ai_undisclosed") {
		t.Fatalf("flags %s", joined)
	}
}

func TestQuoteHeavyAndWeakSources(t *testing.T) {
	w := goodWork()
	w.QuotedWords = 900
	w.PeerReviewedSources = 1
	r, _ := Review([]Work{w})
	joined := strings.Join(r.Items[0].Flags, ",")
	if !strings.Contains(joined, "quote_heavy") || !strings.Contains(joined, "weak_sources") {
		t.Fatalf("flags %s", joined)
	}
}

func TestNoSources(t *testing.T) {
	w := goodWork()
	w.Sources, w.PeerReviewedSources = 0, 0
	r, _ := Review([]Work{w})
	if !strings.Contains(strings.Join(r.Items[0].Flags, ","), "no_sources") {
		t.Fatalf("flags %v", r.Items[0].Flags)
	}
}

func TestValidationErrors(t *testing.T) {
	if _, err := Review(nil); err == nil {
		t.Fatal("empty should fail")
	}
	w := goodWork()
	w.CitedClaims = 99
	if _, err := Review([]Work{w}); err == nil {
		t.Fatal("cited>total should fail")
	}
	w = goodWork()
	w.SimilarityPct = 140
	if _, err := Review([]Work{w}); err == nil {
		t.Fatal("similarity>100 should fail")
	}
	w = goodWork()
	w.Title = " "
	if _, err := Review([]Work{w}); err == nil {
		t.Fatal("blank title should fail")
	}
}

func TestDemoDeterministicMixed(t *testing.T) {
	a, b := Demo(), Demo()
	if a.Summary.Count != 6 || a.Summary.AverageScore != b.Summary.AverageScore {
		t.Fatalf("demo %+v", a.Summary)
	}
	var flagged, sound bool
	for _, it := range a.Items {
		flagged = flagged || it.Status == "flagged"
		sound = sound || it.Status == "sound"
	}
	if !flagged || !sound {
		t.Fatal("demo should mix flagged and sound")
	}
}

func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "ARA 1568") {
		t.Fatal("chart not deterministic")
	}
}
