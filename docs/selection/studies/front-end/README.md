# Front-end technology selection

| | |
|---|---|
| **Status** | Decided - evidence not collected, scoring not done |
| **Last updated** | 2026-12-01 |
| **Owner** | Lucas |
| **Constraints** | [constraints](../../../requirements/constraints.md) |
| **Criteria** | [web](../../criteria/web.md) |
| **Decision** | [ADR 0008](../../../decisions/0008-react-web-client.md), [ADR 0013](../../../decisions/0013-nextjs-web-client.md) |

The mobile client is decided: Flutter, native for Android and iOS. See the [mobile selection](../mobile/README.md). This page compares the options for the web client, which hosts the workflow builder. The choice is React with TypeScript, on Next.js for server-side rendering ([ADR 0008](../../../decisions/0008-react-web-client.md), [ADR 0013](../../../decisions/0013-nextjs-web-client.md)).

## Criteria

| Criterion | What we check |
| --- | --- |
| 1. Performance | Load time and runtime speed of the workflow builder, including with many nodes. |
| 2. Relevance to the project | How quickly the team builds screens and the node editor. Quality of the official docs, and of the libraries the editor needs. |
| 3. Fit with the project's needs | Whether the first screen and the session check run on the server. Required by the subject: output escaping, session handling, and dependency scanning. |

## Constraints

Every option must meet these, whatever its score:

- WCAG AA on the web client.
- At least two languages on the main flow, from registration to creating an AREA.
- A node editor with drag and drop and linking with the mouse.

## Options

| Criterion | React with TypeScript | Flutter Web |
| --- | --- | --- |
| 1. Performance | Small first load, with code splitting. Editor speed depends on the node library (to verify). | Larger first download (to verify). Rendering is canvas-based. |
| 2. Relevance: easy to write | Large ecosystem and many examples. The UI is written again for the web, separate from mobile. | Same language (Dart) and widgets as the mobile client. |
| 2. Relevance: well documented | Official docs and many tutorials. Node-editor libraries have their own docs (to verify). | Official docs with a widget catalogue. Fewer third-party node-editor examples (to verify). |
| 3. Needs: security | Output escaped by default. Token storage needs a decision. | Same token storage question. Canvas rendering affects text selection and search (to verify). |
| 3. Needs: server-side rendering | With Next.js: yes. Plain React: no. | Not built in. The first screen is drawn in the browser (to verify). |

## Decision

Decided: React with TypeScript, on Next.js ([ADR 0013](../../../decisions/0013-nextjs-web-client.md)).

- **1. Performance:** small first load, and mature node-editor libraries.
- **2. Relevance to the project:** strong docs for editors and accessibility tooling (to verify). Large ecosystem, but the UI is written twice.
- **3. Fit with the project's needs:** the first screen and the session check run on the server. Plain React does not render on the server.

Trade-off: Flutter Web would share widgets and logic with the mobile client, but the node editor would be built with fewer ready-made parts.

## Evidence

Not done yet. The planned proof of concept builds the same screen, with one node and one link drawn with the mouse, in React on Next.js and in Flutter Web. It then:

1. Measures the load time of each build.
2. Records the time to write the screen.
3. Runs an accessibility check on each build.
4. Checks that, with scripts turned off, the first HTML from the Next.js server holds the screen text.

Results are added to the table above.

## Libraries

- **Framework:** Next.js, with the App Router, React and TypeScript.
- **Node editor:** React Flow, in a client component, since it needs the browser.
- **API data:** TanStack Query. The editor keeps its own state in React Flow.
- **Tests:** Vitest, with React Testing Library.
- **Session token:** an httpOnly, Secure, SameSite cookie. The HTTP API sets it at sign-in, and the Next.js server relays it to the browser. It is never kept in local storage, so page scripts cannot read it.

## Other frameworks compared

The criteria, in order: performance, relevance to the project, and fit with the project's needs. No benchmark was measured for this section. The official js-framework-benchmark results were not reachable, and the front-end benchmark stays stopped. Performance is judged from each framework's architecture and release notes.

### Web frameworks

| Framework | 1. Performance | 2. Relevance to the project | 3. Fit with the needs |
| --- | --- | --- | --- |
| Next.js (React), chosen | Server rendering of the first screen. Not measured. | Largest ecosystem, about 9.2 M weekly npm downloads (secondary source). React is already chosen. | The App Router is the default. Server Components and Server Actions are stable. |
| Nuxt (Vue) | Vue 3.6 brings Vapor Mode, which renders without a virtual DOM. Sources disagree on the release date. | Smaller ecosystem than React. | SSR, CSR and prerendering in Nuxt 4. |
| SvelteKit (Svelte) | Svelte 5 is stable. Small output. Not measured. | Smaller job market. About 420 K weekly npm downloads (secondary source). | SvelteKit 3 and sv 1.0 were released in October 2026. |
| Angular | Zone.js is no longer included in new projects from Angular 21 (November 2025). | Large enterprise ecosystem. | One major release per year from Angular 22.1. |
| SolidStart (Solid) | Fine-grained reactivity without a virtual DOM. Benchmark claims not verified. | Small ecosystem. | SolidStart is in maintenance or retired (sources differ). High risk for server rendering. |

### Mobile frameworks

| Framework | 1. Performance | 2. Relevance to the project | 3. Fit with the needs |
| --- | --- | --- | --- |
| Flutter, chosen | Impeller precompiles its shaders at build time, so they do not compile at runtime. Flutter 3.47 was released on 12 August 2026. | About 46 % developer adoption (secondary source). Dart is a language the web client does not use. | The client is generated from OpenAPI with dart-dio ([ADR 0012](../../../decisions/0012-generated-api-clients.md)). |
| React Native | The New Architecture is the only one since 0.82. Hermes V1 is the default engine since 0.84. Version 0.88 was released on 19 October 2026, with no user-facing breaking changes. | Shares TypeScript with the web client. | A TypeScript client could reuse the web client's generated types (to verify). |
| Kotlin Multiplatform with Compose Multiplatform | Officially supported by Google and stable for production. Compose for iOS is stable since 1.8.0 (May 2025). | Kotlin is the Android standard. | Shares business logic. The OpenAPI client is to verify. |
| .NET MAUI | CoreCLR is the runtime, with ReadyToRun and Native AOT as options. | C# and XAML. Support for MAUI 10 ends on 11 May 2027. | Needs C# skills. The generated client is to verify. |
| Ionic with Capacitor | Depends on the web view (analysis, not measured). | Reuses the web code. Capacitor 8.5 was released on 31 July 2026. | One web codebase for web and mobile, but the interface is less native. |

Points to watch:

- Capacitor 9 is in preparation. CocoaPods trunk becomes read-only on 2 December 2026, which affects iOS dependencies.
- The constraints in this page (WCAG AA, two languages, the node editor) are not checked for the frameworks in this section.

### Reading

- Web: Next.js stays the safest choice for server rendering and the ecosystem. Nuxt and SvelteKit are solid, but they leave React, against [ADR 0013](../../../decisions/0013-nextjs-web-client.md). SolidStart is a high risk.
- Mobile: Flutter stays relevant, since it is chosen and the client is generated. React Native is the only option that reuses the web client's TypeScript. MAUI and Kotlin Multiplatform need another language. Ionic reuses the web code, with a less native interface.

### Sources

- Next.js, App Router default: https://dev.to/devtoolpicks/nextjs-vs-nuxt-vs-sveltekit-for-indie-hackers-in-2026-4c7h
- Next.js and SvelteKit npm downloads, secondary: https://dev.to/royce_fabbd83cb268312e928/nextjs-vs-sveltekit-vs-nuxt-for-saas-2026-536h
- Nuxt 4 rendering modes: https://naturaily.com/blog/nuxt-vs-next
- Vue 3.6 release date, secondary, in Chinese: https://juejin.cn/post/7662256328783200319
- Vue 3.6 beta status, conflicting: https://versionlog.com/vuejs/3.6/
- Svelte 5 stable: https://svelte.dev/blog/svelte-5-is-alive
- SvelteKit 3 and sv 1.0, October 2026: https://svelte.dev/blog
- Angular 21, zoneless by default: https://arc.dev/employer-blog/?p=4981
- Angular 22.1 release cycle: https://certificates.dev/blog/whats-new-in-angular-211
- SolidStart maintenance: https://byteiota.com/solidstart-2-0-drop-vinxi-migrate-to-vite-8-now/
- SolidStart retired, Solid 2.0 stable: https://alternativeto.net/news/2026/11/solid-2-0-reaches-stable-after-five-years-rebuilding-async-into-its-reactive-core/
- Impeller: https://docs.flutter.dev/perf/impeller
- Flutter 3.47 release date: https://docs.flutter.dev/release/whats-new.html
- Flutter adoption, secondary: https://wearearch.com/blog/cross-platform-app-development
- React Native 0.82, New Architecture only: https://reactnative.dev/blog/2025/10/08/react-native-0.82
- React Native 0.84, Hermes V1: https://reactnative.dev/blog/tags/announcement
- React Native 0.88: https://reactnative.dev/blog/2026/10/19/react-native-0.88
- Kotlin Multiplatform, officially supported by Google: https://developer.android.com/kotlin/multiplatform
- Compose Multiplatform 1.8.0, iOS stable: https://blog.jetbrains.com/kotlin/2025/05/compose-multiplatform-1-8-0-released-compose-multiplatform-for-ios-is-stable-and-production-ready/
- .NET MAUI overview: https://learn.microsoft.com/dotnet/maui/what-is-maui
- .NET MAUI runtime, CoreCLR and AOT: https://www.syncfusion.com/webinars/build-modern-net-maui-apps-with-net-11/
- MAUI 10 support end, vendor page: https://capgo.app/de/alternatives/dotnet-maui/
- Capacitor 8.5: https://ionic.io/blog/capacitor-8-5-released
- Capacitor 9 and CocoaPods: https://ionic.io/blog/?p=6904
- Limits of js-framework-benchmark: https://nolanlawson.com/2024/10/13/the-greatness-and-limitations-of-the-js-framework-benchmark/

## Open points

- Measured results for the proof of concept, not done yet.

## Changelog

| Date | Change | Author |
|---|---|---|
| 2026-11-29 | First version, evaluated against performance, ease of writing and documentation. Open points resolved. | Liam |
| 2026-11-30 | Web client moved to Next.js, session cookie decided, five web and five mobile frameworks compared, criteria reordered. | Liam |
| 2026-12-01 | Moved from `docs/study/front-end.md`. | Jean-Marc |
