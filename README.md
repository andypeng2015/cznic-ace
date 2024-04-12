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
        all_test.go:79: abcabdabcabd   : syms in=       12 syms out=      8 k=66.67% te=         5.23µs td=         1.81µs
        all_test.go:79: enwik3         : syms in=    1,000 syms out=    370 k=37.00% te=       583.97µs td=        39.13µs
        all_test.go:79: enwik4         : syms in=   10,000 syms out=  3,552 k=35.52% te=     6.007273ms td=      416.999µs
        all_test.go:79: enwik5         : syms in=  100,000 syms out= 25,913 k=25.91% te=    59.009477ms td=     3.375836ms
        all_test.go:79: enwik6         : syms in=1,000,000 syms out=195,100 k=19.51% te=   617.892011ms td=    42.409767ms
        all_test.go:79: gettysburg     : syms in=    1,463 syms out=    737 k=50.38% te=     1.828538ms td=      434.869µs
        all_test.go:79: gettysburgx10  : syms in=   14,630 syms out=  1,497 k=10.23% te=    17.984327ms td=       479.47µs
        all_test.go:79: gettysburgx100 : syms in=  146,300 syms out=  1,510 k= 1.03% te=    75.125338ms td=     1.015608ms
        all_test.go:79: zero3          : syms in=    1,000 syms out=     22 k= 2.20% te=       293.34µs td=         8.44µs
        all_test.go:79: zero4          : syms in=   10,000 syms out=     29 k= 0.29% te=     3.578306ms td=        54.54µs
        all_test.go:79: zero5          : syms in=  100,000 syms out=     36 k= 0.04% te=    36.834274ms td=      505.109µs
        all_test.go:79: zero6          : syms in=1,000,000 syms out=     43 k= 0.00% te=   352.439521ms td=     9.489138ms
    --- PASS: TestMemory0 (1.23s)
    PASS
    ok  	modernc.org/ace	1.233s
    me@3900x:~/src/modernc.org/ace$

# Performance

    me@3900x:~/src/modernc.org/ace$ make benchmark
    goos: linux
    goarch: amd64
    pkg: modernc.org/ace
    cpu: AMD Ryzen 9 3900X 12-Core Processor            
    BenchmarkEncodeEnwik6-24    	       2	 608996242 ns/op	   1.64 MB/s	13121316 B/op	    7729 allocs/op
    BenchmarkDecodeEnwik6-24    	      27	  52842235 ns/op	  18.92 MB/s	15878911 B/op	    7556 allocs/op
    PASS
    ok  	modernc.org/ace	4.669s
    me@3900x:~/src/modernc.org/ace$
