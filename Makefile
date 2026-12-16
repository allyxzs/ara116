.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara116-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara116 demo

grafico:
	./bin/ara116 grafico assets/grafico.svg

serve:
	./bin/ara116 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara116 grafico /tmp/ara116-grafico-check.svg
	diff assets/grafico.svg /tmp/ara116-grafico-check.svg
	./bin/ara116 demo > /dev/null
	./bin/ara116 avaliar exemplo/avaliacao-exemplo.json > /dev/null

clean:
	rm -f bin/.ara116-bin
