.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara932-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara932 demo

grafico:
	./bin/ara932 grafico assets/grafico.svg

serve:
	./bin/ara932 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara932 grafico /tmp/ara932-grafico-check.svg
	diff assets/grafico.svg /tmp/ara932-grafico-check.svg
	./bin/ara932 demo > /dev/null
	./bin/ara932 simular exemplo/cenario.json > /dev/null

clean:
	rm -f bin/.ara932-bin
