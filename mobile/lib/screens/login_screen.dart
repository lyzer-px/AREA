import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../router.dart';

class LoginScreen extends StatelessWidget {
  const LoginScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Log in')),
      body: Center(
        child: FilledButton(
          onPressed: () => context.push(Routes.workflows),
          child: const Text('Continue'),
        ),
      ),
    );
  }
}
