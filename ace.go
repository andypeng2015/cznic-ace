// Copyright 2024 Jan Mercl. All rights reserved.
// Use of the source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package Abstract Compression Engine provides special-purpose lossless
// entropy coding/decoding.
//
// The algorithm used is a simplified variation of [Re-Pair], a grammar-based
// compression algorithm.
//
// No wire/transport format is provided, hence the "abstract" part of the name.
//
// The engine is not practical for huge files as it consumes several bytes per
// every sequence symbol.
//
// # Compression ratios
//
//	me@3900x:~/src/modernc.org/ace$ make test
//	=== RUN   TestMemory0
//	    all_test.go:79: abcabdabcabd   : syms in=       12 syms out=      8 k=66.67% te=         5.23µs td=         1.81µs
//	    all_test.go:79: enwik3         : syms in=    1,000 syms out=    370 k=37.00% te=       583.97µs td=        39.13µs
//	    all_test.go:79: enwik4         : syms in=   10,000 syms out=  3,552 k=35.52% te=     6.007273ms td=      416.999µs
//	    all_test.go:79: enwik5         : syms in=  100,000 syms out= 25,913 k=25.91% te=    59.009477ms td=     3.375836ms
//	    all_test.go:79: enwik6         : syms in=1,000,000 syms out=195,100 k=19.51% te=   617.892011ms td=    42.409767ms
//	    all_test.go:79: gettysburg     : syms in=    1,463 syms out=    737 k=50.38% te=     1.828538ms td=      434.869µs
//	    all_test.go:79: gettysburgx10  : syms in=   14,630 syms out=  1,497 k=10.23% te=    17.984327ms td=       479.47µs
//	    all_test.go:79: gettysburgx100 : syms in=  146,300 syms out=  1,510 k= 1.03% te=    75.125338ms td=     1.015608ms
//	    all_test.go:79: zero3          : syms in=    1,000 syms out=     22 k= 2.20% te=       293.34µs td=         8.44µs
//	    all_test.go:79: zero4          : syms in=   10,000 syms out=     29 k= 0.29% te=     3.578306ms td=        54.54µs
//	    all_test.go:79: zero5          : syms in=  100,000 syms out=     36 k= 0.04% te=    36.834274ms td=      505.109µs
//	    all_test.go:79: zero6          : syms in=1,000,000 syms out=     43 k= 0.00% te=   352.439521ms td=     9.489138ms
//	--- PASS: TestMemory0 (1.23s)
//	PASS
//	ok  	modernc.org/ace	1.233s
//	me@3900x:~/src/modernc.org/ace$
//
// # Performance
//
//	me@3900x:~/src/modernc.org/ace$ make benchmark
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/ace
//	cpu: AMD Ryzen 9 3900X 12-Core Processor
//	BenchmarkEncodeEnwik6-24    	       2	 608996242 ns/op	   1.64 MB/s	13121316 B/op	    7729 allocs/op
//	BenchmarkDecodeEnwik6-24    	      27	  52842235 ns/op	  18.92 MB/s	15878911 B/op	    7556 allocs/op
//	PASS
//	ok  	modernc.org/ace	4.669s
//	me@3900x:~/src/modernc.org/ace$
//
// [Re-Pair]: https://en.wikipedia.org/wiki/Re-Pair
package ace // import "modernc.org/ace"

import (
	"slices"
)

// Symbol represents a sequence item.
type Symbol uint32

type pair struct{ a, b Symbol }

// Memory represents what the engine has learned.
type Memory struct {
	firstMeta   Symbol
	grammar     []Symbol
	nextMeta    Symbol
	pair2symbol map[pair]Symbol
	pairs       map[pair]struct{}
	prev        Symbol
	window      []Symbol
	write       func(Symbol)

	prevValid bool
}

// NewEncoder returns a newly created Memory suitable for encoding.
//
// The 'window' parameter sets the size of the compression window.  The
// compression ratio may improve with larger values, but the improvements
// diminish quickly. A usable value for text sequences is ~32.
//
// The 'write' function is called to create the output sequence.
//
// The encoded sequence is self-describing, meaning there is no separate
// dictionary that needs to be stored/transmitted etc.
//
// All symbols passed latter to Encode method must be in [0, firstMeta).  Meta
// symbols may overflow the maximum Symbol value, this is not detected.
//
// The only parameter that the Encoder and Decoder must agree upon is the
// cardinality of the alphabet of the sequence being encoded, ie. the value of
// the 'firtsMeta' argument. If the input sequence consists of, say ASCII-only
// characters, this value would be 128.  For a byte sequence pass 256. If the
// symbols are Unicode runes then unicode.MaxRune+1 is a safe value of the
// 'firstMeta' argument. An easy way how to share this value without prior
// knowledge of the decoder could be, for example, to prepend the 'firstMeta'
// value to the output sequence, so the decoder can read it back.
//
// Re-encoding the encoded sequence with correctly adjusted 'firstMeta'
// produces the same sequence. In other words, no symbol pair appears more than
// once in the encoded sequence.
func NewEncoder(window int, firstMeta Symbol, write func(Symbol)) (*Memory, error) {
	return &Memory{
		firstMeta:   firstMeta,
		nextMeta:    firstMeta,
		pair2symbol: map[pair]Symbol{},
		window:      make([]Symbol, 0, max(window, 2)),
		write:       write,
	}, nil
}

// NewDecoder returns a newly created Memory suitable for decoding. The value
// of 'firstMeta' must be the same one used to encode the sequence. See
// NewEncoder for more details.
func NewDecoder(firstMeta Symbol, write func(Symbol)) (*Memory, error) {
	return &Memory{
		firstMeta:   firstMeta,
		nextMeta:    firstMeta,
		pair2symbol: map[pair]Symbol{},
		pairs:       map[pair]struct{}{},
		write:       write,
	}, nil
}

// Encode adds encoding of s to the output sequence.
func (m *Memory) Encode(s Symbol) {
	if len(m.window) == cap(m.window) {
		m.reduce()
	}
	m.window = append(m.window, s)
}

// FinishEncode flushes the output sequence.
func (m *Memory) FinishEncode() {
	for len(m.window) != 0 {
		m.reduce()
	}
}

func (m *Memory) reduce() {
	for i := range m.window[:len(m.window)-1] {
		p := pair{m.window[i], m.window[i+1]}
		if s, ok := m.pair2symbol[p]; ok {
			m.window[i] = s
			m.window = slices.Delete(m.window, i+1, i+2)
			return
		}
	}

	s := m.window[0]
	m.window = slices.Delete(m.window, 0, 1)
	m.write(s)
	if m.prevValid {
		p := pair{m.prev, s}
		if _, ok := m.pair2symbol[p]; !ok {
			t := m.nextMeta
			m.pair2symbol[p] = t
			m.nextMeta++
		}
	}
	m.prev = s
	m.prevValid = true
}

func (m *Memory) decode(s Symbol) {
	switch {
	case s >= m.firstMeta:
		s -= m.firstMeta
		m.decode(m.grammar[s])
		m.decode(m.grammar[s+1])
	default:
		m.write(s)
	}
}

// Decode reconstructs the symbol sequence that 's' represents.
func (m *Memory) Decode(s Symbol) {
	m.decode(s)
	switch {
	case !m.prevValid:
		m.grammar = append(m.grammar, s)
	default:
		p := pair{m.prev, s}
		if _, ok := m.pairs[p]; !ok {
			m.pairs[p] = struct{}{}
			m.grammar = append(m.grammar, s)
		}
	}
	m.prev = s
	m.prevValid = true
}
