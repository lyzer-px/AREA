# Selection criteria

| | |
|---|---|
| **Status** | Draft - to be locked by the whole team before any scoring |
| **Last updated** | 2026-12-01 |
| **Owner** | Jean-Marc |

## Purpose

[Constraints](../../requirements/constraints.md) decides which technologies are **allowed**. The files in this folder decide how the remaining candidates are **ranked**.

| File | Layer |
|---|---|
| [backend.md](backend.md) | Application server |
| [persistence.md](persistence.md) | Database |
| [web.md](web.md) | Web client |
| [mobile.md](mobile.md) | Mobile client |

Each file defines 5 to 8 criteria. Every criterion traces back to at least one constraint ID from [constraints](../../requirements/constraints.md). A criterion with no source is removed.

## Weights

Each criterion has a weight from 1 to 3. The meaning is the same in every file:

| Weight | Meaning |
|---|---|
| **3** | Critical. A bad score here can sink the project on its own. |
| **2** | Important. A bad score costs us real time or quality, but we can work around it. |
| **1** | Useful. It separates close candidates, but would never decide on its own. |

## Scores

Each member scores each candidate from 1 to 5 on each criterion. Every criterion defines **anchors** for 1, 3 and 5, so that two people scoring the same thing mean the same thing. Scores of 2 and 4 sit between two anchors.

| Score | General meaning |
|---|---|
| 1 | Blocks us or requires major workarounds |
| 2 | Possible, with significant pain |
| 3 | Works, with some effort or third-party tools |
| 4 | Works well, with minor friction |
| 5 | Works out of the box, mature and documented |

### Evidence

A score must be backed by evidence. "I think" is not evidence. Evidence comes in three kinds, from strongest to weakest:

| Rank | Kind | Where it lives | Example |
|---|---|---|---|
| 1 | **Exploratory code**: something we built and ran ourselves | `studies/<layer>/<technology>/<exploration>/` | A job queue built on `SELECT ... FOR UPDATE SKIP LOCKED` with two workers, showing no job is taken twice |
| 2 | **Measurement**: a number produced by a command we can rerun | The `README.md` of the technology it was measured on | Image size, idle memory, dependency audit output |
| 3 | **Documentation**: an official page, cited with its link and the date it was read | The scoring sheet, next to the score | The framework's documentation stating that output is escaped by default |

Rules:

- **Prefer code.** Whenever a criterion can be checked by running something, a documentation citation alone is not enough. The "evidence to collect" lines in each criteria file list what can be checked in code.
- **One folder per technology.** All exploratory code for a technology lives under `studies/<layer>/<technology>/`, one subfolder per exploration:
  - the **common target** reached by every candidate of the layer, checked with the same verification commands (e.g. `studies/back-end/go/server/`), which makes the candidates comparable;
  - any **concept** tested with that technology (e.g. `studies/persistence/postgres/dedup/` for event deduplication with a unique constraint, `studies/mobile/flutter/oidc-login/` for Google login with PKCE).
- **Every technology folder is documented.** `studies/<layer>/<technology>/README.md` has one section per exploration, stating what was tested, how to run it, what was observed and what it proves. Code that no section describes does not count as evidence, because nobody else can check what it shows.
- **Every exploration is reproducible.** Anyone in the team can run it from its `README.md`, ideally with one command (`docker compose up` or a script). Evaluators may ask to see any claim demonstrated live.
- **Link scores to evidence.** In a scoring sheet, each score points to the exploration, measurement or page that supports it.

### Where the files go

```
docs/selection/
  criteria/              this folder: rules and criteria, one file per layer
  studies/
    <layer>/             back-end, front-end, mobile or persistence
      README.md          the study of the layer
      distance.md        comparison of the spikes of the layer (bootstrap)
      benchmark.md       measured comparison of the candidates
      <technology>/
        README.md        what each exploration tested and showed
        server/ or app/  exploratory code: the common target (app/ for the web client)
        <exploration>/   exploratory code: one concept
  scoring/
    <layer>/<member>.md  one scoring sheet per member and layer, filled alone
    MATRIX.md            merged results and divergences
    RECOMMENDATION.md    final recommendation (bootstrap)
```

Scoring sheets live in `docs/selection/scoring/`, not in a technology folder: a sheet compares every candidate of a layer side by side, so it belongs to none of them.

## Weighted total

For each candidate: `total = sum(weight x score)` over all criteria of the layer.
The maximum is `5 x sum(weights)`. Totals are also reported as a percentage of that maximum so layers can be compared.

## Rules

1. **Lock before scoring.** Criteria, weights and anchors are locked (status `Locked`, with a date) before anyone scores anything. This prevents tuning the criteria to favour a technology someone already likes.
2. **Score alone.** Each member fills their own sheet (`docs/selection/scoring/<layer>/<member>.md`) without discussing it with anyone.
3. **Divergence is a finding.** When two members' scores on the same criterion and candidate differ by more than 2 points, it is discussed and the outcome recorded in `docs/selection/scoring/MATRIX.md`. It usually means the two members were not evaluating the same thing.
4. **Changing a locked criterion.** Allowed only with a changelog entry giving the reason, and every existing score for that criterion is redone.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-30 | First draft. | Jean-Marc |
| 2026-11-30 | Evidence section: exploratory code is the preferred evidence; added concept explorations under `spikes/concepts/`. | Jean-Marc |
| 2026-11-30 | All explorations grouped per technology (`spikes/<technology>/<exploration>/`, one `SPIKE.md` per technology); `spikes/concepts/` dropped; added the file layout. | Jean-Marc |
| 2026-12-01 | Spikes and benchmarks grouped per layer under `studies/<layer>/`; `SPIKE.md` becomes the `README.md` of each technology folder. | Jean-Marc |
| 2026-12-02 | Scoring sheets moved to `scoring/<layer>/<member>.md`. | Jean-Marc |
| 2026-12-04 | The web client's common target lives in `app/`, next to a shared `mock-api/` in `studies/front-end/`. | Liam |
| 2026-12-04 | The shared `mock-api/` of the web spikes removed: the web common target is one page of text. | Liam |
