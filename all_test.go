package ace // import "modernc.org/ace"

import (
	"bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dustin/go-humanize"
)

const firstMeta = 256

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

type reader struct {
	*bufio.Reader
	cnt int
}

func (r *reader) read() (uint32, error) {
	b, err := r.ReadByte()
	if err == nil {
		r.cnt++
	}
	return uint32(b), err
}

func Test(t *testing.T) {
	for _, v := range []string{
		"abcabdabcabd",
		"bbpe",
		"enwik3",
		"enwik4",
		"enwik5",
		"enwik6",
		"gettysburg",
		"gettysburgx10",
		"gettysburgx100",
		"zero3",
		"zero4",
		"zero5",
		"zero6",
	} {
		in := filepath.Join("testdata", v)
		f, err := os.Open(in)
		if err != nil {
			t.Fatalf("%v: %v", in, err)
		}

		r := &reader{Reader: bufio.NewReader(f)}
		t0 := time.Now()
		encoded := testEncode(t, firstMeta, r)
		te := time.Since(t0)
		f.Close()
		var maxUsed uint32
		for _, v := range encoded {
			maxUsed = max(uint32(v), maxUsed)
		}
		t0 = time.Now()
		decoded := testDecode(t, firstMeta, encoded)
		td := time.Since(t0)
		t.Logf(
			"%-15s: syms in=%9v syms out=%7v k=%5.2f%% te=%15v td=%15v",
			v, h(r.cnt), h(len(encoded)), float64(len(encoded))/float64(r.cnt)*100, te, td,
		)
		b, err := os.ReadFile(in)
		if err != nil {
			t.Fatal(err)
		}

		if !bytes.Equal(b, decoded) {
			t.Errorf("%v: len decoded=%v corrupted", in, h(len(decoded)))
			continue
		}

	}
}

func h(v interface{}) string {
	switch x := v.(type) {
	case int:
		return humanize.Comma(int64(x))
	case int32:
		return humanize.Comma(int64(x))
	case int64:
		return humanize.Comma(x)
	case uint32:
		return humanize.Comma(int64(x))
	case uint64:
		if x <= math.MaxInt64 {
			return humanize.Comma(int64(x))
		}
	}
	return fmt.Sprint(v)
}

type symbolReader interface {
	read() (uint32, error)
}

func testEncode(t testing.TB, firstMeta uint32, in symbolReader) (r []uint32) {
	e, err := NewEncoder(firstMeta, func(s uint32) { r = append(r, s) })
	if err != nil {
		t.Fatal(err)
	}

	// Sliding "left" window is not a good idea:

	// e.leftWin = 1<<21
	// === RUN   TestMemory0
	//     all_test.go:82: enwik7         : syms in=10,000,000 syms out=1,570,333 k=15.70% te=   3.066465102s td=   276.042471ms
	// --- PASS: TestMemory0 (3.35s)
	// PASS
	// ok  	modernc.org/ace	3.351s

	// e.leftWin = 1<<20
	// === RUN   TestMemory0
	//     all_test.go:82: enwik7         : syms in=10,000,000 syms out=4,081,212 k=40.81% te=   5.026103973s td=   153.038314ms
	// --- PASS: TestMemory0 (5.18s)
	// PASS
	// ok  	modernc.org/ace	5.187s
	for {
		s, err := in.read()
		if err != nil {
			if err == io.EOF {
				break
			}

			t.Fatal(err)
		}

		e.Encode(s)
	}
	e.Flush()
	return r
}

func testDecode(t testing.TB, firstMeta uint32, in []uint32) (r []byte) {
	d, err := NewDecoder(firstMeta, func(s uint32) { r = append(r, byte(s)) })
	if err != nil {
		t.Fatal(err)
	}

	for _, v := range in {
		d.Decode(v)
	}
	return r
}

func BenchmarkEncodeEnwik6(b *testing.B) {
	in := filepath.Join("testdata", "enwik6")
	f, err := os.Open(in)
	if err != nil {
		b.Fatalf("%v: %v", in, err)
	}

	defer f.Close()

	r := &reader{Reader: bufio.NewReader(f)}
	b.ReportAllocs()
	b.ResetTimer()
	b.SetBytes(1e6)
	for i := 0; i < b.N; i++ {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}

		r.Reader.Reset(f)
		testEncode(b, firstMeta, r)
	}
}

func BenchmarkEncodeZero6(b *testing.B) {
	in := filepath.Join("testdata", "zero6")
	f, err := os.Open(in)
	if err != nil {
		b.Fatalf("%v: %v", in, err)
	}

	defer f.Close()

	r := &reader{Reader: bufio.NewReader(f)}
	b.ReportAllocs()
	b.ResetTimer()
	b.SetBytes(1e6)
	for i := 0; i < b.N; i++ {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			b.Fatal(err)
		}

		r.Reader.Reset(f)
		testEncode(b, firstMeta, r)
	}
}

func BenchmarkDecodeEnwik6(b *testing.B) {
	in := filepath.Join("testdata", "enwik6")
	f, err := os.Open(in)
	if err != nil {
		b.Fatalf("%v: %v", in, err)
	}

	defer f.Close()

	enc := testEncode(b, firstMeta, &reader{Reader: bufio.NewReader(f)})

	b.ReportAllocs()
	b.ResetTimer()
	b.SetBytes(1e6)
	for i := 0; i < b.N; i++ {
		testDecode(b, firstMeta, enc)
	}
}

func BenchmarkDecodeZero6(b *testing.B) {
	in := filepath.Join("testdata", "zero6")
	f, err := os.Open(in)
	if err != nil {
		b.Fatalf("%v: %v", in, err)
	}

	defer f.Close()

	enc := testEncode(b, firstMeta, &reader{Reader: bufio.NewReader(f)})

	b.ReportAllocs()
	b.ResetTimer()
	b.SetBytes(1e6)
	for i := 0; i < b.N; i++ {
		testDecode(b, firstMeta, enc)
	}
}
