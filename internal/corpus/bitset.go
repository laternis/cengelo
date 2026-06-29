package corpus

import "math/bits"

func WordCount(n int) int {
	if n <= 0 {
		return 0
	}
	return (n + 63) >> 6
}

func NewFullBitset(n int) []uint64 {
	b := make([]uint64, WordCount(n))
	for i := range b {
		b[i] = ^uint64(0)
	}
	if rem := n & 63; rem != 0 && len(b) > 0 {
		b[len(b)-1] = (uint64(1) << rem) - 1
	}
	return b
}

func NewSingleBitset(n, idx int) []uint64 {
	b := make([]uint64, WordCount(n))
	if idx >= 0 && idx < n {
		b[idx>>6] |= uint64(1) << (idx & 63)
	}
	return b
}

func CloneBitset(src []uint64) []uint64 {
	dst := make([]uint64, len(src))
	copy(dst, src)
	return dst
}

func SetBit(b []uint64, idx int) {
	b[idx>>6] |= uint64(1) << (idx & 63)
}

func ClearBit(b []uint64, idx int) {
	b[idx>>6] &^= uint64(1) << (idx & 63)
}

func HasBit(b []uint64, idx int) bool {
	return b[idx>>6]&(uint64(1)<<(idx&63)) != 0
}

func Count(b []uint64) int {
	n := 0
	for _, w := range b {
		n += bits.OnesCount64(w)
	}
	return n
}

func Intersects(a, b []uint64) bool {
	for i := range a {
		if a[i]&b[i] != 0 {
			return true
		}
	}
	return false
}
