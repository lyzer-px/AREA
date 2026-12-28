# Technology studies

One folder per layer. The spikes and the benchmark of the layer are in the same folder as its `README.md`.

The back-end and front-end `README.md` present the context and the candidates, and leave the comparison to [scoring](../scoring/README.md). The front-end one also explains why server-side rendering was kept. The other layers still hold their comparison in their `README.md`.

| Folder | Layer | Current decision | Spikes |
| --- | --- | --- | --- |
| [back-end/](back-end/README.md) | Application server | Go with Gin | [Go](back-end/go/README.md), [Python](back-end/python/README.md) and [Rust](back-end/rust/README.md), compared in [distance](back-end/distance.md) |
| [persistence/](persistence/README.md) | Database | PostgreSQL | None yet |
| [front-end/](front-end/README.md) | Web client | React with TypeScript, on Next.js | [Next.js](front-end/nextjs/README.md), [Nuxt](front-end/nuxt/README.md) and [React + Vite](front-end/react-vite/README.md), written but not run, protocol in [distance](front-end/distance.md) |
| [mobile/](mobile/README.md) | Mobile client | Flutter | None yet |
