import 'dart:async';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:gullix_desktop/core/gateway_native.dart';
import 'package:gullix_desktop/core/models.dart';

void main() {
  test(
    'native Dart adapter initializes, pins TLS, streams and controls the real Go process',
    () async {
      SharedPreferences.setMockInitialValues({});
      final directory = await Directory.systemTemp.createTemp(
        'gullix-dart-smoke-',
      );
      final gateway = NativeGateway(
        enableLighthouses: false,
        directoryOverride: directory.path,
        requireActivation: false,
      );
      StreamSubscription<CoreEvent>? events;
      try {
        await gateway.discover();
        expect(gateway.initialized, isFalse);
        await gateway.createIdentity('Dart测试电脑');
        expect(gateway.initialized, isTrue);
        // Reserve ephemeral ports to avoid collisions with a user's running core.
        final listener = await ServerSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final grpcPort = listener.port;
        await listener.close();
        final udp = await RawDatagramSocket.bind(
          InternetAddress.loopbackIPv4,
          0,
        );
        final udpPort = udp.port;
        udp.close();
        final config = File('${directory.path}/config/core.ini');
        final initial = await config.readAsString();
        await config.writeAsString(
          initial
              .replaceFirst('127.0.0.1:9000', '127.0.0.1:$grpcPort')
              .replaceFirst('listenPort = 5502', 'listenPort = $udpPort'),
        );
        final speed = Completer<void>();
        events = gateway.events.listen((event) {
          if (event.up != null && !speed.isCompleted) speed.complete();
        });
        await gateway.start();
        expect(gateway.ownsProcess, isTrue);
        final snapshot = await gateway.refresh();
        expect(snapshot.name, 'Dart测试电脑');
        expect(snapshot.publicKey.length, 64);
        expect(snapshot.devices, isEmpty);
        await speed.future.timeout(const Duration(seconds: 5));
        await gateway.publish('127.0.0.1', 'tcp', '3000', 'Dart服务');
        expect((await gateway.refresh()).published.single.note, 'Dart服务');
        final name = (await gateway.refresh()).published.single.name;
        await gateway.deletePublished(name);
        expect((await gateway.refresh()).published, isEmpty);
        await gateway.trust('ab' * 32, 'Dart信任测试');
        expect((await gateway.refresh()).trusted['ab' * 32], 'Dart信任测试');
        await gateway.saveName('Dart新名称');
        expect((await gateway.refresh()).name, 'Dart测试电脑');
        await gateway.restart();
        expect((await gateway.refresh()).name, 'Dart新名称');
        await gateway.stop();
        expect(gateway.ownsProcess, isFalse);
      } finally {
        await events?.cancel();
        await gateway.dispose();
        final resolved = await directory.resolveSymbolicLinks();
        final tempRoot = await Directory.systemTemp.resolveSymbolicLinks();
        if (!resolved.toLowerCase().startsWith(
          '${tempRoot.toLowerCase()}${Platform.pathSeparator}',
        )) {
          throw StateError('Unexpected temporary directory');
        }
        await directory.delete(recursive: true);
      }
    },
    skip: Platform.environment['GULLIX_NATIVE_SMOKE'] != '1',
    timeout: const Timeout(Duration(seconds: 90)),
  );
}
