// Package ace is an example ACE compressor/decompressor using a particular
// wire format.
//
// # Highlights
//
//   - ASCII-only streams handed to Compress pass through compressed of
//     unchanged, they never expand.
//   - ASCII-only streams handed to Decompress pass through unchanged.
//   - Suitable for inputs up to ~100M. Usable for inputs up to ~1GB but the
//     memory consumption gets prohibitive quickly.
//
// # Characteristics
//
//	all_test.go:54: abcabdabcabd       bytes in=        12 bytes out=        6 k=50.00% bits/byte= 4.00
//	all_test.go:54: example_goabi0.ssa bytes in=       357 bytes out=      223 k=62.46% bits/byte= 5.00
//	all_test.go:54: bbpe               bytes in=      1521 bytes out=      879 k=57.79% bits/byte= 4.62
//	all_test.go:54: logo.png           bytes in=     28000 bytes out=    25539 k=91.21% bits/byte= 7.30
//	all_test.go:54: enwik3             bytes in=      1000 bytes out=      388 k=38.80% bits/byte= 3.10
//	all_test.go:54: enwik4             bytes in=     10000 bytes out=     4699 k=46.99% bits/byte= 3.76
//	all_test.go:54: enwik5             bytes in=    100000 bytes out=    44362 k=44.36% bits/byte= 3.55
//	all_test.go:54: enwik6             bytes in=   1000000 bytes out=   407220 k=40.72% bits/byte= 3.26
//	all_test.go:54: enwik7             bytes in=  10000000 bytes out=  3898742 k=38.99% bits/byte= 3.12
//	all_test.go:54: enwik8             bytes in= 100000000 bytes out= 35959476 k=35.96% bits/byte= 2.88
//	all_test.go:54: enwik9             bytes in=1000000000 bytes out=295480873 k=29.55% bits/byte= 2.36
//	all_test.go:54: gettysburg         bytes in=      1463 bytes out=      828 k=56.60% bits/byte= 4.53
//	all_test.go:54: gettysburgx10      bytes in=     14630 bytes out=     1900 k=12.99% bits/byte= 1.04
//	all_test.go:54: gettysburgx100     bytes in=    146300 bytes out=     1920 k= 1.31% bits/byte= 0.10
//	all_test.go:54: zero3              bytes in=      1000 bytes out=       13 k= 1.30% bits/byte= 0.10
//	all_test.go:54: zero4              bytes in=     10000 bytes out=       19 k= 0.19% bits/byte= 0.02
//	all_test.go:54: zero5              bytes in=    100000 bytes out=       24 k= 0.02% bits/byte= 0.00
//	all_test.go:54: zero6              bytes in=   1000000 bytes out=       30 k= 0.00% bits/byte= 0.00
//	all_test.go:54: zero7              bytes in=  10000000 bytes out=       38 k= 0.00% bits/byte= 0.00
//	all_test.go:54: zero8              bytes in= 100000000 bytes out=       47 k= 0.00% bits/byte= 0.00
//	all_test.go:54: zero9              bytes in=1000000000 bytes out=       53 k= 0.00% bits/byte= 0.00
//
// # Performance
//
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/ace/lib
//	cpu: AMD Ryzen 9 3900X 12-Core Processor
//	BenchmarkEncode/abcabdabcabd-24          1000000           1089 ns/op    11.02 MB/s           54 B/op           7 allocs/op
//	BenchmarkEncode/example_goabi0.ssa-24       8102         151350 ns/op     2.36 MB/s          271 B/op         224 allocs/op
//	BenchmarkEncode/bbpe-24                     2094         592393 ns/op     2.57 MB/s          941 B/op         880 allocs/op
//	BenchmarkEncode/logo.png-24                   73       15651102 ns/op     1.79 MB/s        37568 B/op       25542 allocs/op
//	BenchmarkEncode/enwik3-24                   4168         281553 ns/op     3.55 MB/s          440 B/op         389 allocs/op
//	BenchmarkEncode/enwik4-24                    396        3108153 ns/op     3.22 MB/s         5306 B/op        4700 allocs/op
//	BenchmarkEncode/enwik5-24                     44       26701310 ns/op     3.75 MB/s        65537 B/op       44366 allocs/op
//	BenchmarkEncode/enwik6-24                      5      240706788 ns/op     4.15 MB/s      1802851 B/op      407431 allocs/op
//	BenchmarkEncode/enwik7-24                      1     2574154010 ns/op     3.88 MB/s     59648712 B/op     3906966 allocs/op
//	BenchmarkEncode/enwik8-24                      1    29186693396 ns/op     3.43 MB/s    481920312 B/op    36025089 allocs/op
//	BenchmarkEncode/enwik9-24                      1   317493310550 ns/op     3.15 MB/s   3862774584 B/op   296005225 allocs/op
//	BenchmarkEncode/gettysburg-24               2276         536365 ns/op     2.73 MB/s          877 B/op         829 allocs/op
//	BenchmarkEncode/gettysburgx10-24             543        2009892 ns/op     7.28 MB/s         2055 B/op        1901 allocs/op
//	BenchmarkEncode/gettysburgx100-24            100       10657283 ns/op    13.73 MB/s         2549 B/op        1921 allocs/op
//	BenchmarkEncode/zero3-24                   21285          57580 ns/op    17.37 MB/s           61 B/op          14 allocs/op
//	BenchmarkEncode/zero4-24                    2314         534238 ns/op    18.72 MB/s           68 B/op          20 allocs/op
//	BenchmarkEncode/zero5-24                     226        5041743 ns/op    19.83 MB/s           95 B/op          25 allocs/op
//	BenchmarkEncode/zero6-24                      22       51306592 ns/op    19.49 MB/s          224 B/op          31 allocs/op
//	BenchmarkEncode/zero7-24                       2      520978218 ns/op    19.19 MB/s         2704 B/op          45 allocs/op
//	BenchmarkEncode/zero8-24                       1     5018780147 ns/op    19.93 MB/s         7152 B/op          63 allocs/op
//	BenchmarkEncode/zero9-24                       1    52598896083 ns/op    19.01 MB/s         7200 B/op          69 allocs/op
//	BenchmarkDecode/abcabdabcabd-24          2090677          569.3 ns/op    21.08 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/example_goabi0.ssa-24     134604           8657 ns/op    41.24 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/bbpe-24                    29666          38341 ns/op    39.67 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/logo.png-24                 1282         913779 ns/op    30.64 MB/s          339 B/op           1 allocs/op
//	BenchmarkDecode/enwik3-24                  63730          17495 ns/op    57.16 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/enwik4-24                   5280         226735 ns/op    44.10 MB/s           58 B/op           1 allocs/op
//	BenchmarkDecode/enwik5-24                    540        2233404 ns/op    44.77 MB/s          983 B/op           1 allocs/op
//	BenchmarkDecode/enwik6-24                     52       20795444 ns/op    48.09 MB/s        79294 B/op           1 allocs/op
//	BenchmarkDecode/enwik7-24                      5      219534498 ns/op    45.55 MB/s      6650364 B/op           9 allocs/op
//	BenchmarkDecode/enwik8-24                      1     2390250619 ns/op    41.84 MB/s    251548840 B/op          51 allocs/op
//	BenchmarkDecode/enwik9-24                      1    26252616665 ns/op    38.09 MB/s   1879143592 B/op          60 allocs/op
//	BenchmarkDecode/gettysburg-24              29118          35473 ns/op    41.24 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/gettysburgx10-24            8044         151748 ns/op    96.41 MB/s           51 B/op           1 allocs/op
//	BenchmarkDecode/gettysburgx100-24           1450         801055 ns/op   182.63 MB/s           50 B/op           1 allocs/op
//	BenchmarkDecode/zero3-24                  221763           5180 ns/op   193.07 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/zero4-24                   24373          44696 ns/op   223.73 MB/s           48 B/op           1 allocs/op
//	BenchmarkDecode/zero5-24                    2798         453158 ns/op   220.67 MB/s           49 B/op           1 allocs/op
//	BenchmarkDecode/zero6-24                     243        4560808 ns/op   219.26 MB/s           61 B/op           1 allocs/op
//	BenchmarkDecode/zero7-24                      26       45419736 ns/op   220.17 MB/s          195 B/op           1 allocs/op
//	BenchmarkDecode/zero8-24                       3      458197598 ns/op   218.25 MB/s         1117 B/op           1 allocs/op
//	BenchmarkDecode/zero9-24                       1     4489878338 ns/op   222.72 MB/s         4392 B/op          11 allocs/op
package ace // import "modernc.org/ace/lib"

import (
	"io"
	"math/bits"
	"slices"
	"sync"
)

var (
	encs = sync.Pool{New: func() any {
		return &encoder{}
	}}
	decs = sync.Pool{New: func() any {
		return &decoder{}
	}}
)

/*

# Encoding

Symbols 0x00-maxASCII:
	- One "0" bit. (Type "0" symbol marker)
	- If in non-ASCII mode another "0" bit.
	- Symbol bits 6 to bit 0, in that order (MSB first).

This is preferential treatment for short ASCII texts, like say "item" that we
cannot compress well or at all, but we don't want to expand them.

Symbols 0x80-0xff: (only in non-ASCII mode)
	- One "0" bit. (Type "0" symbol marker)
	- Symbol bits 7 to bit 0, in that order (MSB first).

All other symbols start with a "1" bit. (Type "1" symbol marker) What follows
and how is it to be interpreted is mode and position dependent.

If the encoded output last symbol is type "0" and the symbol content bits are
not all zero and the symbol content bits have an all-zero bits trailer and this
zero bits trailer partially or in full falls into the last byte of the encoded
output then this byte can be and is dropped.

*/

const (
	firstMeta = 0x100
	maxASCII  = 0x7f
)

type pair struct{ a, b uint32 }

// encoder represents the encoding state.
type encoder struct {
	bitBuf         byte
	bitBufBits     int
	dst            io.Writer
	dstBitsWritten int64 // bits written
	pair2Pos       map[pair]uint32
	pos            uint32
	prev           uint32
	reduceIndex    int
	srcBuf         [1]byte
	window         []uint32

	// Last, all zero bits of an incomplete output byte of a type "0" non-zero
	// symbol can be dropped.
	canDrop  bool
	nonASCII bool // Initial mode is ASCII.
}

// newEncoder returns a newly created Encoder.
func newEncoder() (r *encoder) {
	return encs.Get().(*encoder).reset(true)
}

func (e *encoder) reset(hard bool) (r *encoder) {
	if e.pair2Pos == nil {
		e.pair2Pos = map[pair]uint32{}
	} else {
		clear(e.pair2Pos)
	}
	e.pos = 0
	e.prev = 0
	e.reduceIndex = 0
	e.srcBuf[0] = 0
	if e.window == nil {
		e.window = make([]uint32, 0, 32)
	} else {
		e.window = e.window[:0]
	}
	e.nonASCII = false
	if hard {
		e.bitBuf = 0
		e.bitBufBits = 0
		e.canDrop = false
		e.dst = nil
		e.dstBitsWritten = 0
	}
	return e
}

func (e *encoder) writeBit(b byte) error {
	if e.bitBufBits == 8 {
		if err := e.flushByte(); err != nil {
			return err
		}
	}

	if b != 0 {
		b = 1
	}
	e.bitBuf |= b << (7 - e.bitBufBits)
	e.bitBufBits++
	e.dstBitsWritten++
	return nil
}

func (e *encoder) flushByte() error {
	if _, err := e.dst.Write([]byte{e.bitBuf}); err != nil {
		return err
	}

	e.bitBuf = 0
	e.bitBufBits = 0
	return nil
}

// The highest symbol that can appear at zero-based 'pos' of an encoded
// sequence.
func sup(pos uint32) (r uint32) {
	if pos < 2 {
		return firstMeta - 1
	}

	return pos - 2 + firstMeta
}

func (e *encoder) prefixCode(n, m uint32) (err error) {
	switch {
	case n >= m || m == 0:
		panic("internal error")
	case m == 1:
		return nil
	}

	bits := bits.Len32(m - 1)
	cutoff := uint32(1)<<bits - m
	switch {
	case n < cutoff:
		bits--
	default:
		n += cutoff
	}
	for m = 1 << (bits - 1); m != 0; m >>= 1 {
		var bit byte
		if n&m != 0 {
			bit = 1
		}
		if err = e.writeBit(bit); err != nil {
			return err
		}
	}
	return nil
}

func (e *encoder) meta(n, sup uint32) (err error) {
	if !e.nonASCII {
		sup++
	}
	if err = e.writeBit(1); err != nil {
		return err
	}

	return e.prefixCode(n-firstMeta, sup+1-firstMeta)
}

func (e *encoder) write(n uint32) (err error) {
	e.canDrop = false
	switch {
	case n <= maxASCII:
		if e.nonASCII {
			if err = e.writeBit(0); err != nil {
				return err
			}
		}

		for m := byte(0x80); m != 0; m >>= 1 {
			if err = e.writeBit(byte(n) & m); err != nil {
				return err
			}
		}
		e.canDrop = n != 0
		return nil
	case n < firstMeta:
		if !e.nonASCII {
			sup := sup(e.pos)
			if err = e.meta(sup+1, sup); err != nil {
				return err
			}

			e.nonASCII = true
		}

		if err = e.writeBit(0); err != nil {
			return err
		}

		for m := byte(0x80); m != 0; m >>= 1 {
			if err = e.writeBit(byte(n) & m); err != nil {
				return err
			}
		}
		e.canDrop = n != 0
		return nil
	default:
		return e.meta(n, sup(e.pos))
	}
}

// encode adds the encoding of 'sym' to the encoded sequence. 'sym' < 'firstMeta'.
func (e *encoder) encode(sym uint32) (err error) {
	if len(e.window) == cap(e.window) {
		if err = e.reduce(); err != nil {
			return err
		}
	}
	e.window = append(e.window, sym)
	return nil
}

// flush flushes the output. Must be called before completing.
func (e *encoder) flush() (err error) {
	for len(e.window) != 0 {
		if err = e.reduce(); err != nil {
			return err
		}
	}

	if e.bitBufBits != 0 {
		if !e.canDrop || e.bitBuf != 0 {
			return e.flushByte()
		}

		e.dstBitsWritten -= int64(e.bitBufBits)
	}
	return nil
}

func (e *encoder) reduce() (err error) {
	for i := e.reduceIndex; i < len(e.window)-1; i++ {
		p := pair{e.window[i], e.window[i+1]}
		if pos, ok := e.pair2Pos[p]; ok {
			e.window[i] = uint32(pos) + firstMeta
			e.window = slices.Delete(e.window, i+1, i+2)
			e.reduceIndex = max(0, i-1)
			return
		}
	}
	sym := e.window[0]
	e.window = slices.Delete(e.window, 0, 1)
	e.reduceIndex = 0
	if err = e.write(sym); err != nil {
		return err
	}

	if e.pos != 0 {
		p := pair{e.prev, sym}
		if _, ok := e.pair2Pos[p]; !ok {
			e.pair2Pos[p] = e.pos - 1
		}
	}
	e.pos++
	e.prev = sym
	return nil
}

// Compress encodes 'src' into 'dst'.
func Compress(dst io.Writer, src io.Reader) (bytesRead, bitsWritten int64, err error) {
	e := newEncoder()
	e.dst = dst

	defer func() {
		encs.Put(e.reset(true))
	}()

	for {
		if _, err := src.Read(e.srcBuf[:]); err != nil {
			if err != io.EOF {
				return -1, -1, err
			}

			if err = e.flush(); err != nil {
				return -1, -1, err
			}

			return bytesRead, e.dstBitsWritten, nil
		}

		bytesRead++
		b := e.srcBuf[0]
		if err = e.encode(uint32(b)); err != nil {
			return -1, -1, err
		}
	}
	panic("unreachable")
}

// decoder represents the decoding state.
type decoder struct {
	bitBuf     byte
	bitBufBits int
	dst        io.Writer
	dstBuf     [1]byte
	grammar    []uint32
	rBytes     int64
	src        io.Reader
	srcBuf     [1]byte
	wBytes     int64

	acceptEOF bool // Accept premature EOF in readBits, see canDrop in encoder
	nonASCII  bool // Initial mode is ASCII.
}

// newDecoder returns a newly created Decoder. `write' is called to output symbols.
func newDecoder(dst io.Writer, src io.Reader) (r *decoder) {
	r = decs.Get().(*decoder).reset(true)
	r.dst = dst
	r.src = src
	return r
}

func (d *decoder) reset(hard bool) (r *decoder) {
	d.bitBufBits = 0
	d.grammar = d.grammar[:0]
	d.nonASCII = false
	if hard {
		d.bitBuf = 0
		d.dst = nil
		d.dstBuf[0] = 0
		d.rBytes = 0
		d.src = nil
		d.srcBuf[0] = 0
		d.wBytes = 0
	}
	return d
}

func (d *decoder) readBit() (r byte, err error) {
	if d.bitBufBits == 0 {
		if _, err := d.src.Read(d.srcBuf[:]); err != nil {
			return 0, err
		}

		d.rBytes++
		d.bitBuf = d.srcBuf[0]
		d.bitBufBits = 8
	}
	d.bitBufBits--
	return d.bitBuf >> d.bitBufBits & 1, nil
}

func (d *decoder) readBits(n uint32) (r uint32, err error) {
	var b byte
	seenNonZeroBit := false
	for i := uint32(0); i < n; i++ {
		if b, err = d.readBit(); err != nil {
			if err == io.EOF && d.acceptEOF && seenNonZeroBit {
				return (r << (n - i)), nil
			}

			return 0, err
		}

		if b != 0 {
			seenNonZeroBit = true
		}
		r = r<<1 | uint32(b)
	}
	return r, nil
}

func (d *decoder) write(b byte) (err error) {
	d.dstBuf[0] = b
	_, err = d.dst.Write(d.dstBuf[:])
	d.wBytes++
	return err
}

func (d *decoder) decode0(sym uint32) (err error) {
	switch {
	case sym >= firstMeta:
		pos := sym - firstMeta
		d.decode0(d.grammar[pos])
		d.decode0(d.grammar[pos+1])
		return nil
	default:
		return d.write(byte(sym))
	}
}

// decode adds the expansion of 'sym' to the decoded sequence.
func (d *decoder) decode(sym uint32) (err error) {
	if err = d.decode0(sym); err != nil {
		return err
	}

	d.grammar = append(d.grammar, sym)
	return nil
}

// The leading "1" bit was already consumed.
func (d *decoder) prefixCode(m uint32) (r uint32, err error) {
	switch {
	case m == 0:
		panic("internal error")
	case m == 1:
		return 0, nil
	}

	bits := bits.Len32(m - 1)
	cutoff := uint32(1)<<bits - m
	if r, err = d.readBits(uint32(bits) - 1); err != nil {
		return 0, err
	}

	if r < cutoff {
		return r, nil
	}

	bit, err := d.readBit()
	if err != nil && err != io.EOF {
		return 0, err
	}

	return (r<<1 | uint32(bit) - cutoff), nil
}

// Decompress decodes 'src' into 'dst'.
func Decompress(dst io.Writer, src io.Reader) (bytesRead, bytesWritten int64, err error) {
	d := newDecoder(dst, src)

	defer func() {
		decs.Put(d.reset(true))
	}()

	var b byte
	var s uint32
	for {
		b, err = d.readBit()
		if err != nil {
			if err == io.EOF {
				return d.rBytes, d.wBytes, nil
			}

			return 0, 0, err
		}

		switch {
		case b == 0:
			d.acceptEOF = true
			n := uint32(7)
			if d.nonASCII {
				n++
			}

			if s, err = d.readBits(n); err != nil {
				if err == io.EOF {
					return d.rBytes, d.wBytes, nil
				}

				return 0, 0, err
			}

			if err = d.decode(s); err != nil {
				return 0, 0, err
			}
		default:
			d.acceptEOF = false
			sup := sup(uint32(len(d.grammar)))
			if !d.nonASCII {
				sup++
			}
			if s, err = d.prefixCode(sup + 1 - firstMeta); err != nil {
				return 0, 0, err
			}

			if s+firstMeta == sup && !d.nonASCII {
				d.nonASCII = true
				continue
			}

			if err = d.decode(s + firstMeta); err != nil {
				return 0, 0, err
			}
		}
	}
	panic("unreachable")
}
