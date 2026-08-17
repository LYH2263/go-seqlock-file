package seqlock
type Word struct { seq uint64; val uint64 }
func (w *Word) Store(v uint64) {
	w.seq++
	w.val = v
	w.seq++
}
func (w *Word) BeginWrite() { w.seq++ }
func (w *Word) CompleteWrite() { w.seq++ }
func (w *Word) Load() (uint64, bool) {
	for retry := 0; retry < 1000; retry++ {
		s1 := w.seq
		if s1&1 == 1 { continue }
		v := w.val
		s2 := w.seq
		if s1 == s2 { return v, true }
	}
	return 0, false
}
