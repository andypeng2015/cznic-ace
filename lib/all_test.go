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
	"time"
)

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

func Test(t *testing.T) {
	for _, v := range []string{
		"abcabdabcabd",
		"example_goabi0.ssa",
		"bbpe",
		"enwik3",
		"enwik4",
		"enwik5",
		"enwik6",
		"enwik7",
		"enwik8",
		"gettysburg",
		"gettysburgx10",
		"gettysburgx100",
		"zero3",
		"zero4",
		"zero5",
		"zero6",
	} {
		in := filepath.Join("..", "testdata", v)
		b, err := os.ReadFile(in)
		if err != nil {
			t.Fatalf("%v: %v", in, err)
		}

		t0 := time.Now()
		encoded := testEncode(t, b)
		_ = encoded
		// trc("|% x|", encoded)
		te := time.Since(t0)
		trc("", v, len(encoded), te)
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

// === RUN   Test                                                   // === RUN   Test
// all_test.go:79:testEncode: TRC nr=12B nw=49b=7B                  // all_test.go:117:testEncode: TRC nr=12B nw=49b=7B
// all_test.go:79:testEncode: TRC nr=1521B nw=7087b=886B            // all_test.go:117:testEncode: TRC nr=1521B nw=7030b=879B
// all_test.go:79:testEncode: TRC nr=1000B nw=3072b=384B            // all_test.go:117:testEncode: TRC nr=1000B nw=3100b=388B
// all_test.go:79:testEncode: TRC nr=10000B nw=37414b=4677B         // all_test.go:117:testEncode: TRC nr=10000B nw=37585b=4699B
// all_test.go:79:testEncode: TRC nr=100000B nw=356474b=44560B      // all_test.go:117:testEncode: TRC nr=100000B nw=354891b=44362B
// all_test.go:79:testEncode: TRC nr=1000000B nw=3276993b=409625B   // all_test.go:117:testEncode: TRC nr=1000000B nw=3257757b=407220B
// all_test.go:79:testEncode: TRC nr=1463B nw=6661b=833B            // all_test.go:117:testEncode: TRC nr=10000000B nw=31189930b=3898742B
// all_test.go:79:testEncode: TRC nr=14630B nw=15130b=1892B         // all_test.go:117:testEncode: TRC nr=100000000B nw=287675802b=35959476B
// all_test.go:79:testEncode: TRC nr=146300B nw=15282b=1911B        // all_test.go:117:testEncode: TRC nr=1463B nw=6618b=828B
// all_test.go:79:testEncode: TRC nr=1000B nw=103b=13B              // all_test.go:117:testEncode: TRC nr=14630B nw=15199b=1900B
// all_test.go:79:testEncode: TRC nr=10000B nw=141b=18B             // all_test.go:117:testEncode: TRC nr=146300B nw=15355b=1920B
// all_test.go:79:testEncode: TRC nr=100000B nw=186b=24B            // all_test.go:117:testEncode: TRC nr=1000B nw=102b=13B
// all_test.go:79:testEncode: TRC nr=1000000B nw=230b=29B           // all_test.go:117:testEncode: TRC nr=10000B nw=147b=19B
// --- PASS: Test (0.53s)                                           // all_test.go:117:testEncode: TRC nr=100000B nw=190b=24B
// PASS                                                             // all_test.go:117:testEncode: TRC nr=1000000B nw=238b=30B
// ok  	modernc.org/ace/lib	0.533s                              // --- PASS: Test (41.52s)
// PASS
// === RUN   Test                                                   // ok  	modernc.org/ace/lib	41.524s
// all_test.go:97:testEncode: TRC nr=12B nw=50b=7B
// all_test.go:97:testEncode: TRC nr=1521B nw=10151b=1269B
// all_test.go:97:testEncode: TRC nr=1000B nw=4618b=578B
// all_test.go:97:testEncode: TRC nr=10000B nw=107212b=13402B
// all_test.go:97:testEncode: TRC nr=100000B nw=1780716b=222590B
// all_test.go:97:testEncode: TRC nr=1000000B nw=36384575b=4548072B
// all_test.go:97:testEncode: TRC nr=1463B nw=9828b=1229B
// all_test.go:97:testEncode: TRC nr=14630B nw=37002b=4626B
// all_test.go:97:testEncode: TRC nr=146300B nw=37989b=4749B
// all_test.go:97:testEncode: TRC nr=1000B nw=117b=15B
// all_test.go:97:testEncode: TRC nr=10000B nw=177b=23B
// all_test.go:97:testEncode: TRC nr=100000B nw=243b=31B
// all_test.go:97:testEncode: TRC nr=1000000B nw=322b=41B
// --- PASS: Test (1.01s)
// PASS
// ok  	modernc.org/ace/lib	1.013s

// === RUN   Test
// all_test.go:117:testEncode: TRC nr=12B nw=49b=7B
// all_test.go:117:testEncode: TRC nr=1521B nw=7030b=879B
// all_test.go:117:testEncode: TRC nr=1000B nw=3100b=388B
// all_test.go:117:testEncode: TRC nr=10000B nw=37585b=4699B
// all_test.go:117:testEncode: TRC nr=100000B nw=354891b=44362B
// all_test.go:117:testEncode: TRC nr=1000000B nw=3257757b=407220B
// all_test.go:117:testEncode: TRC nr=10000000B nw=31189930b=3898742B
// all_test.go:117:testEncode: TRC nr=100000000B nw=287675802b=35959476B
// all_test.go:117:testEncode: TRC nr=1463B nw=6618b=828B
// all_test.go:117:testEncode: TRC nr=14630B nw=15199b=1900B
// all_test.go:117:testEncode: TRC nr=146300B nw=15355b=1920B
// all_test.go:117:testEncode: TRC nr=1000B nw=102b=13B
// all_test.go:117:testEncode: TRC nr=10000B nw=147b=19B
// all_test.go:117:testEncode: TRC nr=100000B nw=190b=24B
// all_test.go:117:testEncode: TRC nr=1000000B nw=238b=30B
// --- PASS: Test (41.52s)
// PASS
// ok  	modernc.org/ace/lib	41.524s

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

//	=== RUN   TestEncode0
//	all_test.go:239:TestEncode0: TRC
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 1)=""
//	all_test.go:239:TestEncode0: TRC
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 2)="0"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 2)="1"
//	all_test.go:239:TestEncode0: TRC 1
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 3)="0"		00 01	0
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 3)="10"	10	10*	C=1
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 3)="11"	11	11
//	all_test.go:239:TestEncode0: TRC 2
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 4)="00"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 4)="01"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 4)="10"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 4)="11"
//	all_test.go:239:TestEncode0: TRC 2
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 5)="00"	000 001	00
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 5)="01"	010 011	01
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 5)="10"	100 101	10
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 5)="110"	110	110*	C=3
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M= 5)="111"	111	111
//	all_test.go:239:TestEncode0: TRC 3
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 6)="00"	000 001	00
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 6)="010"	010 011	01
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 6)="011"	100	100*	C=2
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 6)="10"	101	101
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M= 6)="110"	110	110
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000101, M= 6)="111"	111	111
//	all_test.go:239:TestEncode0: TRC 3
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 7)="00"	000 001	00
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 7)="010"	010	010*	C=1
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 7)="011"	011	011
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 7)="100"	100	100
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M= 7)="101"	101	101
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000101, M= 7)="110"	110	110
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000110, M= 7)="111"	111	111
//	all_test.go:239:TestEncode0: TRC 4
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 8)="000"			C=0
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 8)="001"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 8)="010"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 8)="011"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M= 8)="100"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000101, M= 8)="101"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000110, M= 8)="110"
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000111, M= 8)="111"
//	all_test.go:239:TestEncode0: TRC 4
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M= 9)="000"	0000 0001	000
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M= 9)="001"	0010 0011	001
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M= 9)="010"	0100 0101	010
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M= 9)="011"	0110 0111	011
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M= 9)="100"	1000 1001	100
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000101, M= 9)="101"	1010 1011	101
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000110, M= 9)="110"	1100 1101	110
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000111, M= 9)="1110"	1110		1110* C=7
//	all_test.go:242:TestEncode0: TRC encode(n=0b00001000, M= 9)="1111"	1111		1111
//	all_test.go:239:TestEncode0: TRC 5
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000000, M=10)="000"	0000 0001	000
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000001, M=10)="001"	0010 0011	001
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000010, M=10)="010"	0100 0101	010
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000011, M=10)="0110"	0110 0111	011
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000100, M=10)="0111"	1000 1001	100
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000101, M=10)="100"	1010 1011	101
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000110, M=10)="101"	1100		1100* C=6
//	all_test.go:242:TestEncode0: TRC encode(n=0b00000111, M=10)="110"	1101		1101
//	all_test.go:242:TestEncode0: TRC encode(n=0b00001000, M=10)="1110"	1110		1110
//	all_test.go:242:TestEncode0: TRC encode(n=0b00001001, M=10)="1111"	1111		1111
//	...
//	all_test.go:306:TestEncode0: TRC
//	all_test.go:309:TestEncode0: TRC encode(n=0b00000000, M=256)="00000000"

func TestEncode0(t *testing.T) {
	for M := uint32(1); M <= 256; M++ {
		// trc("")
		for n := uint32(0); n < M; n++ {
			enc := encode0(n, M)
			// trc("encode(n=%#08b, M=%2d)=%q", n, M, enc)
			dec := decode0(enc, M)
			if dec != n {
				t.Fatalf("n=%v M=%v enc=%q dev=%v", n, M, enc, dec)
			}
		}
	}
}

func encode1(n, M uint32) (r string) {
	if n >= M {
		panic(todo("", n, M))
	}

	switch {
	case M == 0:
		panic(todo(""))
	case M == 1:
		return ""
	default:
		nbits := bits.Len32(M - 1)
		cutoff := uint32(1)<<nbits - M
		switch {
		case n < cutoff:
			nbits--
		default:
			n += cutoff
		}
		for m := uint32(1) << (nbits - 1); m != 0; m >>= 1 {
			switch {
			case n&m != 0:
				r += "1"
			default:
				r += "0"
			}
		}
		return r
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
		bits := bits.Len32(M - 1)
		cutoff := uint32(1)<<bits - M
		for bits--; bits != 0; bits-- {
			r <<= 1
			switch {
			case s[0] == '1':
				r++
			}
			s = s[1:]
		}
		if r >= cutoff {
			r <<= 1
			if s[0] == '1' {
				r++
			}
			r -= cutoff
		}
		return r
	}
}

// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 1)=""
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 2)="0"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 2)="1"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 3)="0"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 3)="10"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 3)="11"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 4)="00"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 4)="01"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 4)="10"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 4)="11"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 5)="00"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 5)="01"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 5)="10"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 5)="110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M= 5)="111"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 6)="00"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 6)="01"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 6)="100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 6)="101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M= 6)="110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000101, M= 6)="111"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 7)="00"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 7)="010"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 7)="011"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 7)="100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M= 7)="101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000101, M= 7)="110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000110, M= 7)="111"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 8)="000"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 8)="001"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 8)="010"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 8)="011"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M= 8)="100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000101, M= 8)="101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000110, M= 8)="110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000111, M= 8)="111"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M= 9)="000"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M= 9)="001"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M= 9)="010"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M= 9)="011"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M= 9)="100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000101, M= 9)="101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000110, M= 9)="110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000111, M= 9)="1110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00001000, M= 9)="1111"
// all_test.go:474:TestEncode1: TRC
// all_test.go:477:TestEncode1: TRC encode(n=0b00000000, M=10)="000"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000001, M=10)="001"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000010, M=10)="010"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000011, M=10)="011"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000100, M=10)="100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000101, M=10)="101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000110, M=10)="1100"
// all_test.go:477:TestEncode1: TRC encode(n=0b00000111, M=10)="1101"
// all_test.go:477:TestEncode1: TRC encode(n=0b00001000, M=10)="1110"
// all_test.go:477:TestEncode1: TRC encode(n=0b00001001, M=10)="1111"

func TestEncode1(t *testing.T) {
	for M := uint32(1); M <= 256; M++ {
		// trc("")
		for n := uint32(0); n < M; n++ {
			enc := encode1(n, M)
			// trc("encode(n=%#08b, M=%2d)=%q", n, M, enc)
			dec := decode1(enc, M)
			if dec != n {
				t.Fatalf("n=%v M=%v enc=%q dec=%v", n, M, enc, dec)
			}
		}
	}
}
