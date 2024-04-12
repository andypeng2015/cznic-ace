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
     go test -v -timeout 24h 2>&1 | tee log-test
     === RUN   TestMemory0
         all_test.go:79: testdata/abcabdabcabd         : syms in=       12 syms out=      8 k=66.67% te=         5.94µs td=         1.07µs
         all_test.go:79: testdata/enwik3               : syms in=    1,000 syms out=    370 k=37.00% te=      627.539µs td=        69.09µs
         all_test.go:79: testdata/enwik4               : syms in=   10,000 syms out=  3,552 k=35.52% te=     6.426816ms td=       828.59µs
         all_test.go:79: testdata/enwik5               : syms in=  100,000 syms out= 25,913 k=25.91% te=    65.283456ms td=     7.514765ms
         all_test.go:79: testdata/enwik6               : syms in=1,000,000 syms out=195,100 k=19.51% te=   671.322969ms td=    58.679922ms
         all_test.go:79: testdata/gettysburg           : syms in=    1,463 syms out=    737 k=50.38% te=      976.649µs td=       122.04µs
         all_test.go:79: testdata/gettysburgx10        : syms in=   14,630 syms out=  1,497 k=10.23% te=     8.527563ms td=      479.639µs
         all_test.go:79: testdata/gettysburgx100       : syms in=  146,300 syms out=  1,510 k= 1.03% te=     61.97048ms td=     2.626109ms
         all_test.go:79: testdata/zero3                : syms in=    1,000 syms out=     22 k= 2.20% te=       318.01µs td=        15.38µs
         all_test.go:79: testdata/zero4                : syms in=   10,000 syms out=     29 k= 0.29% te=     3.825127ms td=       121.97µs
         all_test.go:79: testdata/zero5                : syms in=  100,000 syms out=     36 k= 0.04% te=    39.317265ms td=     1.194419ms
         all_test.go:79: testdata/zero6                : syms in=1,000,000 syms out=     43 k= 0.00% te=    380.11824ms td=    16.316097ms
     --- PASS: TestMemory0 (1.33s)
     PASS
     ok      modernc.org/ace 1.331s
     me@3900x:~/src/modernc.org/ace$

# Performance

     me@3900x:~/src/modernc.org/ace$ make benchmark
     go test -run @ -bench .
     goos: linux
     goarch: amd64
     pkg: modernc.org/ace
     cpu: AMD Ryzen 9 3900X 12-Core Processor
     BenchmarkEncodeEnwik6-24        2       798291380 ns/op         1.25 MB/s      22107988 B/op   15272 allocs/op
     BenchmarkDecodeEnwik6-24       15        89367966 ns/op        11.19 MB/s      23235258 B/op   15266 allocs/op
     PASS
     ok      modernc.org/ace 5.432s
     me@3900x:~/src/modernc.org/ace$
