# Front-end spikes: mock API

| | |
|---|---|
| **Status** | Written on 2026-12-04 - not run |
| **Last updated** | 2026-12-04 |
| **Owner** | Liam |
| **Protocol** | [distance](../distance.md) |

A small HTTP API that the three front-end spikes call, so that they reach the same target against the same data. It is not the AREA server: it answers fixed data, with no database. Node.js standard library only, no dependency.

| Route | Answer |
|---|---|
| `GET /ping` | `{"status":"ok"}` |
| `GET /openapi.json` | The [OpenAPI description](openapi.json) of these routes. Each spike generates its typed client from it (checkpoint F6) |
| `POST /login` | Any non-empty `username` and `password`: `204`, and sets `session=demo; HttpOnly; SameSite=Lax`. Otherwise `401` |
| `POST /logout` | `204`, and clears the cookie |
| `GET /me` | `200 {"username":"demo"}` with the cookie, `401` without |
| `GET /workflows` | Two workflows with the cookie, `401` without. The first name is `<script>alert("xss")</script>`, for checkpoint F7 |

Errors use RFC 9457 problem details, as the AREA server does.

Each spike reaches this API through `/api/*` on its own origin, so the browser keeps the httpOnly cookie on the web client's origin, as with the real stack ([ADR 0013](../../../../decisions/0013-nextjs-web-client.md)). How each spike forwards `/api/*` is in its README.

## How to run

```sh
# from docs/selection/studies/front-end/mock-api/
node server.mjs                                   # port 8080, or PORT
curl -s localhost:8080/ping                       # {"status":"ok"}
curl -si -X POST localhost:8080/login -H 'content-type: application/json' \
  -d '{"username":"demo","password":"demo"}'      # 204 and Set-Cookie
curl -s localhost:8080/workflows -H 'cookie: session=demo'

# or in Docker, on a network shared with a spike's container
docker network create spike-web
docker build -t spike-web-mock-api .
docker run --rm -d --name mock-api --network spike-web -p 8080:8080 spike-web-mock-api
```

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-12-04 | Mock API written for the front-end spikes. Not run: no Node.js on the machine it was written on. | Liam |
