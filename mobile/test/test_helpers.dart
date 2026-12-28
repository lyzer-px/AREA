import 'package:area/settings/server_address_store.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences_platform_interface/in_memory_shared_preferences_async.dart';
import 'package:shared_preferences_platform_interface/shared_preferences_async_platform_interface.dart';

void useEmptyDeviceStorage() {
  SharedPreferencesAsyncPlatform.instance =
      InMemorySharedPreferencesAsync.empty();
}

Future<Widget> withServerAddressStore(
  Widget child, {
  String? buildAddress,
}) async {
  final store = await ServerAddressStore.create();
  return ProviderScope(
    overrides: [
      serverAddressStoreProvider.overrideWithValue(store),
      buildServerAddressProvider.overrideWithValue(buildAddress),
    ],
    child: child,
  );
}
