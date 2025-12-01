# ----------------------------------------------------------MIGRATIONS----------------------------------------------------------------------------

migrate:
	bash deployments/scripts/migration.sh

migrateup:
	migrate -path deployments/migrations/up -database "postgres://postgres:password@localhost:5432/socialhook?sslmode=disable" up

migratedown:
	migrate -path deployments/migrations/down -database "postgres://postgres:password@localhost:5432/socialhook?sslmode=disable" down

# ----------------------------------------------------------RUN SERVICES SCRIPT-------------------------------------------------------------------

run-core:
	cd ./services/core/app && wire
	cd ./services/core/app/ && go run .

run-auth:
	cd ./services/auth/app && wire
	cd ./services/auth/app/ && go run .

# ----------------------------------------------------------GENERATE PROTOC FILE------------------------------------------------------------------

protoc:
	protoc -Iinternal/rpc/auth --go_out=./internal/rpc/auth --go_opt=module=/auth --go-grpc_out=./internal/rpc/auth  --go-grpc_opt=module=/auth internal/rpc/auth/auth.proto