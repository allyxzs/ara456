.PHONY: build test demo grafico serve assets check clean

build:
	go build -o bin/.ara456-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara456 demo

grafico:
	./bin/ara456 grafico assets/grafico.svg

serve:
	./bin/ara456 serve

assets:
	python3 tools/make_gifs.py

check: test
	./bin/ara456 grafico /tmp/ara456-grafico-check.svg
	diff assets/grafico.svg /tmp/ara456-grafico-check.svg
	./bin/ara456 demo > /dev/null

clean:
	rm -f bin/.ara456-bin
