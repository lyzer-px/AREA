import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import 'app.dart';
import 'session/session_store.dart';
import 'settings/server_address_store.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final addressStore = await ServerAddressStore.create();
  final sessionStore = await SessionStore.create();
  runApp(
    ProviderScope(
      overrides: [
        serverAddressStoreProvider.overrideWithValue(addressStore),
        sessionStoreProvider.overrideWithValue(sessionStore),
      ],
      child: const AreaApp(),
    ),
  );
}
