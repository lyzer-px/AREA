import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../router.dart';

class LandingScreen extends StatelessWidget {
  const LandingScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('AREA')),
      body: Center(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          spacing: 16,
          children: [
            FilledButton(
              onPressed: () => context.push(Routes.login),
              child: const Text('Log in'),
            ),
            OutlinedButton(
              onPressed: () => context.push(Routes.serverSettings),
              child: const Text('Server address'),
            ),
          ],
        ),
      ),
    );
  }
}
