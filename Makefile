.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1176-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1176 demo
grafico:
	./bin/ara1176 grafico assets/grafico.svg
serve:
	./bin/ara1176 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1176 grafico /tmp/ara1176-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1176-grafico-check.svg
	./bin/ara1176 demo > /dev/null
	./bin/ara1176 guide exemplo/pedidos.json > /dev/null
clean:
	rm -f bin/.ara1176-bin
