import 'dart:async';
import 'dart:convert';
import 'dart:developer' as developer;
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

import 'release.dart';

enum DiagnosticCode {
  appStart('app_start'),
  flutterException('flutter_exception'),
  unhandledException('unhandled_exception'),
  coreError('core_error'),
  coreExit('core_exit'),
  coreDisconnect('core_disconnect'),
  operationFailure('operation_failure');

  const DiagnosticCode(this.wireName);
  final String wireName;
}

class ErrorDiagnostics {
  ErrorDiagnostics({http.Client Function()? createClient, Uri? endpoint})
    : _createClient = createClient ?? http.Client.new,
      _endpoint = endpoint ?? _defaultEndpoint;

  static const enabledKey = 'errorDiagnostics.enabled';
  static const _queueKey = 'errorDiagnostics.pending.v1';
  static final _defaultEndpoint = Uri.https(
    '2t2t.top',
    '/api/diagnostics/errors',
  );
  static final _dartFrame = RegExp(
    r'package:gullix_desktop/([a-zA-Z0-9_/]+\.dart:[1-9][0-9]{0,6}):',
  );
  static final _location = RegExp(
    r'^(?:[a-zA-Z0-9_-]+/)*[a-zA-Z0-9_]+\.(?:go|dart):[1-9][0-9]{0,6}$',
  );
  static final _id = RegExp(r'^[0-9a-f]{32}$');
  static final _version = RegExp(r'^\d{1,6}\.\d{1,6}\.\d{1,6}$');
  static final _codes = {for (final c in DiagnosticCode.values) c.wireName: c};
  static const _maxPending = 40;
  static const _maxAge = Duration(days: 1);

  final http.Client Function() _createClient;
  final Uri _endpoint;
  final _pending = <Map<String, Object>>[];
  final _recent = <(DiagnosticCode, String), DateTime>{};
  final _awaitingIdentity = <String>{};
  final _random = Random.secure();
  SharedPreferences? _preferences;
  Future<void> _writes = Future.value();
  http.Client? _active;
  Timer? _retry;
  int _delay = 5;
  bool _enabled = false;
  bool _identityReady = false;
  String _publicKey = '';
  String _account = '';
  bool get enabled => _enabled;

  void setDeviceIdentity({required String publicKey, required String account}) {
    _publicKey = RegExp(r'^[a-f0-9]{64}$').hasMatch(publicKey) ? publicKey : '';
    _account = RegExp(r'^[a-z][a-z0-9_]{2,31}$').hasMatch(account)
        ? account
        : '';
    _identityReady = true;
    var changed = false;
    for (final event in _pending) {
      if (!_awaitingIdentity.remove(event['id'])) continue;
      if (_publicKey.isNotEmpty) {
        event['publicKey'] = _publicKey;
        changed = true;
      }
      if (_account.isNotEmpty) {
        event['account'] = _account;
        changed = true;
      }
    }
    if (changed) unawaited(_save());
    unawaited(_flush());
  }

  void initialize(SharedPreferences preferences) {
    _preferences = preferences;
    _enabled = !kIsWeb && (preferences.getBool(enabledKey) ?? true);
    if (!_enabled) return;
    for (final saved in preferences.getStringList(_queueKey) ?? const []) {
      try {
        final row = jsonDecode(saved);
        if (row is! Map<String, dynamic>) continue;
        final id = row['id'];
        final time = row['occurredAt'];
        final location = row['location'];
        final code = _codes[row['code']];
        final version = row['version'];
        if (id is String &&
            _id.hasMatch(id) &&
            time is int &&
            code != null &&
            location is String &&
            (location.isEmpty || _validLocation(location)) &&
            version is String &&
            _version.hasMatch(version) &&
            row['platform'] == defaultTargetPlatform.name) {
          _pending.add(
            _event(
              id,
              time,
              code,
              location,
              version: version,
              publicKey: row['publicKey'] is String
                  ? row['publicKey'] as String
                  : '',
              account: row['account'] is String ? row['account'] as String : '',
            ),
          );
        }
      } on FormatException {
        continue;
      }
      if (_pending.length == _maxPending) break;
    }
    _prune();
    unawaited(_save());
    unawaited(_flush());
  }

  Future<void> setEnabled(bool value) async {
    final preferences = _preferences;
    if (preferences == null || kIsWeb) return;
    _enabled = value;
    if (!value) {
      _retry?.cancel();
      _retry = null;
      final active = _active;
      _active = null;
      active?.close();
      _pending.clear();
      _awaitingIdentity.clear();
      _recent.clear();
      _delay = 5;
    }
    await _save();
  }

  void record(
    DiagnosticCode code, {
    Object? error,
    StackTrace? stack,
    String? source,
  }) {
    developer.log(
      code.wireName,
      name: 'gullix.diagnostics',
      level: 1000,
      error: error,
      stackTrace: stack,
    );
    if (!_enabled) return;

    final candidate = source ?? _dartFrame.firstMatch('$stack')?.group(1) ?? '';
    final location = _validLocation(candidate) ? candidate : '';
    final now = DateTime.now();
    _recent.removeWhere((_, time) => now.difference(time).inSeconds >= 60);
    final key = (code, location);
    if (_recent.containsKey(key)) return;
    if (_recent.length == 100) _recent.remove(_recent.keys.first);
    _recent[key] = now;
    _prune();
    if (_pending.length == _maxPending) {
      _awaitingIdentity.remove(_pending.removeAt(0)['id']);
    }
    final id = List.generate(
      16,
      (_) => _random.nextInt(256).toRadixString(16).padLeft(2, '0'),
    ).join();
    if (!_identityReady) _awaitingIdentity.add(id);
    _pending.add(_event(id, now.millisecondsSinceEpoch, code, location));
    unawaited(_save());
    unawaited(_flush());
  }

  static bool _validLocation(String value) =>
      value.length <= 120 && _location.hasMatch(value);

  Map<String, Object> _event(
    String id,
    int time,
    DiagnosticCode code,
    String location, {
    String version = gullixVersion,
    String publicKey = '',
    String account = '',
  }) => {
    'id': id,
    'occurredAt': time,
    'code': code.wireName,
    'location': location,
    'version': '.'.allMatches(version).length == 1 ? '$version.0' : version,
    'platform': defaultTargetPlatform.name,
    if ((publicKey.isNotEmpty ? publicKey : _publicKey).isNotEmpty)
      'publicKey': publicKey.isNotEmpty ? publicKey : _publicKey,
    if ((account.isNotEmpty ? account : _account).isNotEmpty)
      'account': account.isNotEmpty ? account : _account,
  };

  void _prune() {
    final cutoff = DateTime.now().subtract(_maxAge).millisecondsSinceEpoch;
    _pending.removeWhere((row) {
      if ((row['occurredAt'] as int) >= cutoff) return false;
      _awaitingIdentity.remove(row['id']);
      return true;
    });
  }

  Future<void> _save() {
    final preferences = _preferences;
    if (preferences == null) return Future.value();
    _writes = _writes.then((_) async {
      try {
        await preferences.setBool(enabledKey, _enabled);
        if (_enabled && _pending.isNotEmpty) {
          await preferences.setStringList(
            _queueKey,
            _pending.map(jsonEncode).toList(),
          );
        } else {
          await preferences.remove(_queueKey);
        }
      } on Exception catch (error, stack) {
        developer.log(
          'Could not save diagnostic settings or queue',
          name: 'gullix.diagnostics',
          level: 900,
          error: error,
          stackTrace: stack,
        );
      }
    });
    return _writes;
  }

  Future<void> _flush() async {
    if (!_enabled || !_identityReady || _active != null || _retry != null) {
      return;
    }
    _prune();
    if (_pending.isEmpty) return;
    final client = _active = _createClient();
    try {
      while (_enabled && _pending.isNotEmpty) {
        final event = _pending.first;
        final request = http.Request('POST', _endpoint)
          ..followRedirects = false
          ..headers['Content-Type'] = 'application/json'
          ..body = jsonEncode(event);
        final status = await client
            .send(request)
            .then((response) async {
              await response.stream.drain<void>();
              return response.statusCode;
            })
            .timeout(const Duration(seconds: 5));
        if (!identical(_active, client)) return;
        if (status == 429 || status == 404 || status == 405 || status >= 500) {
          _scheduleRetry(status == 429 ? 60 : _delay);
          return;
        }
        _pending.remove(event);
        _delay = 5;
        unawaited(_save());
      }
    } on Exception {
      if (identical(_active, client)) _scheduleRetry(_delay);
    } finally {
      client.close();
      if (identical(_active, client)) _active = null;
    }
  }

  void _scheduleRetry(int seconds) {
    if (!_enabled) return;
    _delay = min(_delay * 2, 300);
    _retry = Timer(Duration(seconds: seconds), () {
      _retry = null;
      unawaited(_flush());
    });
  }
}
