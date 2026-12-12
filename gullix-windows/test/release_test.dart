import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:gullix_desktop/core/release.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

http.Response releaseJson(Map<String, Object> data) => http.Response.bytes(
  utf8.encode(jsonEncode(data)),
  200,
  headers: {'content-type': 'application/json'},
);

void main() {
  test('reads UTF-8 notes for the official version', () async {
    final client = MockClient((request) async {
      expect(request.url, ReleaseInfo.endpoint);
      return releaseJson({'version': '9999.1', 'notes': '修复设备发现\n支持组网'});
    });
    final release = await ReleaseInfo.fetch(client: client);
    expect(release.newer, isTrue);
    expect(release.notes, '修复设备发现\n支持组网');
  });

  test('falls back to the exact GitHub release tag', () async {
    final client = MockClient((request) async {
      if (request.url == ReleaseInfo.endpoint) {
        return releaseJson({'version': '9999.1'});
      }
      expect(request.url.host, 'api.github.com');
      expect(request.url.path, endsWith('/releases/tags/v9999.1'));
      return releaseJson({'tag_name': 'v9999.1', 'body': '修复设备发现'});
    });
    expect((await ReleaseInfo.fetch(client: client)).notes, '修复设备发现');
  });

  test(
    'preserves update availability when notes are missing or mismatched',
    () async {
      final client = MockClient((request) async {
        if (request.url == ReleaseInfo.endpoint) {
          return releaseJson({'version': '9999.1'});
        }
        return releaseJson({
          'tag_name': 'v9999.2',
          'body': 'A different release',
        });
      });
      final release = await ReleaseInfo.fetch(client: client);
      expect(release.newer, isTrue);
      expect(release.notes, isEmpty);
    },
  );

  test('skips the fallback for an up-to-date client', () async {
    final client = MockClient((request) async {
      expect(request.url, ReleaseInfo.endpoint);
      return releaseJson({'version': gullixVersion});
    });
    expect((await ReleaseInfo.fetch(client: client)).newer, isFalse);
  });
}
