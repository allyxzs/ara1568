.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1568-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1568 demo
grafico:
	./bin/ara1568 grafico assets/grafico.svg
serve:
	./bin/ara1568 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1568 grafico /tmp/ara1568-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1568-grafico-check.svg
	./bin/ara1568 demo > /dev/null
	./bin/ara1568 review exemplo/works.json > /dev/null
clean:
	rm -f bin/.ara1568-bin
