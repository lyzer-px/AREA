# ADR 0006: Flutter for the mobile client

- **Status:** accepted
- **Date:** 2026-11-29

## Context

The mobile client lists, enables, disables, and monitors workflows. The subject requires an Android app. An iOS app is a bonus, built from the same code.

## Decision

The mobile client is built with Flutter, native for Android and iOS.

## Alternatives considered

- Two separate native apps: Kotlin for Android, Swift for iOS

The comparison criteria and the reasons are in the [mobile technology selection](../selection/studies/mobile/README.md).

## Consequences

- One Dart code base serves both platforms.
- iOS builds need macOS and Xcode, so CI builds the iOS app on a macOS runner ([ADR 0007](0007-github-actions-ci.md)).
- The mobile client calls only the HTTP API, like the web client.
