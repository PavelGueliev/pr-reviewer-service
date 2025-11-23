ifneq (,$(wildcard .env))
	include .env
	# экспортируем все ключи из .env в окружение make
	export $(shell sed -n 's/^\([A-Za-z_][A-Za-z0-9_]*\)=.*/\1/p' .env)
endif

MIGRATE = migrate -path ./migrations -database "$(DB_DSN)"

migrate-new:
	migrate create -ext sql -dir ./migrations ${NAME}

migrate:
	$(MIGRATE) up

migrate-down:
	$(MIGRATE) down

run:
	go run cmd/main.go

gen-teams:
	oapi-codegen -config openapi/.openapi -include-tags Teams -package teams openapi/openapi.yml > ./internal/web/teams/api.gen.go

gen-users:
	oapi-codegen -config openapi/.openapi -include-tags Users -package users openapi/openapi.yml > ./internal/web/users/api.gen.go

gen-pullRequests:
	oapi-codegen -config openapi/.openapi -include-tags PullRequests -package pullRequests openapi/openapi.yml > ./internal/web/pullRequests/api.gen.go

gen: gen-teams gen-users gen-pullRequests

lint:
	golangci-lint run --color=always