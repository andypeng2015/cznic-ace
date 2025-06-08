// Package ace is an example using the ACE algorithm.
//
// This particular implementation:
//
//   - Limits the memory usage in exchange for worse compression ratio, making
//     it usable for compressing also large streams.
//   - Specializes on low overhead when compressing short texts.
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

# Symbol encoding

Symbols 0x00-0x7f:
	- One "0" bit.
	- If in 8-bit mode another "0" bit.
	- Symbol bits 6 to bit 0, in that order (MSB first).

This is preferential treatment for very short ASCII texts, like say "item" that
we cannot compress well or at all. At least we will not expand them.

Symbols 0x80-0xff: (only in 8-bit mode)
	- One "0" bit.
	- Symbol bits 7 to bit 0, in that order (MSB first).

All other symbols start with a "1" bit. What follows and how is it to be
interpreted is context dependent.

*/

const (
	firstMeta   = 0x100
	resetWindow = 1 << 24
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

	mode8bit bool // Initial mode is 7 bit.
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
	e.mode8bit = false
	if hard {
		e.bitBuf = 0
		e.bitBufBits = 0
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
	// trc("bit %v", b)
	e.bitBuf |= b << (7 - e.bitBufBits)
	e.bitBufBits++
	e.dstBitsWritten++
	return nil
}

func (e *encoder) flushByte() error {
	//trc("%#U", e.bitBuf)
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
		return 0xff
	}

	return firstMeta + pos - 2
}

func (e *encoder) prefixCode(n, m uint32) (err error) {
	switch {
	case n >= m || m == 0:
		panic(todo("", n, m))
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
	if !e.mode8bit {
		sup++
	}
	// trc("n=%#U M=%#U)", n-firstMeta, sup+1-firstMeta)
	// defer trc("----")
	if err = e.writeBit(1); err != nil {
		return err
	}

	return e.prefixCode(n-firstMeta, sup+1-firstMeta)
}

func (e *encoder) write(n uint32) (err error) {
	switch {
	case n <= 0x7f:
		if e.mode8bit {
			if err = e.writeBit(0); err != nil {
				return err
			}
		}

		for m := byte(0x80); m != 0; m >>= 1 {
			if err = e.writeBit(byte(n) & m); err != nil {
				return err
			}
		}
		return nil
	case n < firstMeta:
		if !e.mode8bit {
			sup := sup(e.pos)
			if err = e.meta(sup, sup); err != nil {
				return err
			}

			e.mode8bit = true
		}

		if err = e.writeBit(0); err != nil {
			return err
		}

		for m := byte(0x80); m != 0; m >>= 1 {
			if err = e.writeBit(byte(n) & m); err != nil {
				return err
			}
		}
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

	if e.bitBufBits != 0 && e.bitBuf != 0 {
		return e.flushByte()
	}

	return nil
}

func (e *encoder) reduce() (err error) {
	// trc("====")
	// trc("<-%#U", e.window)
	// defer func() {
	// 	trc("->%#U", e.window)
	// }()
	for i := e.reduceIndex; i < len(e.window)-1; i++ {
		p := pair{e.window[i], e.window[i+1]}
		if pos, ok := e.pair2Pos[p]; ok {
			e.window[i] = uint32(pos) + firstMeta
			// trc("%v:%#U pos=%v firstMeta=%#U", i, e.window, pos, firstMeta)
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

// Compress encodes 'src' into 'dst'. Returns the number of bytes read, number
// of bits written and an error, if any.
func Compress(dst io.Writer, src io.Reader) (rBytes, wBits int64, err error) {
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

			return rBytes, e.dstBitsWritten, nil
		}

		rBytes++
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

	mode8bit bool // Initial mode is 7 bit.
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
	d.mode8bit = false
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
	// defer func() { trc("bit=%#0x err=%v", r, err) }()
	if d.bitBufBits == 0 {
		if _, err := d.src.Read(d.srcBuf[:]); err != nil {
			return 0, err
		}

		d.rBytes++
		d.bitBuf = d.srcBuf[0]
		d.bitBufBits = 8
		// trc("buffered %#0x", d.bitBuf)
	}
	d.bitBufBits--
	return d.bitBuf >> d.bitBufBits & 1, nil
}

func (d *decoder) readBits(n uint32) (r uint32, err error) {
	// trc("---- n=%v", n)
	// defer func() { trc("     r=%#0x err=%v", r, err) }()
	var b byte
	for i := uint32(0); i < n; i++ {
		if b, err = d.readBit(); err != nil {
			if err == io.EOF && i != 0 {
				return r << (n - i), nil
			}

			return 0, err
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
	//trc("%#U", sym)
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
		panic(todo(""))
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
	if err != nil {
		return 0, err
	}

	return (r<<1 | uint32(bit) - cutoff), nil
}

// Decompress decodes 'src' into 'dst'.
func Decompress(dst io.Writer, src io.Reader) (r, w int64, err error) {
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
			n := uint32(7)
			if d.mode8bit {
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
			sup := sup(uint32(len(d.grammar)))
			if !d.mode8bit {
				sup++
			}
			if s, err = d.prefixCode(sup + 1 - firstMeta); err != nil {
				return 0, 0, err
			}

			if s == sup && !d.mode8bit {
				panic(todo(""))
			}

			if err = d.decode(s + firstMeta); err != nil {
				return 0, 0, err
			}
		}
	}
	panic("unreachable")
}
