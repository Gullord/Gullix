import 'dart:convert';

import 'package:http/http.dart' as http;

const gullixVersion = String.fromEnvironment(
  'GULLIX_VERSION',
  defaultValue: '0.7.5',
);

class ReleaseInfo {
  const ReleaseInfo(this.version);
  final String version;
  static final endpoint = Uri.https('2t2t.top', '/downloads/release.json');
  static final download = Uri.https('2t2t.top', '/download.html');

  static Future<ReleaseInfo> fetch() async {
    final client = http.Client();
    try {
      final response = await client
          .get(endpoint)
          .timeout(const Duration(seconds: 10));
      if (response.statusCode != 200) {
        throw const FormatException('Release unavailable');
      }
      final data = jsonDecode(response.body);
      if (data is! Map || data['version'] is! String) {
        throw const FormatException('Release unavailable');
      }
      final release = ReleaseInfo(data['version'] as String);
      _parts(release.version);
      return release;
    } finally {
      client.close();
    }
  }

  bool get newer {
    final installed = _parts(gullixVersion);
    final available = _parts(version);
    for (var index = 0; index < installed.length; index++) {
      if (available[index] != installed[index]) {
        return available[index] > installed[index];
      }
    }
    return false;
  }

  static List<int> _parts(String text) {
    if (!RegExp(r'^\d{1,6}\.\d{1,6}(?:\.\d{1,6})?$').hasMatch(text)) {
      throw const FormatException('Invalid version');
    }
    final parts = text.split('.').map(int.parse).toList();
    if (parts.length == 2) parts.add(0);
    return parts;
  }
}
