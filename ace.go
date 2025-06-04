package ace // import "modernc.org/ace"

import "slices"

type pair struct{ a, b uint32 }

// Encoder represents the encoding state.
type Encoder struct {
	firstMeta   uint32
	pair2Pos    map[pair]uint32
	pos         uint32
	prev        uint32
	reduceIndex int
	window      []uint32
	write       func(uint32)
}

// NewEncoder returns a newly created Encoder. 'write' is called to output symbols.
func NewEncoder(firstMeta uint32, write func(uint32)) (*Encoder, error) {
	return &Encoder{
		firstMeta: firstMeta,
		pair2Pos:  map[pair]uint32{},
		window:    make([]uint32, 0, 32),
		write:     write,
	}, nil
}

// Encode adds the encoding of 's' to the encoded sequence. 's' < 'firstMeta'.
func (e *Encoder) Encode(s uint32) {
	if len(e.window) == cap(e.window) {
		e.reduce()
	}
	e.window = append(e.window, s)
}

// Flush flushes the output sequence. Must be called before using the output.
func (e *Encoder) Flush() {
	for len(e.window) != 0 {
		e.reduce()
	}
}

func (e *Encoder) reduce() {
	for i := e.reduceIndex; i < len(e.window)-1; i++ {
		p := pair{e.window[i], e.window[i+1]}
		if pos, ok := e.pair2Pos[p]; ok {
			e.window[i] = uint32(pos) + e.firstMeta
			e.window = slices.Delete(e.window, i+1, i+2)
			e.reduceIndex = max(0, i-1)
			return
		}
	}
	s := e.window[0]
	e.window = slices.Delete(e.window, 0, 1)
	e.reduceIndex = 0
	e.write(s)
	if e.pos != 0 {
		p := pair{e.prev, s}
		if _, ok := e.pair2Pos[p]; !ok {
			e.pair2Pos[p] = e.pos - 1
		}
	}
	e.pos++
	e.prev = s
}

// Decoder represents the decoding state.
type Decoder struct {
	firstMeta uint32
	grammar   []uint32
	write     func(uint32)
}

// NewDecoder returns a newly created Decoder. 'firstMeta' is the value used to
// encode the sequence. 'write' is called to output symbols.
func NewDecoder(firstMeta uint32, write func(uint32)) (*Decoder, error) {
	return &Decoder{
		firstMeta: firstMeta,
		write:     write,
	}, nil
}

func (d *Decoder) decode(s uint32) {
	switch {
	case s >= d.firstMeta:
		s -= d.firstMeta
		d.decode(d.grammar[s])
		d.decode(d.grammar[s+1])
	default:
		d.write(s)
	}
}

// Decode adds the expansion of 's' to the decoded sequence.
func (d *Decoder) Decode(s uint32) {
	d.decode(s)
	d.grammar = append(d.grammar, s)
}
