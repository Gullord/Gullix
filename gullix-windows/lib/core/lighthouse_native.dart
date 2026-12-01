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
  String get dataDirectory;
  List<LighthouseStatus>? get lighthousePoolOverride;
  final Map<String, LighthouseHealth> _health = {};
  String? _selectedKey;
  final List<LighthouseStatus> _lighthouseStatuses = [];
  List<LighthouseStatus> get lighthouseStatuses =>
      List.unmodifiable(_lighthouseStatuses);
  bool _probingLighthouses = false;
  DateTime _lastLighthouseProbe = DateTime(2000),
      _lastPoolFetch = DateTime(2000);
  Future<void> loadLighthouseConfiguration() async {
    // Previous hand-written lighthouses.txt is intentionally no longer used.
    _lighthouseStatuses.clear();
    _health.clear();
    _selectedKey = null;
    _pool = List.of(lighthousePoolOverride ?? _officialLighthouses);
    _lastLighthouseProbe = DateTime(2000);
    _lastPoolFetch = DateTime(2000);
  }

  List<LighthouseStatus> _pool = List.of(_officialLighthouses);

  List<LighthouseStatus> _parseLighthouses(List<dynamic> entries) {
    if (entries.length > 8) throw const FormatException('灯塔数量无效');
    final keys = <String>{};
    return entries.map((entry) {
      final name = entry['name'] as String;
      final address = entry['address'] as String;
      final key = entry['publicKey'] as String;
      final relay = entry['managedRelay'] as bool? ?? false;
      final endpoint = Uri.tryParse('udp://$address');
      if (name.trim().isEmpty ||
          utf8.encode(name).length > 192 ||
          name.contains(RegExp(r'[|=\r\n\x00]')) ||
          !RegExp(r'^[a-f0-9]{64}$').hasMatch(key) ||
          !keys.add(key) ||
          endpoint == null ||
          endpoint.host.isEmpty ||
          !endpoint.hasPort ||
          endpoint.port < 1 ||
          endpoint.port > 65535 ||
          endpoint.userInfo.isNotEmpty ||
          endpoint.path.isNotEmpty ||
          endpoint.hasQuery ||
          endpoint.hasFragment ||
          address.contains(RegExp(r'[\s/\\@]'))) {
        throw const FormatException('灯塔目录数据无效');
      }
      return LighthouseStatus(
        name: name,
        address: address,
        publicKey: key,
        managedRelay: relay,
      );
    }).toList();
  }

  Future<void> _fetchLighthousePool() async {
    if (DateTime.now().difference(_lastPoolFetch).inMinutes < 10) return;
    _lastPoolFetch = DateTime.now();
    if (lighthousePoolOverride != null) {
      _pool = List.of(lighthousePoolOverride!);
      return;
    }
    final http = HttpClient()..connectionTimeout = const Duration(seconds: 4);
    try {
      final req = await http
          .getUrl(Uri.https('2t2t.top', '/api/lighthouses'))
          .timeout(const Duration(seconds: 5));
      final res = await req.close().timeout(const Duration(seconds: 5));
      if (res.statusCode != 200) return;
      final body = await res
          .transform(utf8.decoder)
          .join()
          .timeout(const Duration(seconds: 4));
      if (body.length > 16384) return;
      final json = jsonDecode(body) as Map<String, dynamic>;
      _pool = _parseLighthouses(json['lighthouses'] as List);
    } catch (_) {
      /* Retain verified HTTPS discovery results or bundled public keys. */
    } finally {
      http.close(force: true);
    }
  }

  Future<void> maintainLighthouses(String ownKey) async {
    if (_probingLighthouses ||
        DateTime.now().difference(_lastLighthouseProbe).inSeconds < 15) {
      return;
    }
    _probingLighthouses = true;
    try {
      await _fetchLighthousePool();
      // Migrate old custom pools: remove only discovery-role trust entries.
      final config = await api.getCoreConfig(rpc.GetCoreConfigRequest());
      final previousPool = config.data.whitelist.entries
          .where((e) => e.value.startsWith('@lighthouse:'))
          .map(
            (e) =>
                LighthouseStatus(name: e.value, address: '', publicKey: e.key),
          );
      for (final old in previousPool.where(
        (l) => !_pool.any((n) => n.publicKey == l.publicKey),
      )) {
        try {
          await api.disconnectInfoByName(
            rpc.GetInfoByNameRequest(name: old.publicKey),
            options: CallOptions(timeout: const Duration(seconds: 4)),
          );
          await api.trustPeer(
            rpc.TrustPeerRequest(publicKey: old.publicKey, remove: true),
            options: CallOptions(timeout: const Duration(seconds: 4)),
          );
        } catch (_) {}
      }
      final targets = List<LighthouseStatus>.of(_pool);
      _lighthouseStatuses
        ..clear()
        ..addAll(
          targets.map(
            (l) => LighthouseStatus(
              name: l.name,
              address: l.address,
              publicKey: l.publicKey,
              state: 'connecting',
            ),
          ),
        );
      await Future.wait(
        targets.map((target) async {
          String state = 'unreachable';
          int? latency;
          try {
            var peers = await api.getAllConnections(
              rpc.GetAllConnectionsRequest(),
              options: CallOptions(timeout: const Duration(seconds: 4)),
            );
            final exists = peers.list.any(
              (p) =>
                  p.publicKey == target.publicKey &&
                  p.status.toLowerCase() == 'online',
            );
            final previous = config.data.whitelist[target.publicKey];
            if (previous != null && !previous.startsWith('@lighthouse:')) {
              throw StateError('灯塔公钥已作为普通设备信任');
            }
            final prefix = target.managedRelay
                ? '@lighthouse: [relay] '
                : '@lighthouse: ';
            final label =
                prefix +
                target.name.replaceFirst(RegExp(r'^(\[relay\] )+'), '');
            if (previous != label) {
              final trust = await api.trustPeer(
                rpc.TrustPeerRequest(publicKey: target.publicKey, label: label),
                options: CallOptions(timeout: const Duration(seconds: 4)),
              );
              if (!trust.success) throw StateError('灯塔公钥授权失败');
            }
            try {
              final connect = await api.connect(
                rpc.ConnectRequest(
                  target: target.address,
                  discoveryPublicKey: target.publicKey,
                ),
                options: CallOptions(timeout: const Duration(seconds: 17)),
              );
              if (!connect.success) throw StateError(connect.message);
            } on GrpcError catch (e) {
              if (e.code != StatusCode.unimplemented) rethrow;
              if (!exists) {
                final connect = await api.directConnect(
                  rpc.DirectConnectRequest(addr: target.address),
                  options: CallOptions(timeout: const Duration(seconds: 17)),
                );
                if (!connect.success) throw StateError(connect.message);
              }
            }
            if (!exists) {
              peers = await api.getAllConnections(
                rpc.GetAllConnectionsRequest(),
                options: CallOptions(timeout: const Duration(seconds: 4)),
              );
            }
            // Never accept a responding endpoint whose Ed25519 identity differs.
            if (!peers.list.any((p) => p.publicKey == target.publicKey)) {
              throw StateError('灯塔身份不匹配');
            }
            state = 'unresponsive';
            final watch = Stopwatch()..start();
            final response = await api.getInfoConnections(
              rpc.GetInfoByNameRequest(name: target.publicKey),
              options: CallOptions(timeout: const Duration(seconds: 4)),
            );
            watch.stop();
            if (!response.success || !response.list.contains(ownKey)) {
              throw StateError('灯塔未确认本机注册');
            }
            state = 'available';
            latency = watch.elapsedMilliseconds;
          } catch (_) {
            /* A lighthouse failure must not disconnect the local core. */
          }
          final health = _health.putIfAbsent(
            target.publicKey,
            LighthouseHealth.new,
          );
          health.record(state == 'available' ? latency : null);
          final i = _lighthouseStatuses.indexWhere(
            (l) => l.publicKey == target.publicKey,
          );
          if (i >= 0) {
            _lighthouseStatuses[i] = LighthouseStatus(
              name: target.name,
              address: target.address,
              publicKey: target.publicKey,
              state: state,
              latencyMs: latency,
              checkedAt: DateTime.now(),
              stabilityScore: health.score,
              successRate: health.successRate,
            );
          }
        }),
      );
      final available = _lighthouseStatuses.where((l) => l.available).toList()
        ..sort((a, b) => a.stabilityScore!.compareTo(b.stabilityScore!));
      final current = available
          .where((l) => l.publicKey == _selectedKey)
          .firstOrNull;
      if (available.isEmpty) {
        _selectedKey = null;
      } else if (current == null ||
          (_health[available.first.publicKey]!.consecutiveSuccesses >= 2 &&
              available.first.stabilityScore! < current.stabilityScore! * .8)) {
        _selectedKey = available.first.publicKey;
      }
      for (var i = 0; i < _lighthouseStatuses.length; i++) {
        final l = _lighthouseStatuses[i];
        _lighthouseStatuses[i] = LighthouseStatus(
          name: l.name,
          address: l.address,
          publicKey: l.publicKey,
          state: l.state,
          latencyMs: l.latencyMs,
          checkedAt: l.checkedAt,
          stabilityScore: l.stabilityScore,
          successRate: l.successRate,
          selected: l.publicKey == _selectedKey,
        );
      }
    } catch (_) {
      _lighthouseStatuses.clear();
    } finally {
      _lastLighthouseProbe = DateTime.now();
      _probingLighthouses = false;
    }
  }
}
