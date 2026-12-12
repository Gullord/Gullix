import 'dart:convert';

import 'package:http/http.dart' as http;

const gullixVersion = String.fromEnvironment(
  'GULLIX_VERSION',
  defaultValue: '0.7.5',
);

class ReleaseInfo {
  const ReleaseInfo(this.version, {this.notes = ''});
  final String version;
  final String notes;
  static final endpoint = Uri.https('2t2t.top', '/downloads/release.json');
  static final download = Uri.https('2t2t.top', '/download.html');

  static Future<ReleaseInfo> fetch({http.Client? client}) async {
    final transport = client ?? http.Client();
    try {
      final data = await _readJson(
        transport,
        endpoint,
      ).timeout(const Duration(seconds: 10));
      if (data['version'] is! String) {
        throw const FormatException('Release unavailable');
      }
      final release = ReleaseInfo(
        data['version'] as String,
        notes: _notes(data['notes']),
      );
      if (!release.newer || release.notes.isNotEmpty) return release;

      final tag = 'v${release.version}';
      try {
        final github = await _readJson(
          transport,
          Uri.https(
            'api.github.com',
            '/repos/Gullix-Development-Team/Gullix/releases/tags/$tag',
          ),
        ).timeout(const Duration(seconds: 5));
        if (github['tag_name'] == tag &&
            github['draft'] != true &&
            github['prerelease'] != true) {
          return ReleaseInfo(release.version, notes: _notes(github['body']));
        }
      } on Exception {
        // An unavailable notes source doesn't invalidate the official version.
      }
      return release;
    } finally {
      if (client == null) transport.close();
    }
  }

  static Future<Map<String, dynamic>> _readJson(
    http.Client client,
    Uri uri,
  ) async {
    final response = await client.send(http.Request('GET', uri));
    if (response.statusCode != 200) {
      await response.stream.listen(null).cancel();
      throw const FormatException('Release unavailable');
    }
    const maxBytes = 256 * 1024;
    final body = <int>[];
    await for (final chunk in response.stream) {
      if (body.length + chunk.length > maxBytes) {
        throw const FormatException('Release document too large');
      }
      body.addAll(chunk);
    }
    final result = jsonDecode(utf8.decode(body));
    if (result is! Map<String, dynamic>) {
      throw const FormatException('Invalid release document');
    }
    return result;
  }

  static String _notes(Object? value) => value is String ? value.trim() : '';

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
