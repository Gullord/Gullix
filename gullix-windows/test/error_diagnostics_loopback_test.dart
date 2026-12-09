import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:gullix_desktop/core/diagnostics.dart';
import 'package:gullix_desktop/core/release.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  test('sends a filtered error report over local HTTP', () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));
    final endpoint = Uri(
      scheme: 'http',
      host: server.address.address,
      port: server.port,
      path: '/api/diagnostics/errors',
    );

    SharedPreferences.setMockInitialValues({ErrorDiagnostics.enabledKey: true});
    final diagnostics = ErrorDiagnostics(endpoint: endpoint);
    diagnostics.initialize(await SharedPreferences.getInstance());
    diagnostics.setDeviceIdentity(publicKey: 'a' * 64, account: 'panda_user');
    addTearDown(() => diagnostics.setEnabled(false));

    final received = server.asyncMap((request) async {
      final body = await utf8.decoder.bind(request).join();
      request.response.statusCode = HttpStatus.noContent;
      await request.response.close();
      return (
        method: request.method,
        path: request.uri.path,
        contentType: request.headers.contentType?.mimeType,
        body: body,
      );
    }).first;

    const message = 'synthetic error details for the local test';
    final before = DateTime.now().millisecondsSinceEpoch;
    diagnostics.record(
      DiagnosticCode.coreError,
      source: 'engine/start.go:42',
      error: StateError(message),
    );

    final request = await received.timeout(const Duration(seconds: 5));
    final after = DateTime.now().millisecondsSinceEpoch;
    expect(request.method, 'POST');
    expect(request.path, '/api/diagnostics/errors');
    expect(request.contentType, 'application/json');
    expect(request.body, isNot(contains(message)));
    expect(jsonDecode(request.body), {
      'id': matches(RegExp(r'^[0-9a-f]{32}$')),
      'occurredAt': allOf(isA<int>(), inInclusiveRange(before, after)),
      'code': 'core_error',
      'location': 'engine/start.go:42',
      'version': gullixVersion == '26.1' ? '26.1.0' : gullixVersion,
      'platform': defaultTargetPlatform.name,
      'publicKey': 'a' * 64,
      'account': 'panda_user',
    });
  });

  test('error reporting is enabled by default', () async {
    SharedPreferences.setMockInitialValues({});
    final diagnostics = ErrorDiagnostics();
    diagnostics.initialize(await SharedPreferences.getInstance());
    expect(diagnostics.enabled, isTrue);
    await diagnostics.setEnabled(false);
  });
}
