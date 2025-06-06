package ace // import "modernc.org/ace/lib"

import (
	// "bufio"
	"bytes"
	"flag"
	// "io"
	"math/bits"
	"os"
	"path/filepath"
	"testing"
	// "time"
)

// const firstMeta = 256

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

// type reader struct {
// 	*bufio.Reader
// 	cnt int
// }

//	func (r *reader) read() (uint32, error) {
//		b, err := r.ReadByte()
//		if err == nil {
//			r.cnt++
//		}
//		return uint32(b), err
//	}
func Test(t *testing.T) {
	for _, v := range []string{
		"abcabdabcabd",
		// "bbpe",
		// "enwik3",
		// "enwik4",
		// "enwik5",
		// "enwik6",
		// "gettysburg",
		// "gettysburgx10",
		// "gettysburgx100",
		// "zero3",
		// "zero4",
		// "zero5",
		// "zero6",
	} {
		in := filepath.Join("..", "testdata", v)
		b, err := os.ReadFile(in)
		if err != nil {
			t.Fatalf("%v: %v", in, err)
		}

		// t0 := time.Now()
		encoded := testEncode(t, b)
		trc("|% x|", encoded)
		// te := time.Since(t0)
		// f.Close()
		// var maxUsed uint32
		// for _, v := range encoded {
		// 	maxUsed = max(uint32(v), maxUsed)
		// }
		// t0 = time.Now()
		// decoded := testDecode(t, firstMeta, encoded)
		// td := time.Since(t0)
		// t.Logf(
		// 	"%-15s: syms in=%9v syms out=%7v k=%5.2f%% te=%15v td=%15v",
		// 	v, r.cnt, len(encoded), float64(len(encoded))/float64(r.cnt)*100, te, td,
		// )
		// b, err := os.ReadFile(in)
		// if err != nil {
		// 	t.Fatal(err)
		// }

		// if !bytes.Equal(b, decoded) {
		// 	t.Errorf("%v: len decoded=%v corrupted", in, len(decoded))
		// 	continue
		// }

	}
}

// type symbolReader interface {
// 	read() (uint32, error)
// }

func testEncode(t testing.TB, in []byte) (r []byte) {
	dst := bytes.NewBuffer(nil)
	_, _, err := Compress(dst, bytes.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}

	return dst.Bytes()
}

// func testDecode(t testing.TB, firstMeta uint32, in []uint32) (r []byte) {
// 	d, err := NewDecoder(firstMeta, func(s uint32) { r = append(r, byte(s)) })
// 	if err != nil {
// 		t.Fatal(err)
// 	}
//
// 	for _, v := range in {
// 		d.Decode(v)
// 	}
// 	return r
// }
//
// func BenchmarkEncodeEnwik6(b *testing.B) {
// 	in := filepath.Join("testdata", "enwik6")
// 	f, err := os.Open(in)
// 	if err != nil {
// 		b.Fatalf("%v: %v", in, err)
// 	}
//
// 	defer f.Close()
//
// 	r := &reader{Reader: bufio.NewReader(f)}
// 	b.ReportAllocs()
// 	b.ResetTimer()
// 	b.SetBytes(1e6)
// 	for i := 0; i < b.N; i++ {
// 		if _, err := f.Seek(0, io.SeekStart); err != nil {
// 			b.Fatal(err)
// 		}
//
// 		r.Reader.Reset(f)
// 		testEncode(b, firstMeta, r)
// 	}
// }
//
// func BenchmarkEncodeZero6(b *testing.B) {
// 	in := filepath.Join("testdata", "zero6")
// 	f, err := os.Open(in)
// 	if err != nil {
// 		b.Fatalf("%v: %v", in, err)
// 	}
//
// 	defer f.Close()
//
// 	r := &reader{Reader: bufio.NewReader(f)}
// 	b.ReportAllocs()
// 	b.ResetTimer()
// 	b.SetBytes(1e6)
// 	for i := 0; i < b.N; i++ {
// 		if _, err := f.Seek(0, io.SeekStart); err != nil {
// 			b.Fatal(err)
// 		}
//
// 		r.Reader.Reset(f)
// 		testEncode(b, firstMeta, r)
// 	}
// }
//
// func BenchmarkDecodeEnwik6(b *testing.B) {
// 	in := filepath.Join("testdata", "enwik6")
// 	f, err := os.Open(in)
// 	if err != nil {
// 		b.Fatalf("%v: %v", in, err)
// 	}
//
// 	defer f.Close()
//
// 	enc := testEncode(b, firstMeta, &reader{Reader: bufio.NewReader(f)})
//
// 	b.ReportAllocs()
// 	b.ResetTimer()
// 	b.SetBytes(1e6)
// 	for i := 0; i < b.N; i++ {
// 		testDecode(b, firstMeta, enc)
// 	}
// }
//
// func BenchmarkDecodeZero6(b *testing.B) {
// 	in := filepath.Join("testdata", "zero6")
// 	f, err := os.Open(in)
// 	if err != nil {
// 		b.Fatalf("%v: %v", in, err)
// 	}
//
// 	defer f.Close()
//
// 	enc := testEncode(b, firstMeta, &reader{Reader: bufio.NewReader(f)})
//
// 	b.ReportAllocs()
// 	b.ResetTimer()
// 	b.SetBytes(1e6)
// 	for i := 0; i < b.N; i++ {
// 		testDecode(b, firstMeta, enc)
// 	}
// }

func encode0(n, M uint32) string {
	if n >= M {
		panic(todo("", n, M))
	}

	switch {
	case M == 0:
		panic(todo(""))
	case M == 1:
		return ""
	default:
		cutoff := M / 2 // cutoff >= 1
		switch {
		case n < cutoff:
			return "0" + encode0(n, cutoff)
		default:
			return "1" + encode0(n-cutoff, M-cutoff)
		}
	}
}

func decode0(s string, M uint32) (r uint32) {
	switch {
	case M == 0:
		panic(todo(""))
	case M == 1:
		if s != "" {
			panic(todo(""))
		}

		return 0
	default:
		cutoff := M / 2 // cutoff >= 1
		switch {
		case s[0] == '0':
			return decode0(s[1:], cutoff)
		default:
			return cutoff + decode0(s[1:], M-cutoff)
		}
	}
}

func TestEncode0(t *testing.T) {
	for M := uint32(1); M <= 256; M++ {
		//trc("")
		for n := uint32(0); n < M; n++ {
			enc := encode0(n, M)
			//trc("encode(n=%#08b, M=%2d)=%q", n, M, enc)
			dec := decode0(enc, M)
			if dec != n {
				t.Fatalf("n=%v M=%v enc=%q dev=%v", n, M, enc, dec)
			}
		}
	}
}

func encode1(n, M uint32) string {
	if n >= M {
		panic(todo("", n, M))
	}

	switch {
	case M == 0:
		panic(todo(""))
	case M == 1:
		return ""
	default:
		// cutoff := M / 2 // cutoff >= 1
		mbits := bits.Len32(M-1)
		cutoff := uint32(1)<<(mbits/2)
		switch {
		case n < cutoff:
			return "0" + encode1(n, cutoff)
		default:
			return "1" + encode1(n-cutoff, M-cutoff)
		}
	}
}

func decode1(s string, M uint32) (r uint32) {
	switch {
	case M == 0:
		panic(todo(""))
	case M == 1:
		if s != "" {
			panic(todo(""))
		}

		return 0
	default:
		// cutoff := M / 2 // cutoff >= 1
		mbits := bits.Len32(M-1)
		cutoff := uint32(1)<<(mbits/2)
		switch {
		case s[0] == '0':
			return decode1(s[1:], cutoff)
		default:
			return cutoff + decode1(s[1:], M-cutoff)
		}
	}
}

func TestEncode1(t *testing.T) {
	for M := uint32(1); M <= 256; M++ {
		//trc("")
		for n := uint32(0); n < M; n++ {
			enc := encode1(n, M)
			//trc("encode(n=%#08b, M=%2d)=%q", n, M, enc)
			dec := decode1(enc, M)
			if dec != n {
				t.Fatalf("n=%v M=%v enc=%q dev=%v", n, M, enc, dec)
			}
		}
	}
}
