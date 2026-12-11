# CloudBin

![CloudBin architecture](docs/assets/architecture.svg)

## Run with Docker

```sh
# Start all services (PostgreSQL, Redis, Mailpit, migrations, storage nodes, auth, object API, gateway)
docker compose up --build -d

# Start with seeded demo/admin accounts
docker compose --profile seed up --build -d

# Check container status
docker compose ps -a

# Stop services (keep volumes)
docker compose --profile seed down

# Stop services and delete volumes
docker compose --profile seed down -v --remove-orphans
```

## Run in Terminal

Requires local PostgreSQL (`auth_db` and `object_db`) and Redis (`localhost:6379`).

```sh
# 1. Run database migrations (and optional auth seed)
(cd migrations && go run . -migrate=up -target=auth)
(cd migrations && go run . -migrate=up -target=object)
(cd migrations && go run . -seed -target=auth)

# 2. Start the 3 storage nodes (in separate terminals)
(cd storage-node && STORAGE_NODE_ID=node-1 STORAGE_PORT=8083 STORAGE_ROOT=./data/node-1 go run ./cmd)
(cd storage-node && STORAGE_NODE_ID=node-2 STORAGE_PORT=8084 STORAGE_ROOT=./data/node-2 go run ./cmd)
(cd storage-node && STORAGE_NODE_ID=node-3 STORAGE_PORT=8085 STORAGE_ROOT=./data/node-3 go run ./cmd)

# 3. Start auth-service, object-api, and api-gateway (in separate terminals)
(cd auth-service && go run ./cmd)
(cd object-api && go run ./cmd)
(cd api-gateway && go run ./cmd)
```

## Public File Access

Object keys are scoped per user. After setting a file's permission to `public-read` via `PATCH /api/objects/{key}/permission`, anonymous downloads without a Bearer token must include `?owner_id=<user_id>`:

```sh
curl "http://localhost:8080/api/objects/<key>?owner_id=<user_id>"
```
