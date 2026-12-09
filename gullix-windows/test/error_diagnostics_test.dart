import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:gullix_desktop/core/diagnostics.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  testWidgets('reports only opted-in errors and excludes raw details', (
    tester,
  ) async {
    SharedPreferences.setMockInitialValues({
      ErrorDiagnostics.enabledKey: false,
    });
    final requests = <http.Request>[];
    final diagnostics = ErrorDiagnostics(
      createClient: () => MockClient((request) async {
        requests.add(request);
        return http.Response('', 204);
      }),
    );
    diagnostics.initialize(await SharedPreferences.getInstance());
    diagnostics.setDeviceIdentity(publicKey: '', account: '');
    diagnostics.record(DiagnosticCode.coreError, source: 'engine/start.go:42');
    await tester.pump();
    expect(requests, isEmpty);

    await diagnostics.setEnabled(true);
    final stack = StackTrace.fromString(
      '#0 main (package:gullix_desktop/core/engine.dart:42:8)\n'
      '#1 fake (C:/Users/Private/file.dart:5:1)',
    );
    for (var i = 0; i < 3; i++) {
      diagnostics.record(
        DiagnosticCode.flutterException,
        error: StateError('synthetic private information'),
        stack: stack,
      );
    }
    await tester.pump();
    final request = requests.single;
    expect(request.url, Uri.https('2t2t.top', '/api/diagnostics/errors'));
    expect(request.followRedirects, isFalse);
    final report = jsonDecode(request.body) as Map<String, dynamic>;
    expect(
      report.keys,
      unorderedEquals([
        'id',
        'occurredAt',
        'code',
        'location',
        'version',
        'platform',
      ]),
    );
    expect(report['code'], 'flutter_exception');
    expect(report['version'], matches(RegExp(r'^\d+\.\d+\.\d+$')));
    expect(report['location'], 'core/engine.dart:42');
    expect(request.body, isNot(contains('private information')));
    expect(request.body, isNot(contains('C:/Users')));
  });

  testWidgets('retries and cancels a queued report when disabled', (
    tester,
  ) async {
    SharedPreferences.setMockInitialValues({ErrorDiagnostics.enabledKey: true});
    final requests = <http.Request>[];
    final preferences = await SharedPreferences.getInstance();
    final diagnostics = ErrorDiagnostics(
      createClient: () => MockClient((request) async {
        requests.add(request);
        return http.Response('', 503);
      }),
    );
    diagnostics.initialize(preferences);
    diagnostics.setDeviceIdentity(publicKey: '', account: '');
    diagnostics.record(DiagnosticCode.coreError, source: 'engine/start.go:42');
    await tester.pump();
    expect(requests, hasLength(1));
    await tester.pump(const Duration(seconds: 5));
    expect(requests, hasLength(2));
    expect(requests.first.body, requests.last.body);
    await diagnostics.setEnabled(false);
    await tester.pump(const Duration(minutes: 5));
    expect(requests, hasLength(2));
    expect(preferences.getKeys(), {ErrorDiagnostics.enabledKey});
  });
}
