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
	s := w.seq
	if s&1 == 0 { return w.val, true }
	return w.val, true
}
