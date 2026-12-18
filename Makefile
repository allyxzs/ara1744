.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1744-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1744 demo
grafico:
	./bin/ara1744 grafico assets/grafico.svg
serve:
	./bin/ara1744 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1744 grafico /tmp/ara1744-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1744-grafico-check.svg
	./bin/ara1744 demo > /dev/null
	./bin/ara1744 plan exemplo/expedition.json > /dev/null
clean:
	rm -f bin/.ara1744-bin
