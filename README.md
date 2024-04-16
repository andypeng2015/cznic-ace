# ace

Abstract Compression Engine provides special-purpose lossless entropy 
encoding/decoding.

The algorithm used is a simplified variation of
[Re-Pair](https://en.wikipedia.org/wiki/Re-Pair), a grammar-based compression
algorithm.

No wire/transport format is provided, hence the "abstract" part of the name.

The engine is not practical for huge files as it consumes several bytes per
every sequence symbol.

# Compression ratios

    me@3900x:~/src/modernc.org/ace$ make test
    === RUN   TestMemory0
        all_test.go:79: abcabdabcabd   : syms in=       12 syms out=      8 k=66.67% te=        99.52µs td=         1.74µs
        all_test.go:79: enwik3         : syms in=    1,000 syms out=    370 k=37.00% te=       362.82µs td=        39.53µs
        all_test.go:79: enwik4         : syms in=   10,000 syms out=  3,552 k=35.52% te=     2.772556ms td=       524.89µs
        all_test.go:79: enwik5         : syms in=  100,000 syms out= 25,913 k=25.91% te=    21.323036ms td=     3.552717ms
        all_test.go:79: enwik6         : syms in=1,000,000 syms out=195,100 k=19.51% te=   236.550579ms td=    41.228865ms
        all_test.go:79: gettysburg     : syms in=    1,463 syms out=    737 k=50.38% te=     1.151639ms td=      376.229µs
        all_test.go:79: gettysburgx10  : syms in=   14,630 syms out=  1,497 k=10.23% te=     1.807238ms td=       237.38µs
        all_test.go:79: gettysburgx100 : syms in=  146,300 syms out=  1,510 k= 1.03% te=      8.84419ms td=     1.095589ms
        all_test.go:79: zero3          : syms in=    1,000 syms out=     22 k= 2.20% te=        76.93µs td=         8.69µs
        all_test.go:79: zero4          : syms in=   10,000 syms out=     29 k= 0.29% te=      501.839µs td=        58.97µs
        all_test.go:79: zero5          : syms in=  100,000 syms out=     36 k= 0.04% te=     4.420696ms td=      629.829µs
        all_test.go:79: zero6          : syms in=1,000,000 syms out=     43 k= 0.00% te=    44.788351ms td=     9.813239ms
    --- PASS: TestMemory0 (0.38s)
    PASS
    ok  	modernc.org/ace	0.384s
    me@3900x:~/src/modernc.org/ace$

# Performance

    me@3900x:~/src/modernc.org/ace$ make benchmark
    goos: linux
    goarch: amd64
    pkg: modernc.org/ace
    cpu: AMD Ryzen 9 3900X 12-Core Processor            
    BenchmarkEncodeEnwik6-24        6 239583291 ns/op       4.17 MB/s   13106716 B/op  7607 allocs/op
    BenchmarkDecodeEnwik6-24       25  52549028 ns/op      19.03 MB/s   15880385 B/op  7573 allocs/op
    PASS
    ok  	modernc.org/ace	3.670s
    me@3900x:~/src/modernc.org/ace$
