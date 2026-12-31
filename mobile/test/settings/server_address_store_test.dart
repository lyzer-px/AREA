import 'package:area/settings/server_address_store.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences_platform_interface/in_memory_shared_preferences_async.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_async_platform_interface.dart';

void main() {
  setUp(() {
    SharedPreferencesAsyncPlatform.instance =
        InMemorySharedPreferencesAsync.empty();
  });

  test('ServerAddressStore reads nothing on the first launch', () async {
    final store = await ServerAddressStore.create();

    expect(store.read(), isNull);
  });

  test('ServerAddressStore keeps the address after a restart', () async {
    final before = await ServerAddressStore.create();
    await before.save('http://10.0.2.2:8080');

    final after = await ServerAddressStore.create();

    expect(after.read(), 'http://10.0.2.2:8080');
  });

  test('serverAddressProvider shares the saved address', () async {
    final store = await ServerAddressStore.create();
    final container = ProviderContainer.test(
      overrides: [
        serverAddressStoreProvider.overrideWithValue(store),
        buildServerAddressProvider.overrideWithValue(null),
      ],
    );

    expect(container.read(serverAddressProvider), isNull);

    await container
        .read(serverAddressProvider.notifier)
        .save('http://10.0.2.2:8080');

    expect(container.read(serverAddressProvider), 'http://10.0.2.2:8080');
    expect(store.read(), 'http://10.0.2.2:8080');
  });

  test('buildServerAddressProvider is empty when the build sets none', () {
    final container = ProviderContainer.test();

    expect(container.read(buildServerAddressProvider), isNull);
  });

  test('serverAddressProvider falls back to the build address', () async {
    final store = await ServerAddressStore.create();
    final container = ProviderContainer.test(
      overrides: [
        serverAddressStoreProvider.overrideWithValue(store),
        buildServerAddressProvider.overrideWithValue('https://area.test'),
      ],
    );

    expect(container.read(serverAddressProvider), 'https://area.test');
  });

  test('serverAddressProvider prefers the saved address', () async {
    final store = await ServerAddressStore.create();
    await store.save('http://10.0.2.2:8080');
    final container = ProviderContainer.test(
      overrides: [
        serverAddressStoreProvider.overrideWithValue(store),
        buildServerAddressProvider.overrideWithValue('https://area.test'),
      ],
    );

    expect(container.read(serverAddressProvider), 'http://10.0.2.2:8080');
  });
}
