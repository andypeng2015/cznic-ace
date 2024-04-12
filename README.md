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
        all_test.go:79: testdata/abcabdabcabd         : syms in=       12 syms out=      8 k=66.67% te=         7.54µs td=         2.17µs
        all_test.go:79: testdata/enwik3               : syms in=    1,000 syms out=    370 k=37.00% te=      559.809µs td=         67.4µs
        all_test.go:79: testdata/enwik4               : syms in=   10,000 syms out=  3,552 k=35.52% te=     5.922903ms td=      812.179µs
        all_test.go:79: testdata/enwik5               : syms in=  100,000 syms out= 25,913 k=25.91% te=    67.261135ms td=     5.925143ms
        all_test.go:79: testdata/enwik6               : syms in=1,000,000 syms out=195,100 k=19.51% te=   670.067755ms td=    90.508405ms
        all_test.go:79: testdata/gettysburg           : syms in=    1,463 syms out=    737 k=50.38% te=     1.310438ms td=       234.09µs
        all_test.go:79: testdata/gettysburgx10        : syms in=   14,630 syms out=  1,497 k=10.23% te=    10.602627ms td=      473.579µs
        all_test.go:79: testdata/gettysburgx100       : syms in=  146,300 syms out=  1,510 k= 1.03% te=    59.949765ms td=     2.503916ms
        all_test.go:79: testdata/zero3                : syms in=    1,000 syms out=     22 k= 2.20% te=      316.599µs td=         15.5µs
        all_test.go:79: testdata/zero4                : syms in=   10,000 syms out=     29 k= 0.29% te=     3.699476ms td=       121.07µs
        all_test.go:79: testdata/zero5                : syms in=  100,000 syms out=     36 k= 0.04% te=    38.300292ms td=     1.141558ms
        all_test.go:79: testdata/zero6                : syms in=1,000,000 syms out=     43 k= 0.00% te=   390.746988ms td=    10.888656ms
    --- PASS: TestMemory0 (1.36s)
    PASS
    ok  	modernc.org/ace	1.366s
    me@3900x:~/src/modernc.org/ace$

# Performance

    me@3900x:~/src/modernc.org/ace$ make benchmark
    goos: linux
    goarch: amd64
    pkg: modernc.org/ace
    cpu: AMD Ryzen 9 3900X 12-Core Processor            
    BenchmarkEncodeEnwik6-24    	       2	 638020656 ns/op	   1.57 MB/s	13116684 B/op	    7699 allocs/op
    BenchmarkDecodeEnwik6-24    	      13	  82602987 ns/op	  12.11 MB/s	23232729 B/op	   15247 allocs/op
    PASS
    ok  	modernc.org/ace	4.453s
    me@3900x:~/src/modernc.org/ace$
