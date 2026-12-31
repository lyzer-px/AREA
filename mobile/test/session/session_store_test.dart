import 'package:area/session/session_store.dart';
import 'package:flutter_test/flutter_test.dart';

import '../test_helpers.dart';

final signedInAt = DateTime.utc(2026, 12, 28, 10);
final session = (
  token: 'tok',
  expiresAt: signedInAt.add(const Duration(days: 7)),
);

void main() {
  setUp(useEmptyDeviceStorage);

  test('SessionStore reads nothing on the first launch', () async {
    final store = await SessionStore.create();

    expect(store.read(), isNull);
  });

  test('SessionStore keeps the session after a restart', () async {
    final before = await SessionStore.create(now: () => signedInAt);
    await before.save(session);

    final after = await SessionStore.create(now: () => signedInAt);

    expect(after.read(), session);
  });

  test('SessionStore forgets an expired session', () async {
    final before = await SessionStore.create(now: () => signedInAt);
    await before.save(session);

    final after = await SessionStore.create(
      now: () => session.expiresAt.add(const Duration(seconds: 1)),
    );

    expect(after.read(), isNull);
  });

  test('SessionStore clears the session for good', () async {
    final before = await SessionStore.create(now: () => signedInAt);
    await before.save(session);
    await before.clear();

    final after = await SessionStore.create(now: () => signedInAt);

    expect(before.read(), isNull);
    expect(after.read(), isNull);
  });
}
