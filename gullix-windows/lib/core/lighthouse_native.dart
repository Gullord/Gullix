part of 'gateway_native.dart';

const _officialLighthouses = [
  LighthouseStatus(
    name: 'Gullix 灯塔 01',
    address: '2t2t.top:5504',
    publicKey:
        '460d67711a316388394855f0eb6d8c8e9903eefa20909935361b5afebdb077d3',
  ),
];

mixin LighthouseManagement {
  rpc.CoreEngineClient get api;
  List<LighthouseStatus>? get lighthousePoolOverride;
  static const _settingsKey = 'lighthouseSettings';
  static CallOptions get _shortCall =>
      CallOptions(timeout: const Duration(seconds: 4));
  final Map<String, LighthouseHealth> _health = {};
  final Map<String, String> _addresses = {};
  String? _selectedKey;
  List<LighthouseStatus> _lighthouseStatuses = [];
  List<LighthouseStatus> get lighthouseStatuses =>
      List.unmodifiable(_lighthouseStatuses);
  bool _probingLighthouses = false;
  int _modeRevision = 0;
  DateTime? _lastLighthouseProbe, _lastPoolFetch;
  List<LighthouseStatus> _pool = _officialLighthouses;
  LighthouseStatus? _custom;
  bool _useCustom = false;

  LighthouseStatus? get customLighthouse => _custom;
  bool get usesCustomLighthouse => _useCustom;

  Future<void> loadLighthouseConfiguration() async {
    final prefs = await SharedPreferences.getInstance();
    _custom = null;
    _useCustom = false;
    try {
      final stored = prefs.getString(_settingsKey);
      if (stored != null) {
        final values = jsonDecode(stored) as Map<String, dynamic>;
        final entry = _readEntry(values, managedRelay: true);
        _custom = entry;
        _useCustom = values['useCustom'] == true;
      }
    } catch (_) {
      // A missing or damaged preference starts in automatic mode.
    }
    _pool = lighthousePoolOverride ?? _officialLighthouses;
    _addresses.clear();
    _lastPoolFetch = null;
    _resetLighthouseHealth();
  }

  Future<void> configureLighthouse({
    required bool useCustom,
    LighthouseStatus? custom,
  }) async {
    final entry = custom ?? _custom;
    if (useCustom && (entry == null || !_validEntry(entry))) {
      throw const FormatException('灯塔地址、名称或公钥无效');
    }
    final prefs = await SharedPreferences.getInstance();
    final saved = await prefs.setString(
      _settingsKey,
      jsonEncode({
        'useCustom': useCustom,
        if (entry != null) ...{
          'name': entry.name,
          'address': entry.address,
          'publicKey': entry.publicKey,
        },
      }),
    );
    if (!saved) throw StateError('无法保存灯塔设置');
    _custom = entry == null
        ? null
        : LighthouseStatus(
            name: entry.name,
            address: entry.address,
            publicKey: entry.publicKey,
            managedRelay: true,
          );
    _useCustom = useCustom;
    _resetLighthouseHealth();
  }

  void _resetLighthouseHealth() {
    _modeRevision++;
    _lighthouseStatuses = [];
    _health.clear();
    _selectedKey = null;
    _lastLighthouseProbe = null;
  }

  bool _validEntry(LighthouseStatus entry) =>
      entry.validEndpoint && utf8.encode(entry.name).length <= 192;

  LighthouseStatus _readEntry(Map<String, dynamic> data, {bool? managedRelay}) {
    final entry = LighthouseStatus(
      name: data['name'] as String,
      address: data['address'] as String,
      publicKey: data['publicKey'] as String,
      managedRelay: managedRelay ?? (data['managedRelay'] as bool? ?? false),
      community: data['community'] as bool? ?? false,
    );
    if (!_validEntry(entry)) throw const FormatException('灯塔信息无效');
    return entry;
  }

  Future<void> _fetchLighthousePool(int revision) async {
    final last = _lastPoolFetch;
    if (lighthousePoolOverride != null ||
        (last != null && DateTime.now().difference(last).inSeconds < 60)) {
      return;
    }
    _lastPoolFetch = DateTime.now();
    final http = HttpClient()..connectionTimeout = const Duration(seconds: 4);
    try {
      final req = await http
          .getUrl(Uri.https('2t2t.top', '/api/lighthouses'))
          .timeout(const Duration(seconds: 5));
      req.followRedirects = false;
      req.headers.set('X-Gullix-Community-Lighthouses', '1');
      final res = await req.close().timeout(const Duration(seconds: 5));
      if (res.statusCode != 200) return;
      final body = await res
          .transform(utf8.decoder)
          .join()
          .timeout(const Duration(seconds: 4));
      if (body.length > 16384) return;
      final json = jsonDecode(body) as Map<String, dynamic>;
      final entries = json['lighthouses'] as List;
      if (entries.length > 8) return;
      final pool = entries
          .map((entry) => _readEntry(entry as Map<String, dynamic>))
          .toList();
      if (pool.map((entry) => entry.publicKey).toSet().length != pool.length) {
        return;
      }
      if (revision == _modeRevision) _pool = pool;
    } catch (_) {
      // Keep the last verified directory while HTTPS is unavailable.
    } finally {
      http.close(force: true);
    }
  }

  Future<void> maintainLighthouses(String ownKey) async {
    final last = _lastLighthouseProbe;
    if (_probingLighthouses ||
        (last != null && DateTime.now().difference(last).inSeconds < 15)) {
      return;
    }
    _probingLighthouses = true;
    final revision = _modeRevision;
    final core = api;
    bool current() => revision == _modeRevision;
    try {
      if (!_useCustom) await _fetchLighthousePool(revision);
      if (!current()) return;
      final targets = _useCustom ? [_custom!] : _pool;
      final config = await core.getCoreConfig(
        rpc.GetCoreConfigRequest(),
        options: _shortCall,
      );
      if (!current() || !config.success || config.data.publicKey != ownKey) {
        return;
      }
      for (final old in config.data.whitelist.entries) {
        if (!current()) return;
        if (!old.value.startsWith('@lighthouse:') ||
            targets.any((entry) => entry.publicKey == old.key)) {
          continue;
        }
        final disconnected = await core.disconnectInfoByName(
          rpc.GetInfoByNameRequest(name: old.key),
          options: _shortCall,
        );
        if (!disconnected.success || !current()) return;
        final removed = await core.trustPeer(
          rpc.TrustPeerRequest(publicKey: old.key, remove: true),
          options: _shortCall,
        );
        if (!removed.success) return;
        _addresses.remove(old.key);
      }
      _lighthouseStatuses = [
        for (final target in targets)
          _lighthouseStatuses
                  .where((entry) => entry.publicKey == target.publicKey)
                  .firstOrNull ??
              LighthouseStatus(
                name: target.name,
                address: target.address,
                publicKey: target.publicKey,
                state: 'connecting',
              ),
      ];
      final results = await Future.wait(
        targets.map((target) async {
          var state = 'unreachable';
          int? latency;
          try {
            final key = target.publicKey;
            final previous = config.data.whitelist[key];
            if (key == ownKey ||
                (previous != null && !previous.startsWith('@lighthouse:'))) {
              throw StateError('灯塔公钥与本机或已信任的设备冲突');
            }
            final oldAddress = _addresses[key];
            if (oldAddress != null && oldAddress != target.address) {
              final response = await core.disconnectInfoByName(
                rpc.GetInfoByNameRequest(name: key),
                options: _shortCall,
              );
              if (!response.success) throw StateError('无法切换灯塔地址');
              if (!current()) return null;
            }
            final prefix = target.managedRelay
                ? (target.community
                      ? '@lighthouse: [relay] [community] '
                      : '@lighthouse: [relay] ')
                : '@lighthouse: ';
            final label =
                prefix +
                target.name.replaceFirst(
                  RegExp(r'^(\[(relay|community)\] )+'),
                  '',
                );
            if (previous != label) {
              final trust = await core.trustPeer(
                rpc.TrustPeerRequest(publicKey: key, label: label),
                options: _shortCall,
              );
              if (!trust.success) throw StateError('灯塔公钥授权失败');
            }
            if (!current()) return null;
            _addresses[key] = target.address;
            final connect = await core.connect(
              rpc.ConnectRequest(
                target: target.address,
                discoveryPublicKey: key,
              ),
              options: CallOptions(timeout: const Duration(seconds: 17)),
            );
            if (!connect.success) throw StateError(connect.message);
            if (!current()) return null;
            state = 'unresponsive';
            final watch = Stopwatch()..start();
            final response = await core.getInfoConnections(
              rpc.GetInfoByNameRequest(name: key),
              options: _shortCall,
            );
            if (!response.success || !response.list.contains(ownKey)) {
              throw StateError('灯塔未确认本机注册');
            }
            state = 'available';
            latency = watch.elapsedMilliseconds;
          } catch (_) {
            // A lighthouse failure leaves the local core running.
          }
          if (!current()) return null;
          final health = _health.putIfAbsent(
            target.publicKey,
            LighthouseHealth.new,
          );
          health.record(latency);
          return LighthouseStatus(
            name: target.name,
            address: target.address,
            publicKey: target.publicKey,
            state: state,
            latencyMs: latency,
            checkedAt: DateTime.now(),
            stabilityScore: health.score,
            successRate: health.successRate,
            managedRelay: target.managedRelay,
            community: target.community,
          );
        }),
      );
      if (!current()) return;
      final entries = results.nonNulls.toList();
      final available = entries.where((entry) => entry.available).toList()
        ..sort((a, b) => a.stabilityScore!.compareTo(b.stabilityScore!));
      final selected = available
          .where((entry) => entry.publicKey == _selectedKey)
          .firstOrNull;
      if (available.isEmpty) {
        _selectedKey = null;
      } else if (selected == null ||
          (_health[available.first.publicKey]!.consecutiveSuccesses >= 2 &&
              available.first.stabilityScore! <
                  selected.stabilityScore! * .8)) {
        _selectedKey = available.first.publicKey;
      }
      _lighthouseStatuses = [
        for (final entry in entries)
          LighthouseStatus(
            name: entry.name,
            address: entry.address,
            publicKey: entry.publicKey,
            state: entry.state,
            latencyMs: entry.latencyMs,
            checkedAt: entry.checkedAt,
            stabilityScore: entry.stabilityScore,
            successRate: entry.successRate,
            selected: entry.publicKey == _selectedKey,
            managedRelay: entry.managedRelay,
            community: entry.community,
          ),
      ];
    } catch (_) {
      if (current()) _lighthouseStatuses = [];
    } finally {
      if (current()) _lastLighthouseProbe = DateTime.now();
      _probingLighthouses = false;
    }
  }
}
