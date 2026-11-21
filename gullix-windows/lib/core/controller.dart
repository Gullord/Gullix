import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'models.dart';

class Activity {
  Activity(this.message, {this.error = false}) : time = DateTime.now();
  final String message;
  final bool error;
  final DateTime time;
}

class AppController extends ChangeNotifier {
  AppController(this.gateway);
  final CoreGateway gateway;
  CoreSnapshot snapshot = const CoreSnapshot();
  bool loading = true, connected = false, busy = false;
  String get lighthouseLabel => !connected
      ? '灯塔 · 等待核心'
      : snapshot.bestLighthouse != null
      ? '灯塔 · 发现可用'
      : snapshot.lighthouses.any((l) => l.state == 'connecting')
      ? '灯塔 · 连接中'
      : '灯塔 · 暂不可用';
  String? error;
  double up = 0, down = 0;
  final List<double> history = List.filled(45, 0, growable: true);
  final List<Activity> activities = [];
  final Set<String> favorites = {};
  String theme = 'light', language = 'zh';
  bool get english => language == 'en';
  List<PeerHistory> connections = const [];
  String tr(String chinese, String english) => this.english ? english : chinese;
  Future<void> setLanguage(String value) async {
    language = value == 'en' ? 'en' : 'zh';
    notifyListeners();
    await _prefs?.setString('language', language);
  }

  bool closeToTray = true, autoStart = false;
  SharedPreferences? _prefs;
  Timer? _poll;
  StreamSubscription<CoreEvent>? _subscription;
  bool _disposed = false, _refreshing = false;
  Future<void> initialize() async {
    try {
      _prefs = await SharedPreferences.getInstance();
      theme = _prefs!.getString('theme') ?? 'light';
      language = _prefs!.getString('language') == 'en' ? 'en' : 'zh';
      closeToTray = _prefs!.getBool('closeToTray') ?? true;
      autoStart = _prefs!.getBool('autoStart') ?? false;
      favorites.addAll(_prefs!.getStringList('favorites') ?? []);
      await gateway.discover();
      _subscription = gateway.events.listen((e) {
        if (e.up != null) {
          up = e.up!;
          down = e.down ?? 0;
          history.removeAt(0);
          history.add(down);
        }
        if (e.message.isNotEmpty) addActivity(e.message, error: e.error);
        if (!_disposed) notifyListeners();
      });
      await refresh();
      _poll = Timer.periodic(const Duration(seconds: 4), (_) => refresh());
    } catch (e) {
      error = readableError(e);
    } finally {
      loading = false;
      notifyListeners();
    }
  }

  Future<void> refresh() async {
    if (_refreshing || busy || _disposed) return;
    _refreshing = true;
    try {
      final next = await gateway.refresh();
      snapshot = next;
      try {
        connections = await gateway.connectionHistory(next);
      } on Exception {
        connections = const [];
      }
      final was = connected;
      connected = true;
      error = null;
      if (!was) addActivity(gateway.demo ? '已进入交互演示，所有设备和流量均为示例' : '已连接本地核心');
    } catch (e) {
      if (connected) addActivity('与本地核心的连接已断开', error: true);
      connected = false;
      up = 0;
      down = 0;
      error = readableError(e);
    } finally {
      _refreshing = false;
      if (!_disposed) notifyListeners();
    }
  }

  Future<String?> run(Future<void> Function() task, {String? success}) async {
    if (busy) return '另一个操作正在进行，请稍候';
    busy = true;
    notifyListeners();
    String? failure;
    try {
      await task();
      if (success != null) addActivity(success);
    } catch (e) {
      failure = readableError(e);
      addActivity(failure, error: true);
    } finally {
      busy = false;
      await refresh();
      if (!_disposed) notifyListeners();
    }
    return failure;
  }

  void addActivity(String text, {bool error = false}) {
    activities.insert(0, Activity(text, error: error));
    if (activities.length > 200) activities.removeLast();
  }

  void favorite(String key) {
    if (!favorites.add(key)) favorites.remove(key);
    _prefs?.setStringList('favorites', favorites.toList());
    notifyListeners();
  }

  Future<void> setTheme(String value) async {
    theme = value;
    notifyListeners();
    await _prefs?.setString('theme', value);
  }

  Future<void> setCloseToTray(bool value) async {
    closeToTray = value;
    notifyListeners();
    await _prefs?.setBool('closeToTray', value);
  }

  Future<void> setAutoStart(bool value) async {
    autoStart = value;
    notifyListeners();
    await _prefs?.setBool('autoStart', value);
  }

  static String readableError(Object e) {
    final s = e.toString();
    if (s.contains('未授权的公钥') || s.contains('设备尚未授权')) {
      final key = RegExp(r'未授权的公钥代号 ([a-f0-9]{64})').firstMatch(s)?.group(1);
      final side = s.contains('(remote)') ? '对方设备拒绝连接' : '设备授权未完成';
      return '$side：${key == null ? "双方尚未互相信任" : "公钥 $key 未被接收方信任"}。请在双方设备分别添加对方的完整设备公钥，选择“仅授权，等待对方”，完成后重试。已保存的本机授权会保留；灯塔不能替设备授权。';
    }
    if (s.contains('UNAUTHENTICATED') || s.contains('code: 16')) {
      return '本地身份验证失败，请检查当前数据目录与通信密钥';
    }
    if (s.contains('Permission') ||
        s.contains('权限') ||
        s.contains('Access is denied')) {
      return '操作权限不足，请检查数据目录权限；虚拟组网还需要管理员权限和 Wintun';
    }
    if (s.contains('SocketException') ||
        s.contains('UNAVAILABLE') ||
        s.contains('code: 14')) {
      return '核心尚未启动或暂时不可用，可尝试启动核心';
    }
    return s.replaceFirst(RegExp(r'^(Exception|Bad state|StateError): '), '');
  }

  Future<void> shutdown() async {
    if (_disposed) return;
    _disposed = true;
    _poll?.cancel();
    await _subscription?.cancel();
    await gateway.dispose();
  }

  @override
  void dispose() {
    unawaited(shutdown());
    super.dispose();
  }
}
