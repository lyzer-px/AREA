import 'package:area/settings/server_address.dart';
import 'package:flutter_test/flutter_test.dart';

final cases = <({String name, String input, String? want})>[
  (
    name: 'emulator address',
    input: 'http://10.0.2.2:8080',
    want: 'http://10.0.2.2:8080',
  ),
  (
    name: 'https domain',
    input: 'https://area.example.com',
    want: 'https://area.example.com',
  ),
  (
    name: 'spaces and trailing slash',
    input: '  http://192.168.1.10:8080/  ',
    want: 'http://192.168.1.10:8080',
  ),
  (name: 'empty', input: '', want: null),
  (name: 'only spaces', input: '   ', want: null),
  (name: 'no scheme', input: 'localhost:8080', want: null),
  (name: 'ftp scheme', input: 'ftp://area.example.com', want: null),
  (name: 'no host', input: 'http://', want: null),
];

void main() {
  for (final tc in cases) {
    test('parseServerAddress: ${tc.name}', () {
      expect(parseServerAddress(tc.input), tc.want);
    });
  }
}
