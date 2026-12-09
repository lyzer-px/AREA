import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../router.dart';

class LandingScreen extends StatelessWidget {
  const LandingScreen({super.key});

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Text('AREA', style: textTheme.headlineLarge),
                const SizedBox(height: 8),
                Text(
                  'Connect your services and automate your tasks.',
                  style: textTheme.bodyLarge,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 32),
                FilledButton(
                  onPressed: () => context.push(Routes.login),
                  child: const Text('Log in'),
                ),
                const SizedBox(height: 16),
                OutlinedButton(
                  onPressed: () => context.push(Routes.serverSettings),
                  child: const Text('Server address'),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
