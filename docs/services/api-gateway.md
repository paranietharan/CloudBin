# API Gateway

Clients normally enter through the API gateway. Docker Compose also publishes the backend ports for local development.

It handles the following tasks.

- JWT validation
- Request routing to internal services
- Basic route-level access control

## Responsibilities

- Expose public HTTP API on `GATEWAY_PORT`
- Forward auth routes to Auth Service
- Forward object routes to Object API
- Reject unauthorized requests for protected routes

## Configuration

| Variable | Required | Description |
|---|---|---|
| GATEWAY_PORT | Yes | HTTP port to run API Gateway |
| AUTH_SERVICE_URL | Yes | Internal base URL of Auth Service |
| OBJECT_API_URL | Yes | Internal base URL of Object API |
| JWT_SECRET | Yes | Shared JWT signing secret |
| JWT_ISSUER | Yes | Expected JWT issuer |

Example configuration

```env
GATEWAY_PORT=8080
AUTH_SERVICE_URL=http://localhost:8081
OBJECT_API_URL=http://localhost:8082
JWT_SECRET=change-me
JWT_ISSUER=cloudbin-auth
```


## Health Check

```bash
curl http://localhost:8080/healthz
```

## Route mapping

- Registration, login and password reset under `/api/auth` are public. Token management under `/api/auth/tokens` requires a bearer token. [Auth endpoints](auth-service.md#endpoints)
- Owners manage files under `/api/objects`. Admin operations use `/api/admin/objects`. Downloads through `/api/shares/{token}` and `/api/public/objects/{key}` are public. [Object endpoints](object-api.md#endpoints)
