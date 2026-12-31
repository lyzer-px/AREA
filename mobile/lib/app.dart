import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import 'router.dart';
import 'session/session_store.dart';

class AreaApp extends ConsumerStatefulWidget {
  const AreaApp({super.key});

  @override
  ConsumerState<AreaApp> createState() => _AreaAppState();
}

class _AreaAppState extends ConsumerState<AreaApp> {
  late final GoRouter _router = createRouter(
    signedIn: ref.read(sessionProvider) != null,
  );

  @override
  void dispose() {
    _router.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: 'AREA',
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: Colors.indigo),
      ),
      routerConfig: _router,
    );
  }
}
