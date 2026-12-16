.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara170-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara170 demo

grafico:
	./bin/ara170 grafico assets/grafico.svg

serve:
	./bin/ara170 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara170 grafico /tmp/ara170-grafico-check.svg
	diff assets/grafico.svg /tmp/ara170-grafico-check.svg
	./bin/ara170 demo > /dev/null
	./bin/ara170 avaliar exemplo/plano-exemplo.json > /dev/null

clean:
	rm -f bin/.ara170-bin
