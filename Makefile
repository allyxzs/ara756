.PHONY: build test demo catalogo montar validar grafico serve assets check clean

build:
	go build -o bin/.ara756-bin .

test:
	go vet ./...
	go test ./... -count=1

demo:
	./bin/ara756 demo

catalogo:
	./bin/ara756 catalogo exemplo/catalogo.json

montar:
	./bin/ara756 montar GET '/produtos/{id}' id=7

validar:
	./bin/ara756 validar GET '/produtos/{id}' exemplo/resposta.json || test $$? -eq 2

grafico:
	./bin/ara756 grafico assets/grafico.svg

serve:
	./bin/ara756 serve

assets:
	python3 tools/make_assets.py

check: test
	./bin/ara756 grafico /tmp/ara756-grafico-check.svg
	diff assets/grafico.svg /tmp/ara756-grafico-check.svg
	./bin/ara756 demo > /dev/null

clean:
	rm -f bin/.ara756-bin
