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
//	    all_test.go:79: testdata/abcabdabcabd         : syms in=       12 syms out=      8 k=66.67% te=         7.54µs td=         2.17µs
//	    all_test.go:79: testdata/enwik3               : syms in=    1,000 syms out=    370 k=37.00% te=      559.809µs td=         67.4µs
//	    all_test.go:79: testdata/enwik4               : syms in=   10,000 syms out=  3,552 k=35.52% te=     5.922903ms td=      812.179µs
//	    all_test.go:79: testdata/enwik5               : syms in=  100,000 syms out= 25,913 k=25.91% te=    67.261135ms td=     5.925143ms
//	    all_test.go:79: testdata/enwik6               : syms in=1,000,000 syms out=195,100 k=19.51% te=   670.067755ms td=    90.508405ms
//	    all_test.go:79: testdata/gettysburg           : syms in=    1,463 syms out=    737 k=50.38% te=     1.310438ms td=       234.09µs
//	    all_test.go:79: testdata/gettysburgx10        : syms in=   14,630 syms out=  1,497 k=10.23% te=    10.602627ms td=      473.579µs
//	    all_test.go:79: testdata/gettysburgx100       : syms in=  146,300 syms out=  1,510 k= 1.03% te=    59.949765ms td=     2.503916ms
//	    all_test.go:79: testdata/zero3                : syms in=    1,000 syms out=     22 k= 2.20% te=      316.599µs td=         15.5µs
//	    all_test.go:79: testdata/zero4                : syms in=   10,000 syms out=     29 k= 0.29% te=     3.699476ms td=       121.07µs
//	    all_test.go:79: testdata/zero5                : syms in=  100,000 syms out=     36 k= 0.04% te=    38.300292ms td=     1.141558ms
//	    all_test.go:79: testdata/zero6                : syms in=1,000,000 syms out=     43 k= 0.00% te=   390.746988ms td=    10.888656ms
//	--- PASS: TestMemory0 (1.36s)
//	PASS
//	ok  	modernc.org/ace	1.366s
//	me@3900x:~/src/modernc.org/ace$
//
// # Performance
//
//	me@3900x:~/src/modernc.org/ace$ make benchmark
//	me@3900x:~/src/modernc.org/ace$
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/ace
//	cpu: AMD Ryzen 9 3900X 12-Core Processor            
//	BenchmarkEncodeEnwik6-24    	       2	 638020656 ns/op	   1.57 MB/s	13116684 B/op	    7699 allocs/op
//	BenchmarkDecodeEnwik6-24    	      13	  82602987 ns/op	  12.11 MB/s	23232729 B/op	   15247 allocs/op
//	PASS
//	ok  	modernc.org/ace	4.453s
//
// [Re-Pair]: https://en.wikipedia.org/wiki/Re-Pair
package ace // import "modernc.org/ace"

import (
	"slices"
)

// Symbol represents a sequence item.
type Symbol uint32

type pair struct{ a, b Symbol }

type pair2symbol map[pair]Symbol

type symbol2pair map[Symbol]pair

// Memory represents what the engine has learned.
type Memory struct {
	firstMeta   Symbol
	nextMeta    Symbol
	pair2symbol pair2symbol
	prev        Symbol
	symbol2pair symbol2pair
	window      []Symbol
	write       func(Symbol)

	prevValid bool
}

func newMemory(window int, firstMeta Symbol, write func(Symbol), decode bool) (*Memory, error) {
	r := &Memory{
		firstMeta:   firstMeta,
		nextMeta:    firstMeta,
		pair2symbol: pair2symbol{},
		window: make([]Symbol, 0, window),
		write:  write,
	}
	if decode {
		r.symbol2pair = symbol2pair{}
	}
	return r, nil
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
	return newMemory(max(window, 2), firstMeta, write, false)
}

// NewDecoder returns a newly created Memory suitable for decoding. The value
// of 'firstMeta' must be the same one used to encode the sequence. See
// NewEncoder for more details.
func NewDecoder(firstMeta Symbol, write func(Symbol)) (*Memory, error) {
	return newMemory(0, firstMeta, write, true)
}

func (m *Memory) learn(s Symbol) {
	if m.prevValid {
		p := pair{m.prev, s}
		if _, ok := m.pair2symbol[p]; !ok {
			t := m.nextMeta
			m.pair2symbol[p] = t
			if m.symbol2pair != nil {
				m.symbol2pair[t] = p
			}
			m.nextMeta++
		}
	}
	m.prev = s
	m.prevValid = true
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
	m.learn(s)
}

func (m *Memory) decode(s Symbol) {
	switch {
	case s >= m.firstMeta:
		p := m.symbol2pair[s]
		m.decode(p.a)
		m.decode(p.b)
	default:
		m.write(s)
	}
}

// Decode reconstructs the symbol sequence that 's' represents.
func (m *Memory) Decode(s Symbol) {
	m.decode(s)
	m.learn(s)
}
