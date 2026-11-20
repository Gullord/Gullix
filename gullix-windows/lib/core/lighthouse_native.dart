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

  List<LighthouseStatus> _parseLighthouses(String text) {
    final result = <LighthouseStatus>[];
    for (final line
        in text.split('\n').map((s) => s.trim()).where((s) => s.isNotEmpty)) {
      final fields = line.split('|').map((s) => s.trim()).toList();
      if (fields.length != 3 ||
          fields[0].isEmpty ||
          fields[0].length > 64 ||
          !RegExp(r'^[a-f0-9]{64}$').hasMatch(fields[2])) {
        throw StateError('每行填写：灯塔名称 | 主机:UDP端口 | 64位小写公钥');
      }
      final u = Uri.tryParse('udp://${fields[1]}');
      if (u == null ||
          u.host.isEmpty ||
          !u.hasPort ||
          u.port < 1 ||
          u.port > 65535 ||
          u.userInfo.isNotEmpty ||
          u.path.isNotEmpty ||
          u.hasQuery ||
          u.hasFragment ||
          fields[1].contains(RegExp(r'[\s/\\]'))) {
        throw StateError('灯塔地址须为 host:port 或 [IPv6]:port，不加协议前缀');
      }
      if (result.any((l) => l.publicKey == fields[2])) {
        throw StateError('灯塔公钥不能重复');
      }
      result.add(
        LighthouseStatus(
          name: fields[0],
          address: fields[1],
          publicKey: fields[2],
        ),
      );
    }
    if (result.length > 8) throw StateError('最多同时配置 8 座灯塔');
    return result;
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
      final entries = (json['lighthouses'] as List)
          .map((v) => '${v['name']} | ${v['address']} | ${v['publicKey']}')
          .join('\n');
      final parsed = _parseLighthouses(entries);
      if (parsed.isNotEmpty) _pool = parsed;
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
            final trust = await api.trustPeer(
              rpc.TrustPeerRequest(
                publicKey: target.publicKey,
                label: '@lighthouse: ${target.name}',
              ),
              options: CallOptions(timeout: const Duration(seconds: 4)),
            );
            if (!trust.success) throw StateError('灯塔公钥授权失败');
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
