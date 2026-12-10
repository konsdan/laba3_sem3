MODULE        := ds
BENCH_DIR     := ./benchmarks
TEST_DIR      := ./tests
COVER_FILE    := coverage.out
COVER_HTML    := coverage.html
BENCH_OLD     := bench_old.txt
BENCH_NEW     := bench_new.txt
CPU_PROF      := cpu.out
MEM_PROF      := mem.out

# Параметры бенчмарков (можно переопределить из командной строки):
#   make bench BENCHTIME=2s BENCH=HashSet
BENCH         ?= .
BENCHTIME     ?= 1s
BENCHCOUNT    ?= 1
BENCHMEM      ?= -benchmem
BENCHFLAGS    ?= $(BENCHMEM) -benchtime=$(BENCHTIME) -count=$(BENCHCOUNT)

.PHONY: test cover clean

test:
# go test автоматически вызывает линтер go vet
	go test -vet=all ./... -v

cover:
	go test ./... -coverpkg=./... -coverprofile=coverage.out -covermode=atomic
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

clean:
	rm -f coverage.out coverage.html

.PHONY: bench
bench: ## Запустить все бенчмарки (по умолчанию)
	go test $(BENCH_DIR) -run='^$$' -bench=$(BENCH) $(BENCHFLAGS)