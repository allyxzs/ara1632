.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1632-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1632 demo
grafico:
	./bin/ara1632 grafico assets/grafico.svg
serve:
	./bin/ara1632 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1632 grafico /tmp/ara1632-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1632-grafico-check.svg
	./bin/ara1632 demo > /dev/null
	./bin/ara1632 log exemplo/exemplo.json > /dev/null
clean:
	rm -f bin/.ara1632-bin
