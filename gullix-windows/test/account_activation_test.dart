import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:gullix_desktop/core/gateway_native.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  test(
    'installed runtime activates, starts core, and rejects revoked account',
    () async {
      SharedPreferences.setMockInitialValues({});
      final account =
          jsonDecode(
                await File(
                  Platform.environment['GULLIX_ACCOUNT_QA_FILE']!,
                ).readAsString(),
              )
              as Map<String, dynamic>;
      final runtimeRoot = Directory(
        Platform.environment['GULLIX_ACCOUNT_RUNTIME']!,
      );
      final http = HttpClient()
        ..connectionTimeout = const Duration(seconds: 15);
      final cookies = <Cookie>[];
      Future<Map<String, dynamic>> api(
        String route, [
        Map<String, dynamic>? body,
      ]) async {
        final request = await http.openUrl(
          body == null ? 'GET' : 'POST',
          Uri.parse('https://2t2t.top$route'),
        );
        request.cookies.addAll(cookies);
        if (body != null) {
          request.headers.contentType = ContentType.json;
          request.write(jsonEncode(body));
        }
        final response = await request.close();
        cookies.addAll(response.cookies);
        final result =
            jsonDecode(await response.transform(utf8.decoder).join())
                as Map<String, dynamic>;
        if (response.statusCode != 200) {
          throw StateError('Portal request failed: ${response.statusCode}');
        }
        return result;
      }

      final directory = await Directory.systemTemp.createTemp(
        'gullix-account-smoke-',
      );
      final previous = Directory.current;
      final gateway = NativeGateway(
        enableLighthouses: false,
        directoryOverride: directory.path,
      );
      try {
        await api('/api/login', {
          'identifier': account['username'],
          'password': account['password'],
        });
        final me = await api('/api/me');
        for (final device in me['devices'] as List) {
          await api('/api/devices/revoke', {'id': (device as Map)['id']});
        }
        Directory.current = runtimeRoot;
        await gateway.discover();
        await gateway.createIdentity('Windows 安装包认证联调');
        final listener = await ServerSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final port = listener.port;
        await listener.close();
        final udp = await RawDatagramSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final udpPort = udp.port;
        udp.close();
        final config = File('${directory.path}/config/core.ini');
        await config.writeAsString(
          (await config.readAsString())
              .replaceFirst('127.0.0.1:9000', '127.0.0.1:$port')
              .replaceFirst('listenPort = 5502', 'listenPort = $udpPort'),
        );
        await expectLater(gateway.start(), throwsStateError);
        await gateway.activate(me['key'] as String);
        expect(gateway.activated, isTrue);
        expect(gateway.accountName, account['username']);
        await gateway.start();
        expect(gateway.ownsProcess, isTrue);
        expect(
          (await gateway.refresh()).name,
          'Windows 安装包认证联调#${account['username']}',
        );
        final bound = await api('/api/me');
        final devices = bound['devices'] as List;
        expect(devices, hasLength(1));
        await gateway.stop();
        await api('/api/devices/revoke', {'id': (devices.single as Map)['id']});
        await expectLater(gateway.start(), throwsStateError);
        expect(gateway.activated, isFalse);
      } finally {
        await gateway.dispose();
        Directory.current = previous;
        http.close(force: true);
        final resolved = await directory.resolveSymbolicLinks();
        final tempRoot = await Directory.systemTemp.resolveSymbolicLinks();
        if (!resolved.toLowerCase().startsWith(
          '${tempRoot.toLowerCase()}${Platform.pathSeparator}',
        )) {
          throw StateError('Unexpected test directory');
        }
        await directory.delete(recursive: true);
      }
    },
    skip: Platform.environment['GULLIX_ACCOUNT_SMOKE'] != '1',
    timeout: const Timeout(Duration(seconds: 120)),
  );
}
