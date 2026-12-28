# Technology selection

This folder says **how we choose our technologies, and what we compared**. What limits the choice is in [requirements](../requirements/README.md). What was decided is in [decisions](../decisions/).

| Folder | What it holds |
| --- | --- |
| [criteria/](criteria/README.md) | The rules, and the weighted criteria of each layer |
| [studies/](studies/README.md) | One folder per layer: the study, the spikes and the benchmark |
| [scoring/](scoring/README.md) | The members' scoring sheets, the merged results and the recommendation |

## How a technology is chosen

1. [Constraints](../requirements/constraints.md) remove the candidates that cannot work.
2. [Criteria](criteria/README.md) say what matters among the rest. They are locked before anyone scores.
3. The spikes and benchmarks in [studies](studies/README.md) collect the evidence.
4. Each member [scores](scoring/README.md) alone, then the team compares.
5. The decision is recorded as an ADR in [decisions](../decisions/).

## Status

| Layer | Criteria | Study | Evidence | Scores | Decision |
| --- | --- | --- | --- | --- | --- |
| Back-end | [Draft](criteria/backend.md) | [back-end](studies/back-end/README.md) | Spikes run for [Rust](studies/back-end/rust/README.md), [Python](studies/back-end/python/README.md) and [Go](studies/back-end/go/README.md). [Benchmark](studies/back-end/benchmark.md) on `/ping` | None | [ADR 0001](../decisions/0001-go-server.md), [ADR 0005](../decisions/0005-gin-http-framework.md) |
| Persistence | [Draft](criteria/persistence.md) | [persistence](studies/persistence/README.md) | Not done | None | [ADR 0002](../decisions/0002-postgresql.md) |
| Web | [Locked](criteria/web.md) | [front-end](studies/front-end/README.md) | Spikes written, not run, for [Next.js](studies/front-end/nextjs/README.md), [Nuxt](studies/front-end/nuxt/README.md) and [React + Vite](studies/front-end/react-vite/README.md). Protocol in [distance](studies/front-end/distance.md) | [Liam](scoring/web/liam.md), draft | [ADR 0008](../decisions/0008-react-web-client.md), [ADR 0013](../decisions/0013-nextjs-web-client.md) |
| Mobile | [Draft](criteria/mobile.md) | [mobile](studies/mobile/README.md) | Not done | None | [ADR 0006](../decisions/0006-flutter-mobile-client.md) |

The first decisions are dated 29/11/2026, and the criteria were drafted on 30/11/2026. The criteria therefore check these decisions. They did not produce them. The studies use their own criteria, which differ from the ones in [criteria](criteria/README.md).
