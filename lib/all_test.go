package ace // import "modernc.org/ace/lib"

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var testFiles = []string{
	"abcabdabcabd",
	"example_goabi0.ssa",
	"bbpe",
	"logo.png",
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
}

func TestMain(m *testing.M) {
	flag.Parse()
	os.Exit(m.Run())
}

func Test(t *testing.T) {
	for _, v := range testFiles {
		in := filepath.Join("..", "testdata", v)
		b, err := os.ReadFile(in)
		if err != nil {
			t.Fatalf("%v: %v", in, err)
		}

		encoded := testEncode(t, b)
		decoded := testDecode(t, firstMeta, bytes.NewReader(encoded))
		k := float64(len(encoded)) / float64(len(b))
		t.Logf(
			"%-18s bytes in=%10v bytes out=%9v k=%5.2f%% bits/byte=%5.2f",
			v, len(b), len(encoded), 100*k, 8*k,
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

func BenchmarkEncode(b *testing.B) {
	discard := io.Discard
	for _, v := range testFiles {
		in, err := os.ReadFile(filepath.Join("..", "testdata", v))
		if err != nil {
			b.Fatalf("%v: %v", in, err)
		}
		b.Run(v, func(b *testing.B) {
			b.SetBytes(int64(len(in)))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				r := bytes.NewBuffer(in)
				if _, _, err := Compress(discard, r); err != nil {
					b.Fatal(err)
				}

			}
		})
	}
}

func BenchmarkDecode(b *testing.B) {
	discard := io.Discard
	for _, v := range testFiles {
		in, err := os.ReadFile(filepath.Join("..", "testdata", v))
		if err != nil {
			b.Fatalf("%v: %v", in, err)
		}

		w := bytes.NewBuffer(nil)
		if _, _, err := Compress(w, bytes.NewBuffer(in)); err != nil {
			b.Fatal(err)
		}
		b.Run(v, func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(in)))
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, _, err := Decompress(discard, bytes.NewBuffer(w.Bytes())); err != nil {
					b.Fatal(err)
				}

			}
		})
	}
}

func Example_shortText() {
	const src = "abcabdabcabd"
	fmt.Printf("src          |% x| bytes=%2v\n", src, len(src))

	compressed := bytes.NewBuffer(nil)
	_, nbits, err := Compress(compressed, strings.NewReader(src))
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
