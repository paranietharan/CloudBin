# Object API

Object API handles object metadata, placement, replication orchestration, and public/private access permissions.

## Responsibilities

- Accept object upload/download/delete/permission requests behind API Gateway
- Choose distinct storage nodes using an FNV-1a consistent hash ring
- Write bytes to primary and replica storage nodes
- Persist metadata in `object_db`

## Configuration

| Variable | Required | Description |
|---|---|---|
| OBJECT_API_PORT | Yes | HTTP port to run Object API |
| OBJECT_DB_DSN | Yes | PostgreSQL DSN for object database |
| STORAGE_NODES | Yes | Comma-separated list of storage node base URLs |
| REPLICATION_FACTOR | Yes | Number of copies per upload. Defaults to 2, capped at the node count. |
| JWT_SECRET | Yes | Shared JWT signing secret |
| JWT_ISSUER | Yes | Expected JWT issuer |

## Run locally from the repository root

```bash
cd object-api
cp .env.example .env
go run ./cmd
```

## Health Check

```bash
curl http://localhost:8082/healthz
```

## Endpoints

- `GET /api/objects` - List owner's objects (`limit`, `offset`, `permission`, `key`)
- `POST /api/objects` - Upload object (auto-generated key or `X-Object-Key` / query `?key=`)
- `PUT /api/objects/{key}` - Upload/replace object with explicit key in URI
- `GET /api/objects/{key}` - Download object binary stream (owner via bearer token, or anyone with `?owner_id={id}` when `public-read`)
- `DELETE /api/objects/{key}` - Delete object
- `PATCH /api/objects/{key}/permission` - Update permission (`{"permission": "public-read"|"private-read"}`)
- `DELETE /api/admin/objects/{key}?owner_id={id}` - Admin force delete object
