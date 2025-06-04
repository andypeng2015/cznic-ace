.PHONY:	all clean edit editor test benchmark benchstat

all:

benchmark:
	go test -run @ -bench .

benchstat:
	go test -run @ -bench=. -count=10

clean:
	rm -f log-* cpu.test mem.test *.out
	go clean

edit:
	@touch log
	@if [ -f "Session.vim" ]; then gvim -S & else gvim -p Makefile go.mod builder.json all_test.go ace.go & fi

editor:
	gofmt -l -s -w *.go
	go test
	go install -v
	staticcheck

test:
	go test -v -timeout 24h
