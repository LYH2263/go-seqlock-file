package seqlock_test
import ("testing"; "github.com/LYH2263/go-seqlock-file/internal/seqlock")
func TestLoadConsistent(t *testing.T) {
	var w seqlock.Word
	w.Store(42)
	w.BeginWrite()
	if _, ok := w.Load(); ok { t.Fatal("read during write") }
	w.CompleteWrite()
	v, ok := w.Load()
	if !ok || v != 42 { t.Fatalf("v=%d ok=%v", v, ok) }
}
