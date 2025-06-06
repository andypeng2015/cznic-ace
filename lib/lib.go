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

// The highest symbol that can appear at 'pos' of an encoded sequence.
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
	default:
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

// encode adds the encoding of 's' to the encoded sequence. 's' < 'firstMeta'.
func (e *encoder) encode(s uint32) (err error) {
	if len(e.window) == cap(e.window) {
		if err = e.reduce(); err != nil {
			return err
		}
	}
	e.window = append(e.window, s)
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
	s := e.window[0]
	e.window = slices.Delete(e.window, 0, 1)
	e.reduceIndex = 0
	if err = e.write(s); err != nil {
		return err
	}

	if e.pos != 0 {
		p := pair{e.prev, s}
		if _, ok := e.pair2Pos[p]; !ok {
			e.pair2Pos[p] = e.pos - 1
		}
	}
	e.pos++
	e.prev = s
	return nil
}

// decoder represents the decoding state.
type decoder struct {
	grammar []uint32
}

// newDecoder returns a newly created Decoder. `write' is called to output symbols.
func newDecoder() (r *decoder) {
	return decs.Get().(*decoder).reset()
}

func (d *decoder) write(s uint32) {
	panic(todo(""))
}

func (d *decoder) reset() (r *decoder) {
	d.grammar = d.grammar[:0]
	return d
}

func (d *decoder) decode0(s uint32) {
	switch {
	case s >= firstMeta:
		s -= firstMeta
		d.decode0(d.grammar[s])
		d.decode0(d.grammar[s+1])
	default:
		d.write(s)
	}
}

// decode adds the expansion of 's' to the decoded sequence.
func (d *decoder) decode(s uint32) {
	d.decode0(s)
	d.grammar = append(d.grammar, s)
}

// Compress encodes 'src' into 'dst'. Returns the number of bytes read, number
// of _bits_ written and an error, if any.
func Compress(dst io.Writer, src io.Reader) (r, w int64, err error) {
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

			return r, e.dstBitsWritten, nil
		}

		r++
		b := e.srcBuf[0]
		if err = e.encode(uint32(b)); err != nil {
			return -1, -1, err
		}
	}

	panic(todo(""))
}

// Decompress decodes 'src' into 'dst'.
func Deompress(dst io.Writer, src io.Reader) (r, w int64, err error) {
	d := newDecoder()

	defer func() {
		decs.Put(d.reset())
	}()

	panic(todo(""))
}
