import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import 'app.dart';
import 'settings/server_address_store.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final store = await ServerAddressStore.create();
  runApp(
    ProviderScope(
      overrides: [serverAddressStoreProvider.overrideWithValue(store)],
      child: const AreaApp(),
    ),
  );
}
