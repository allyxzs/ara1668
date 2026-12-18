.PHONY: build test demo grafico serve assets check clean
build:
	./bin/ara1668 --version
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1668 demo
grafico:
	./bin/ara1668 grafico assets/grafico.svg
serve:
	./bin/ara1668 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1668 grafico .grafico-check.svg
	diff assets/grafico.svg .grafico-check.svg
	rm -f .grafico-check.svg
	./bin/ara1668 demo > /dev/null
	./bin/ara1668 analyze exemplo/items.json > /dev/null
clean:
	rm -f bin/.ara1668-bin
