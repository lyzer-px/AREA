# Question: health reporting within one second

- **Owner:** Jean-Marc Guigonon KOTTIN (health)
- **Feature:** [SYS-HEALTH](../../requirements/features.md#sys-health), server health checks (roadmap [B16](../roadmap.md#task-b16), built by Liam Lequet)
- **Status:** open. Recommendation below, to confirm.
- **Brief:** [architecture questions](../architecture-questions.md)

## Question

How do we report the state of the hooks and the auth providers within one second, without adding load to them?

## Why it matters

[SYS-HEALTH](../../requirements/features.md#sys-health) sets a one-second bound and forbids exposing secrets. Calling each external provider on every health request breaks the bound and adds load to the providers. A health endpoint that can time out is worse than none, because it hides the problem it should show.

## Options

| Option | How it works | Trade-off |
| --- | --- | --- |
| Cache with background refresh | A background job checks each provider every N seconds and stores the result. The endpoint reads the stored result. | Fast and light on providers. The state can be N seconds old. |
| Local state, providers on a schedule | The endpoint reports the database ping and each hook's state: running, and the time of its last event. Provider reachability is checked on a schedule. | Fast. Provider state is only as recent as the last check. |
| Call each provider on request | The endpoint calls each provider before it answers. | Breaks the one-second bound and adds load. Not considered. |

## Recommendation

Combine the first two options. The endpoint answers from local state, a database ping, and the cached provider results. A background job refreshes the provider results. The interval is tuned during the benchmarks, and it is a starting point, not a decided value.

The response never includes a token, a secret, or a provider's raw error text.

## Evidence to collect

| Check | Expect |
| --- | --- |
| 100 concurrent requests to the health endpoint, with a provider stub that answers after 5 seconds | The 95th percentile stays under one second. |
| Read the response body with a provider failing | The failure is shown as a status, and no secret appears. |
| Count the calls made to the provider stub over one minute | The count matches the refresh interval, not the number of health requests. |

These checks reuse the k6 load test in [testing](../../development/testing.md#performance-benchmarks).

## Decision

When the owner confirms, record the decision as an ADR, and link it from this brief.
