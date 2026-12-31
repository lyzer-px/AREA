import 'package:go_router/go_router.dart';

import 'screens/landing_screen.dart';
import 'screens/login_screen.dart';
import 'screens/runs_screen.dart';
import 'screens/server_settings_screen.dart';
import 'screens/workflow_list_screen.dart';

abstract final class Routes {
  static const landing = '/';
  static const login = '/login';
  static const workflows = '/workflows';
  static const runs = '/runs';
  static const serverSettings = '/settings/server';
}

GoRouter createRouter({bool signedIn = false}) {
  return GoRouter(
    initialLocation: signedIn ? Routes.workflows : Routes.landing,
    routes: [
      GoRoute(
        path: Routes.landing,
        builder: (context, state) => const LandingScreen(),
      ),
      GoRoute(
        path: Routes.login,
        builder: (context, state) => const LoginScreen(),
      ),
      GoRoute(
        path: Routes.workflows,
        builder: (context, state) => const WorkflowListScreen(),
      ),
      GoRoute(
        path: Routes.runs,
        builder: (context, state) => const RunsScreen(),
      ),
      GoRoute(
        path: Routes.serverSettings,
        builder: (context, state) => const ServerSettingsScreen(),
      ),
    ],
  );
}
