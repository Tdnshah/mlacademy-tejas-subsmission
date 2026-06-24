package store

import (
	"sync"
	"testing"
)

func TestSaveAndGetSlide(t *testing.T) {
	m := NewMemStore()

	// No slide saved yet → not found.
	_, found, err := m.GetSlide("u1", "c1", 1)
	if err != nil || found {
		t.Fatalf("expected not found, got found=%v err=%v", found, err)
	}

	// Save slide 4.
	if err := m.SaveSlide("u1", "c1", 1, 4); err != nil {
		t.Fatal(err)
	}

	slide, found, err := m.GetSlide("u1", "c1", 1)
	if err != nil || !found || slide != 4 {
		t.Fatalf("expected slide=4, got slide=%d found=%v err=%v", slide, found, err)
	}
}

func TestSaveSlideIdempotent(t *testing.T) {
	m := NewMemStore()

	// Save slide 4, replay the same request, reading slide must still return 4.
	m.SaveSlide("u1", "c1", 1, 4)
	m.SaveSlide("u1", "c1", 1, 4)

	slide, found, _ := m.GetSlide("u1", "c1", 1)
	if !found || slide != 4 {
		t.Fatalf("expected slide=4, got slide=%d found=%v", slide, found)
	}
}

func TestCompleteLesson_ClearsSlide(t *testing.T) {
	m := NewMemStore()
	m.SaveSlide("u1", "c1", 1, 7)

	if err := m.CompleteLesson("u1", "c1", 1, 10); err != nil {
		t.Fatal(err)
	}

	// Resume point must be gone after completion.
	_, found, _ := m.GetSlide("u1", "c1", 1)
	if found {
		t.Fatal("slide should be cleared after lesson completion")
	}

	// Course progress must reflect the completion.
	p := m.GetProgress("u1", "c1", 10)
	if p.Completed != 1 || p.Total != 10 {
		t.Fatalf("expected completed=1/10, got %d/%d", p.Completed, p.Total)
	}
}

func TestCompleteLesson_Idempotent(t *testing.T) {
	m := NewMemStore()

	m.CompleteLesson("u1", "c1", 1, 10)
	m.CompleteLesson("u1", "c1", 1, 10) // replay

	p := m.GetProgress("u1", "c1", 10)
	if p.Completed != 1 {
		t.Fatalf("double-complete should count as 1, got %d", p.Completed)
	}
}

func TestCertificate_EarnedOnFinalLesson(t *testing.T) {
	m := NewMemStore()
	total := 3

	for i := 1; i <= total; i++ {
		if err := m.CompleteLesson("u1", "c1", i, total); err != nil {
			t.Fatal(err)
		}
	}

	p := m.GetProgress("u1", "c1", total)
	if !p.Certificate {
		t.Fatal("certificate should be true after all lessons complete")
	}
	if p.Percent != 100.0 {
		t.Fatalf("expected 100%%, got %.2f", p.Percent)
	}
}

func TestCertificate_Monotonic(t *testing.T) {
	m := NewMemStore()
	total := 2

	m.CompleteLesson("u1", "c1", 1, total)
	m.CompleteLesson("u1", "c1", 2, total)

	p := m.GetProgress("u1", "c1", total)
	if !p.Certificate {
		t.Fatal("certificate should be true")
	}

	// Replaying old requests must not unset the certificate.
	m.CompleteLesson("u1", "c1", 1, total)
	m.CompleteLesson("u1", "c1", 2, total)

	p = m.GetProgress("u1", "c1", total)
	if !p.Certificate {
		t.Fatal("certificate must remain true after replayed requests")
	}
}

func TestLateSlideAfterCompletion_Ignored(t *testing.T) {
	m := NewMemStore()

	m.CompleteLesson("u1", "c1", 1, 10)

	// A slide request arriving after completion must be silently ignored.
	m.SaveSlide("u1", "c1", 1, 14)

	_, found, _ := m.GetSlide("u1", "c1", 1)
	if found {
		t.Fatal("slide saved after lesson completion should be ignored")
	}
}

func TestConcurrentSlideWrites(t *testing.T) {
	m := NewMemStore()
	const goroutines = 100

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			m.SaveSlide("u1", "c1", 1, i)
		}()
	}
	wg.Wait()

	// No panic, no data race. The final value is whichever goroutine won —
	// we only verify it is a valid slide number.
	slide, found, err := m.GetSlide("u1", "c1", 1)
	if err != nil || !found || slide < 0 || slide >= goroutines {
		t.Fatalf("unexpected state after concurrent writes: slide=%d found=%v err=%v", slide, found, err)
	}
}

func TestConcurrentMixedOps(t *testing.T) {
	m := NewMemStore()
	const goroutines = 50
	total := 5

	var wg sync.WaitGroup
	wg.Add(goroutines * 3)

	for i := 0; i < goroutines; i++ {
		i := i
		go func() {
			defer wg.Done()
			m.SaveSlide("u1", "c1", (i%total)+1, i)
		}()
		go func() {
			defer wg.Done()
			m.CompleteLesson("u1", "c1", (i%total)+1, total)
		}()
		go func() {
			defer wg.Done()
			m.GetProgress("u1", "c1", total)
		}()
	}
	wg.Wait()
}
