package main

import "math/bits"

// pyRandom は Python の random.Random（メルセンヌ・ツイスタ）と同じ列を作る。
// 判定用の書き出しの番号を、Python 版で作った記録（results/packets/）と同じ種で再現するために使う。
type pyRandom struct {
	mt    [624]uint32
	index int
}

// newPyRandom は random.Random(seed) と同じ状態を作る。seed は 0 以上の整数。
func newPyRandom(seed uint64) *pyRandom {
	// Python は整数の種を 32 ビットずつの列（下位から）にして init_by_array に渡す。0 は [0]。
	key := []uint32{uint32(seed)}
	if high := uint32(seed >> 32); high != 0 {
		key = append(key, high)
	}
	r := &pyRandom{}
	r.initGenrand(19650218)
	i, j := 1, 0
	n := len(r.mt)
	for k := max(n, len(key)); k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1664525)) + key[j] + uint32(j)
		i++
		j++
		if i >= n {
			r.mt[0] = r.mt[n-1]
			i = 1
		}
		if j >= len(key) {
			j = 0
		}
	}
	for k := n - 1; k > 0; k-- {
		r.mt[i] = (r.mt[i] ^ ((r.mt[i-1] ^ (r.mt[i-1] >> 30)) * 1566083941)) - uint32(i)
		i++
		if i >= n {
			r.mt[0] = r.mt[n-1]
			i = 1
		}
	}
	r.mt[0] = 0x80000000
	return r
}

func (r *pyRandom) initGenrand(s uint32) {
	r.mt[0] = s
	for i := 1; i < len(r.mt); i++ {
		r.mt[i] = 1812433253*(r.mt[i-1]^(r.mt[i-1]>>30)) + uint32(i)
	}
	r.index = len(r.mt)
}

func (r *pyRandom) uint32() uint32 {
	const (
		n, m      = 624, 397
		upperMask = 0x80000000
		lowerMask = 0x7fffffff
		matrixA   = 0x9908b0df
	)
	if r.index >= n {
		for k := 0; k < n; k++ {
			y := (r.mt[k] & upperMask) | (r.mt[(k+1)%n] & lowerMask)
			next := r.mt[(k+m)%n] ^ (y >> 1)
			if y&1 != 0 {
				next ^= matrixA
			}
			r.mt[k] = next
		}
		r.index = 0
	}
	y := r.mt[r.index]
	r.index++
	y ^= y >> 11
	y ^= (y << 7) & 0x9d2c5680
	y ^= (y << 15) & 0xefc60000
	y ^= y >> 18
	return y
}

// below は 0 以上 n 未満の整数を返す（Python の _randbelow_with_getrandbits、n は 2^32 未満）。
func (r *pyRandom) below(n int) int {
	k := bits.Len(uint(n))
	for {
		if v := int(r.uint32() >> (32 - k)); v < n {
			return v
		}
	}
}

// Order は、0 から n-1 までの列を random.Random.shuffle で並べ替えた結果を返す。
// 長さ n の列 x を shuffle した結果は、x[Order(n)[0]], x[Order(n)[1]], ... になる。
func (r *pyRandom) Order(n int) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := r.below(i + 1)
		order[i], order[j] = order[j], order[i]
	}
	return order
}
