package ace // import "modernc.org/ace/lib"

import (
	// "bufio"
	"bytes"
	"flag"
	"fmt"
	"io"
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
		// "enwik7",
		// "enwik8",
		// "enwik9",
		"gettysburg",
		"gettysburgx10",
		"gettysburgx100",
		"zero3",
		"zero4",
		"zero5",
		"zero6",
		// "zero7",
		// "zero8",
		// "zero9",
	} {
		in := filepath.Join("..", "testdata", v)
		b, err := os.ReadFile(in)
		if err != nil {
			t.Fatalf("%v: %v", in, err)
		}

		// trc("|% x|", b)
		t0 := time.Now()
		encoded := testEncode(t, b)
		te := time.Since(t0)
		// trc("|% x|", encoded)
		// trc("%v %v %v %6.3f", v, len(encoded), te, float64(len(b))/te.Seconds()/1e6)
		// var maxUsed uint32
		// for _, v := range encoded {
		// 	maxUsed = max(uint32(v), maxUsed)
		// }
		t0 = time.Now()
		decoded := testDecode(t, firstMeta, bytes.NewReader(encoded))
		// trc("|% x|", decoded)
		td := time.Since(t0)
		t.Logf(
			"%-18s syms in=%10v syms out=%9v k=%5.2f%% te=%15v td=%15v",
			v, len(b), len(encoded), float64(len(encoded))/float64(len(b))*100, te, td,
		)
		if !bytes.Equal(b, decoded) {
			t.Errorf("%v: len decoded=%v corrupted", in, len(decoded))
			continue
		}

	}
}

func testEncode(t testing.TB, in []byte) (r []byte) {
	dst := bytes.NewBuffer(nil)
	_, _, err := Compress(dst, bytes.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}

	// trc("r=%#0x w=%#0x", rBytes, wBits)
	return dst.Bytes()
}

func testDecode(t testing.TB, firstMeta uint32, in io.Reader) (r []byte) {
	var out bytes.Buffer
	_, _, err := Decompress(&out, in)
	if err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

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

func Example_shortText() {
	const src = "abcabdabcabd"
	fmt.Printf("src          |% x| bytes=%2v\n", src, len(src))

	compressed := bytes.NewBuffer(nil)
	_, nbits, err := Compress(compressed, bytes.NewReader([]byte(src)))
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("compressed   |% -35x| bits=%2v\n", compressed, nbits)

	decompressed := bytes.NewBuffer(nil)
	_, nbytes, err := Decompress(decompressed, compressed)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("decompressed |% x| bytes=%2v\n", decompressed, nbytes)
	// Output:
	// src          |61 62 63 61 62 64 61 62 63 61 62 64| bytes=12
	// compressed   |61 62 63 99 26 32                  | bits=48
	// decompressed |61 62 63 61 62 64 61 62 63 61 62 64| bytes=12
}
