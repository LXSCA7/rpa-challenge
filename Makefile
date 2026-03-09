.PHONY: up down extract-certs run solve clean

up:
	docker compose up -d

down:
	docker compose down

extract-certs:
	@echo "Extraindo certificados do container..."
	docker cp rpa-challenge:/app/certs/client.pfx .
	docker cp rpa-challenge:/app/certs/ca.crt .
	@echo "Certificados extraidos com sucesso!"

run:
	go run ./cmd/bot

solve: up
	@echo "Aguardando o servidor subir e gerar os certificados..."
	@sleep 3
	$(MAKE) extract-certs
	@echo "Iniciando o solver..."
	go run ./cmd/bot

clean: down
	@echo "Limpando os rastros..."
	rm -f client.pfx ca.crt