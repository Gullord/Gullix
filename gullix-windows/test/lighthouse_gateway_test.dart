import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:gullix_desktop/core/gateway_native.dart';
import 'package:gullix_desktop/core/models.dart';

void main() {
  test(
    'lighthouse discovery status is independent of local core availability',
    () async {
      SharedPreferences.setMockInitialValues({});
      final directory = await Directory.systemTemp.createTemp(
        'gullix-lighthouse-gateway-',
      );
      var gateway = NativeGateway(
        directoryOverride: directory.path,
        requireActivation: false,
      );
      Process? server;
      try {
        await gateway.discover();
        await gateway.createIdentity('灯塔状态测试');
        final api = await ServerSocket.bind(InternetAddress.loopbackIPv4, 0);
        final apiPort = api.port;
        await api.close();
        final udp = await RawDatagramSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final udpPort = udp.port;
        udp.close();
        final config = File('${directory.path}/config/core.ini');
        await config.writeAsString(
          (await config.readAsString())
              .replaceFirst('127.0.0.1:9000', '127.0.0.1:$apiPort')
              .replaceFirst('listenPort = 5502', 'listenPort = $udpPort'),
        );
        // Separate lighthouse identity and process; use the same shipped initializer.
        final serverDir = Directory('${directory.path}/lighthouse');
        await serverDir.create();
        final init = await Process.run('runtime/gullix-init.exe', [
          '--dir',
          serverDir.path,
          '--name',
          '测试灯塔',
        ]);
        expect(init.exitCode, 0);
        final serverConfig = File('${serverDir.path}/config/core.ini');
        var text = await serverConfig.readAsString();
        final key = RegExp(
          r'PublicKey = ([a-f0-9]{64})',
        ).firstMatch(text)!.group(1)!;
        final serverApi = await ServerSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final serverApiPort = serverApi.port;
        await serverApi.close();
        final serverUdp = await RawDatagramSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final serverUdpPort = serverUdp.port;
        serverUdp.close();
        text = text
            .replaceFirst('127.0.0.1:9000', '127.0.0.1:$serverApiPort')
            .replaceFirst('listenPort = 5502', 'listenPort = $serverUdpPort')
            .replaceFirst('WhiteListMode = true', 'WhiteListMode = false')
            .replaceFirst(
              '[LighthouseConfig]',
              '[LighthouseConfig]\nServe = true',
            )
            .replaceFirst(
              '[ForwardConfig]\nOn = true',
              '[ForwardConfig]\nOn = false',
            );
        await serverConfig.writeAsString(text);
        server = await Process.start(
          File('runtime/gullix-core.exe').absolute.path,
          ['--data-dir', serverDir.path, '--no-pause'],
        );
        server.stdout.drain<void>();
        server.stderr.drain<void>();
        await gateway.dispose();
        gateway = NativeGateway(
          directoryOverride: directory.path,
          requireActivation: false,
          lighthousePoolOverride: [
            LighthouseStatus(
              name: '测试灯塔',
              address: '127.0.0.1:$serverUdpPort',
              publicKey: key,
            ),
          ],
        );
        await gateway.discover();
        await gateway.start();
        CoreSnapshot snapshot = await gateway.refresh();
        final deadline = DateTime.now().add(const Duration(seconds: 45));
        while (snapshot.bestLighthouse == null &&
            DateTime.now().isBefore(deadline)) {
          await Future<void>.delayed(const Duration(milliseconds: 250));
          snapshot = await gateway.refresh();
        }
        expect(snapshot.bestLighthouse?.publicKey, key);
        expect(snapshot.bestLighthouse?.latencyMs, isNotNull);
        expect(snapshot.devices, isEmpty);
        server.kill();
        await server.exitCode.timeout(const Duration(seconds: 5));
        server = null;
        final offlineDeadline = DateTime.now().add(const Duration(seconds: 45));
        while (snapshot.lighthouses.any((l) => l.available) &&
            DateTime.now().isBefore(offlineDeadline)) {
          await Future<void>.delayed(const Duration(milliseconds: 250));
          snapshot = await gateway.refresh();
        }
        expect(snapshot.lighthouses.any((l) => l.available), isFalse);
        expect(snapshot.name, '灯塔状态测试');
        expect(gateway.ownsProcess, isTrue);
        await gateway.stop();
      } finally {
        if (server != null) {
          server.kill();
          await server.exitCode;
        }
        await gateway.dispose();
        final target = await directory.resolveSymbolicLinks(),
            temp = await Directory.systemTemp.resolveSymbolicLinks();
        if (target.startsWith('$temp${Platform.pathSeparator}')) {
          await directory.delete(recursive: true);
        }
      }
    },
    skip: Platform.environment['GULLIX_LIGHTHOUSE_SMOKE'] != '1',
  );
}
