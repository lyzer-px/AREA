import 'package:material_ui/material_ui.dart';

class ServerSettingsScreen extends StatelessWidget {
  const ServerSettingsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Server address')),
      body: const Center(child: Text('Server address')),
    );
  }
}
