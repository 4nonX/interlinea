package tmdb

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/4nonX/interlinea/content"
	"github.com/4nonX/interlinea/tm"
)

// A memory as large as a working translator's, made up: half its words
// from a few dozen common ones, half from 20,000 others, the rarer the
// fewer. It reports how long the import, lookups and concordance searches
// take, and fails if a lookup misses the unit it was made from. Slow, so
// run only when asked:
//
//	INTERLINEA_LARGE_MEMORY=500000 go test ./tm/tmdb -run TestLargeMemory -v -timeout 60m
func TestLargeMemory(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("INTERLINEA_LARGE_MEMORY"))
	if n < 20 {
		t.Skip("set INTERLINEA_LARGE_MEMORY to the number of units")
	}
	db, _ := openTemp(t)
	m, err := db.Create(ctx, tm.Info{Name: "big", SourceLang: "de", TargetLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	r := rand.New(rand.NewSource(1))
	common := strings.Fields("der die das und in zu den von mit ist im für auf dem nicht des eine sich als auch es an werden aus er hat dass sie nach wird bei einer um am sind noch wie einem über einen so zum")
	vocab := make([]string, 20000)
	for i := range vocab {
		vocab[i] = fmt.Sprintf("wort%dung", i)
	}
	sentence := func() string {
		k := 8 + r.Intn(18)
		w := make([]string, k)
		for j := range w {
			if r.Intn(2) == 0 {
				w[j] = common[r.Intn(len(common))]
			} else {
				// Zipf-like: small ids far more often.
				w[j] = vocab[int(float64(len(vocab))*r.Float64()*r.Float64()*r.Float64())]
			}
		}
		return strings.Join(w, " ") + "."
	}
	start := time.Now()
	batch := make([]tm.Unit, 0, 5000)
	var probe []string
	for i := 0; i < n; i++ {
		s := sentence()
		if i%(n/20) == 0 {
			probe = append(probe, s)
		}
		batch = append(batch, tm.Unit{Source: content.Text(s), Target: content.Text("t " + s)})
		if len(batch) == cap(batch) {
			if err := m.AddBatch(ctx, batch, tm.KeepBoth); err != nil {
				t.Fatal(err)
			}
			batch = batch[:0]
		}
	}
	if err := m.AddBatch(ctx, batch, tm.KeepBoth); err != nil {
		t.Fatal(err)
	}
	t.Logf("import %d units: %v", n, time.Since(start))
	var worst, total time.Duration
	for _, p := range probe {
		q := content.Text(strings.Replace(p, " ", " neu ", 1))
		s := time.Now()
		got, err := m.Lookup(ctx, q, tm.LookupOptions{})
		d := time.Since(s)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) == 0 {
			t.Errorf("no match for %q", q.Plain())
		}
		total += d
		if d > worst {
			worst = d
		}
	}
	t.Logf("lookup: mean %v, worst %v", total/time.Duration(len(probe)), worst)
	for _, q := range []string{"wort1ung", "der", "wort19999ung"} {
		s := time.Now()
		got, err := m.Concordance(ctx, q, tm.ConcordanceOptions{})
		t.Logf("concordance %q: %d in %v (%v)", q, len(got), time.Since(s), err)
	}
}

// A unit is found by its rarer words however many newer units share its
// common ones: each word brings only its newest units as candidates
// (termRows), and the rare ones outweigh the common ones.
func TestLookupFindsOldUnitAmongCommonWords(t *testing.T) {
	db, _ := openTemp(t)
	m, err := db.Create(ctx, tm.Info{Name: "c", SourceLang: "de", TargetLang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	old := "Der Mieter haftet für Schäden an der Mietsache und den Einbauten."
	if _, err := m.Add(ctx, tm.Unit{Source: content.Text(old), Target: content.Text("The tenant is liable.")}, tm.KeepBoth); err != nil {
		t.Fatal(err)
	}
	batch := make([]tm.Unit, 0, termRows+500)
	for i := 0; i < cap(batch); i++ {
		batch = append(batch, tm.Unit{Source: content.Text(fmt.Sprintf("Der Vertrag für die und an der den %d.", i)), Target: content.Text("x")})
	}
	if err := m.AddBatch(ctx, batch, tm.KeepBoth); err != nil {
		t.Fatal(err)
	}
	got, err := m.Lookup(ctx, content.Text("Der Mieter haftet für Schäden an der Mietsache und den Einbauten des Hauses."), tm.LookupOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) == 0 || got[0].Unit.Source.Plain() != old {
		t.Fatalf("lookup = %v, want the old unit first", got)
	}
}

func TestTermWeight(t *testing.T) {
	for _, c := range []struct{ units, want int }{{1, 12}, {termRows + 1, 1}, {termRows, 2}, {termRows / 2, 3}} {
		if got := termWeight(c.units); got != c.want {
			t.Errorf("termWeight(%d) = %d, want %d", c.units, got, c.want)
		}
	}
}
