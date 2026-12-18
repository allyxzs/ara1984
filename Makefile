.PHONY: build test demo grafico serve assets check clean
build:
	go build -o bin/.ara1984-bin .
test:
	go vet ./...
	go test ./... -count=1
demo:
	./bin/ara1984 demo
grafico:
	./bin/ara1984 grafico assets/grafico.svg
serve:
	./bin/ara1984 serve
assets:
	python3 tools/make_assets.py
check: test
	./bin/ara1984 grafico /tmp/ara1984-grafico-check.svg
	diff assets/grafico.svg /tmp/ara1984-grafico-check.svg
	./bin/ara1984 demo > /dev/null
	./bin/ara1984 plan exemplo/plan.json > /dev/null
clean:
	rm -f bin/.ara1984-bin
