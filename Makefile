.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara533-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara533 demo

grafico:
	./bin/ara533 grafico assets/grafico.svg

serve:
	./bin/ara533 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara533 grafico /tmp/ara533-grafico-check.svg
	diff assets/grafico.svg /tmp/ara533-grafico-check.svg
	./bin/ara533 demo > /dev/null

clean:
	rm -f bin/.ara533-bin
