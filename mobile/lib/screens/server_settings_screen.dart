import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:material_ui/material_ui.dart';

import '../settings/server_address.dart';
import '../settings/server_address_store.dart';

class ServerSettingsScreen extends ConsumerStatefulWidget {
  const ServerSettingsScreen({super.key});

  @override
  ConsumerState<ServerSettingsScreen> createState() =>
      _ServerSettingsScreenState();
}

class _ServerSettingsScreenState extends ConsumerState<ServerSettingsScreen> {
  late final TextEditingController _controller = TextEditingController(
    text: ref.read(serverAddressProvider) ?? '',
  );
  String? _error;

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    final address = parseServerAddress(_controller.text);
    if (address == null) {
      setState(
        () => _error = 'Enter an address that starts with http:// or https://',
      );
      return;
    }
    await ref.read(serverAddressProvider.notifier).save(address);
    if (!mounted) {
      return;
    }
    setState(() {
      _error = null;
      _controller.text = address;
    });
    ScaffoldMessenger.of(context)
        .showSnackBar(const SnackBar(content: Text('Server address saved')));
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('Server address')),
      body: SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              TextField(
                controller: _controller,
                decoration: InputDecoration(
                  labelText: 'Server address',
                  hintText: 'http://10.0.2.2:8080',
                  errorText: _error,
                ),
                keyboardType: TextInputType.url,
                autocorrect: false,
                textInputAction: TextInputAction.done,
                onSubmitted: (_) => _save(),
              ),
              const SizedBox(height: 32),
              FilledButton(onPressed: _save, child: const Text('Save')),
            ],
          ),
        ),
      ),
    );
  }
}
