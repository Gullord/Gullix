import 'package:flutter_test/flutter_test.dart';
import 'package:gullix_desktop/core/lighthouse_health.dart';
import 'package:gullix_desktop/core/controller.dart';

void main() {
  test(
    'stable connection beats faster intermittent service, then recovery wins',
    () {
      final stable = LighthouseHealth(),
          flaky = LighthouseHealth(),
          jitter = LighthouseHealth();
      for (var i = 0; i < 20; i++) {
        stable.record(80);
        flaky.record(i % 3 == 0 ? null : 10);
        jitter.record(i.isEven ? 10 : 300);
      }
      expect(stable.score, lessThan(flaky.score));
      expect(stable.score, lessThan(jitter.score));
      for (var i = 0; i < 20; i++) {
        flaky.record(10);
      }
      expect(flaky.score, lessThan(stable.score));
      expect(flaky.successRate, 1);
    },
  );
  test('peer authorization failure never claims the local core is down', () {
    final message = AppController.readableError(
      StateError(
        '身份验证请求失败: rpc error: code = Unavailable desc = error reading from server: '
        'Application error 0x190 (remote): 拒绝接入：未授权的公钥代号 ${"a" * 64}',
      ),
    );
    expect(message, contains('对方设备拒绝连接'));
    expect(message, contains('仅授权，等待对方'));
    expect(message, isNot(contains('核心尚未启动')));
    expect(message, contains('a' * 64));
  });
}
