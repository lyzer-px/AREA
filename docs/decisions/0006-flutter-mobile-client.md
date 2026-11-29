# ADR 0006: Flutter for the mobile client

- **Status:** accepted
- **Date:** TBD

## Context

The mobile client lists, enables, disables, and monitors workflows. The subject requires an Android app. An iOS app is a bonus, built from the same code.

## Decision

The mobile client is built with Flutter, native for Android and iOS.

## Alternatives considered

- Two separate native apps: Kotlin for Android, Swift for iOS

The comparison criteria and the reasons are in the [mobile technology selection](../study/mobile.md).

## Consequences

- One Dart code base serves both platforms.
- iOS builds need macOS and Xcode, so the CI setup must include a macOS runner. This is to verify.
- The mobile client calls only the HTTP API, like the web client.
