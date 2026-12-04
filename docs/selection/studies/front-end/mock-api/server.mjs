// Mock HTTP API shared by the three front-end spikes (see README.md).
// Node.js standard library only. Not the AREA server: it only answers the
// routes the spikes need, with fixed data.
import { createServer } from "node:http";
import { readFileSync } from "node:fs";

const port = Number(process.env.PORT ?? 8080);
const spec = readFileSync(new URL("./openapi.json", import.meta.url));
const SESSION = "demo";

// The workflow name holds markup on purpose: checkpoint F7 checks that the
// web client shows it as text.
const workflows = [
  { id: 1, name: '<script>alert("xss")</script>' },
  { id: 2, name: "Star a repository, then post on Discord" },
];

function hasSession(req) {
  return (req.headers.cookie ?? "")
    .split(";")
    .some((c) => c.trim() === `session=${SESSION}`);
}

function json(res, status, body) {
  res.writeHead(status, { "content-type": "application/json" });
  res.end(JSON.stringify(body));
}

function problem(res, status, title) {
  res.writeHead(status, { "content-type": "application/problem+json" });
  res.end(JSON.stringify({ title, status }));
}

async function readBody(req) {
  let raw = "";
  for await (const chunk of req) raw += chunk;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

const server = createServer(async (req, res) => {
  const { pathname } = new URL(req.url, "http://localhost");
  const route = `${req.method} ${pathname}`;
  console.log(route, hasSession(req) ? "(session)" : "");

  switch (route) {
    case "GET /ping":
      return json(res, 200, { status: "ok" });
    case "GET /openapi.json":
      res.writeHead(200, { "content-type": "application/json" });
      return res.end(spec);
    case "POST /login": {
      const body = await readBody(req);
      if (!body?.username || !body?.password) return problem(res, 401, "Invalid credentials");
      res.writeHead(204, {
        "set-cookie": `session=${SESSION}; HttpOnly; SameSite=Lax; Path=/; Max-Age=3600`,
      });
      return res.end();
    }
    case "POST /logout":
      res.writeHead(204, { "set-cookie": "session=; HttpOnly; SameSite=Lax; Path=/; Max-Age=0" });
      return res.end();
    case "GET /me":
      return hasSession(req) ? json(res, 200, { username: "demo" }) : problem(res, 401, "No session");
    case "GET /workflows":
      return hasSession(req) ? json(res, 200, workflows) : problem(res, 401, "No session");
    default:
      return problem(res, 404, "Not found");
  }
});

server.listen(port, () => console.log(`mock API on :${port}`));
for (const sig of ["SIGINT", "SIGTERM"]) process.on(sig, () => server.close(() => process.exit(0)));
