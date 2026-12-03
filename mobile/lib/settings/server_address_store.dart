import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';

class ServerAddressStore {
  ServerAddressStore(this._preferences);

  static const _key = 'server_address';

  final SharedPreferencesWithCache _preferences;

  static Future<ServerAddressStore> create() async {
    final preferences = await SharedPreferencesWithCache.create(
      cacheOptions: const SharedPreferencesWithCacheOptions(allowList: {_key}),
    );
    return ServerAddressStore(preferences);
  }

  String? read() => _preferences.getString(_key);

  Future<void> save(String address) => _preferences.setString(_key, address);
}

final serverAddressStoreProvider = Provider<ServerAddressStore>(
  (ref) => throw UnimplementedError('Override with the store from main.'),
);

class ServerAddressNotifier extends Notifier<String?> {
  @override
  String? build() => ref.watch(serverAddressStoreProvider).read();

  Future<void> save(String address) async {
    await ref.read(serverAddressStoreProvider).save(address);
    state = address;
  }
}

final serverAddressProvider = NotifierProvider<ServerAddressNotifier, String?>(
  ServerAddressNotifier.new,
);
