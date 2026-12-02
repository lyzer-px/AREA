import 'package:material_ui/material_ui.dart';

class RunsScreen extends StatelessWidget {
  const RunsScreen({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Runs and warnings')),
      body: const Center(child: Text('Runs and warnings')),
    );
  }
}
