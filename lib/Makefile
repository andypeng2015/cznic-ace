.PHONY:	all clean edit editor test benchmark

all:

benchmark:
	go test -timeout 24h -run @ -bench .

clean:
	rm -f log-* cpu.test mem.test *.out
	go clean

edit:
	@touch log
	@if [ -f "Session.vim" ]; then gvim -S & else gvim -p Makefile *.go & fi

editor:
	gofmt -l -s -w *.go
	go test -run Test$
	go install -v
	staticcheck

test:
	go test -v -timeout 24h
