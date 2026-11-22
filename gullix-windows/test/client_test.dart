import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:shared_preferences/shared_preferences.dart';
import 'package:gullix_desktop/main.dart';
import 'package:gullix_desktop/core/controller.dart';
import 'package:gullix_desktop/core/gateway_demo.dart';
import 'package:gullix_desktop/core/models.dart';

class UninitializedGateway extends DemoGateway {
  @override
  bool get demo => false;
  @override
  bool get initialized => false;
  @override
  bool get activated => false;
  @override
  String get accountName => '';
  @override
  Future<void> discover() async {}
  @override
  Future<CoreSnapshot> refresh() async => throw StateError('尚未创建本机身份');
}

void main() {
  setUp(() => SharedPreferences.setMockInitialValues({}));
  testWidgets('overview card order is editable and persists', (tester) async {
    tester.view.physicalSize = const Size(1280, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.resetPhysicalSize);
    addTearDown(tester.view.resetDevicePixelRatio);
    final controller = AppController(DemoGateway());
    addTearDown(controller.shutdown);
    await controller.initialize();
    await tester.pumpWidget(GullixApp(controller: controller));
    await tester.pumpAndSettle();
    await tester.tap(find.text('调整卡片'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('恢复默认'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('保存'));
    await tester.pumpAndSettle();
    expect(controller.overviewOrder, AppController.overviewCards);
    expect(tester.takeException(), isNull);
    await tester.pumpWidget(const SizedBox());
    await tester.runAsync(controller.shutdown);
  });
  test('history deletions and stars are stored per identity', () async {
    SharedPreferences.setMockInitialValues({});
    final controller = AppController(DemoGateway());
    await controller.initialize();
    final peer = controller.connections.first;
    await controller.toggleHistoryStar(peer);
    expect(controller.isHistoryStarred(peer), isTrue);
    await controller.deleteHistory(peer);
    expect(
      controller.connections.any((entry) => entry.key == peer.key),
      isFalse,
    );
    final restored = AppController(DemoGateway());
    await restored.initialize();
    expect(restored.isHistoryStarred(peer), isFalse);
    final prefs = await SharedPreferences.getInstance();
    expect(
      prefs.getInt(
        'history.deleted.${controller.snapshot.publicKey}.${peer.key}',
      ),
      isNotNull,
    );
    await controller.shutdown();
    await restored.shutdown();
  });
  test(
    'failed actions report failure and do not create a success event',
    () async {
      final c = AppController(DemoGateway());
      addTearDown(c.shutdown);
      await c.initialize();
      final error = await c.run(
        () async => throw StateError('连接被拒绝'),
        success: '不应出现',
      );
      expect(error, contains('连接被拒绝'));
      expect(c.activities.any((a) => a.message == '不应出现'), isFalse);
      expect(c.busy, isFalse);
      await c.shutdown();
    },
  );
  testWidgets(
    'uninitialized native client shows onboarding without demo devices',
    (tester) async {
      tester.view.physicalSize = const Size(1280, 860);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final c = AppController(UninitializedGateway());
      addTearDown(c.shutdown);
      await c.initialize();
      await tester.pumpWidget(GullixApp(controller: c));
      await tester.pumpAndSettle();
      expect(find.text('开始使用'), findsOneWidget);
      expect(find.text('家里的 NAS'), findsNothing);
      expect(find.textContaining('交互演示模式'), findsNothing);
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
      await tester.runAsync(c.shutdown);
    },
  );
  testWidgets(
    'demo navigation, publishing validation and dark theme work at minimum window size',
    (tester) async {
      tester.view.physicalSize = const Size(960, 700);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final c = AppController(DemoGateway());
      addTearDown(c.shutdown);
      await c.initialize();
      await tester.pumpWidget(GullixApp(controller: c));
      await tester.pumpAndSettle();
      expect(find.textContaining('交互演示模式'), findsOneWidget);
      expect(tester.takeException(), isNull);
      await tester.tap(find.byTooltip('服务').first);
      await tester.pumpAndSettle();
      await tester.tap(find.textContaining('我发布的服务').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('发布本地服务').first);
      await tester.pumpAndSettle();
      await tester.tap(find.text('发布服务'));
      await tester.pump();
      expect(find.text('端口范围为 1–65535'), findsOneWidget);
      final fields = find.byType(TextFormField);
      await tester.enterText(fields.at(0), '测试服务');
      await tester.enterText(fields.at(2), '8080');
      await tester.tap(find.text('发布服务'));
      await tester.pumpAndSettle();
      expect(find.text('测试服务'), findsOneWidget);
      await tester.tap(find.byTooltip('切换明暗主题'));
      await tester.pumpAndSettle();
      expect(c.theme, 'dark');
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
      await tester.runAsync(c.shutdown);
    },
  );
  testWidgets(
    'authorize-only saves trust without needing an address; lighthouse panel is read only',
    (tester) async {
      tester.view.physicalSize = const Size(960, 700);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final c = AppController(DemoGateway());
      addTearDown(c.shutdown);
      await c.initialize();
      final count = c.snapshot.devices.length;
      await tester.pumpWidget(GullixApp(controller: c));
      await tester.pumpAndSettle();
      await tester.tap(find.text('添加设备').first);
      await tester.pumpAndSettle();
      final publicKey = find.widgetWithText(TextFormField, '对方公钥（加入本机信任）');
      await tester.ensureVisible(publicKey);
      await tester.pumpAndSettle();
      await tester.enterText(publicKey, 'c' * 64);
      expect(
        tester.widget<TextFormField>(publicKey).controller!.text,
        'c' * 64,
      );
      tester.testTextInput.hide();
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.text('仅授权，等待对方'));
      await tester.tap(
        find.ancestor(
          of: find.text('仅授权，等待对方'),
          matching: find.byType(TextButton),
        ),
      );
      await tester.pumpAndSettle();
      expect(c.snapshot.trusted.containsKey('c' * 64), isTrue);
      expect(c.snapshot.devices.length, count);
      expect(c.activities.any((a) => a.message.contains('已授权对方')), isTrue);
      await tester.tap(find.byTooltip('设置').first);
      await tester.pumpAndSettle();
      await tester.ensureVisible(find.text('查看自动调度'));
      await tester.tap(find.text('查看自动调度'));
      await tester.pumpAndSettle();
      expect(find.text('灯塔自动调度'), findsOneWidget);
      expect(find.byType(TextField), findsNothing);
      expect(find.text('保存'), findsNothing);
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
      await tester.runAsync(c.shutdown);
    },
  );
  testWidgets(
    'independent trust form and TUN consent are explicit and reversible',
    (tester) async {
      tester.view.physicalSize = const Size(960, 700);
      tester.view.devicePixelRatio = 1;
      addTearDown(tester.view.resetPhysicalSize);
      addTearDown(tester.view.resetDevicePixelRatio);
      final c = AppController(DemoGateway());
      addTearDown(c.shutdown);
      await c.initialize();
      await tester.pumpWidget(GullixApp(controller: c));
      await tester.pumpAndSettle();
      await tester.tap(find.byTooltip('设备').first);
      await tester.pumpAndSettle();
      expect(find.text('先互相信任，再开始连接'), findsOneWidget);
      final count = c.snapshot.devices.length;
      await tester.tap(find.text('添加信任节点').first);
      await tester.pumpAndSettle();
      await tester.enterText(find.byType(TextFormField).first, 'GX1-invalid');
      await tester.tap(find.text('添加信任'));
      await tester.pumpAndSettle();
      expect(find.text('请输入完整的 64 位设备公钥'), findsOneWidget);
      await tester.enterText(find.byType(TextFormField).first, 'c' * 64);
      await tester.enterText(find.byType(TextFormField).at(1), 'panda 的笔记本');
      await tester.tap(find.text('添加信任'));
      await tester.pumpAndSettle();
      expect(c.snapshot.trusted['c' * 64], 'panda 的笔记本');
      expect(c.snapshot.devices.length, count);
      await tester.tap(find.byTooltip('设置').first);
      await tester.pumpAndSettle();
      final switchFinder = find.descendant(
        of: find
            .ancestor(of: find.text('TUN 模式组网'), matching: find.byType(Row))
            .first,
        matching: find.byType(Switch),
      );
      await tester.ensureVisible(switchFinder);
      await tester.tap(switchFinder);
      await tester.pumpAndSettle();
      expect(find.text('开启 TUN 模式组网？'), findsOneWidget);
      expect(c.snapshot.tunEnabled, isFalse);
      await tester.tap(find.text('确认'));
      await tester.pumpAndSettle();
      expect(c.snapshot.tunEnabled, isTrue);
      expect(c.snapshot.devices.every((d) => d.tun.isEmpty), isTrue);
      await tester.ensureVisible(switchFinder);
      await tester.tap(switchFinder);
      await tester.pumpAndSettle();
      expect(c.snapshot.tunEnabled, isFalse);
      expect(c.snapshot.devices.length, count);
      expect(tester.takeException(), isNull);
      await tester.pumpWidget(const SizedBox());
      await tester.runAsync(c.shutdown);
    },
  );
}
