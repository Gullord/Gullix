part of 'app.dart';

class _NetworkMap extends StatefulWidget {
  const _NetworkMap({required this.controller});
  final AppController controller;
  @override
  State<_NetworkMap> createState() => _NetworkMapState();
}

class _NetworkMapState extends State<_NetworkMap> {
  NetworkTopology? graph;
  late String focus = widget.controller.snapshot.publicKey;
  late final Timer timer;
  int ringPage = 0;
  bool loading = false, failed = false;
  AppController get c => widget.controller;

  @override
  void initState() {
    super.initState();
    refresh();
    timer = Timer.periodic(const Duration(seconds: 15), (_) => refresh());
  }

  Future<void> refresh() async {
    if (loading) return;
    loading = true;
    try {
      final next = await c.gateway.topology();
      if (!mounted) return;
      setState(() {
        graph = next;
        failed = false;
        if (!next.peers.containsKey(focus) &&
            !next.peers.values.any((peers) => peers.contains(focus))) {
          focus = c.snapshot.publicKey;
          ringPage = 0;
        }
      });
    } catch (_) {
      if (mounted) setState(() => failed = true);
    } finally {
      loading = false;
    }
  }

  @override
  void dispose() {
    timer.cancel();
    super.dispose();
  }

  String label(String key) => key == c.snapshot.publicKey
      ? c.tr('本机', 'This device')
      : c.snapshot.devices
                .where((device) => device.key == key)
                .firstOrNull
                ?.name ??
            (key.length > 16
                ? '${key.substring(0, 8)}…${key.substring(key.length - 6)}'
                : key);

  String behavior(String value) => switch (value) {
    'endpoint_independent' => c.tr('端点无关', 'Endpoint-independent'),
    'address_dependent' => c.tr('地址相关', 'Address-dependent'),
    'address_and_port_dependent' => c.tr(
      '地址及端口相关',
      'Address- and port-dependent',
    ),
    _ => c.tr('未知', 'Unknown'),
  };

  Widget diagnostic(NatObservation? nat) {
    final time = nat?.checkedAt;
    if (nat == null || time == null) {
      return Text(c.tr('IPv4 NAT · 尚无探测结果', 'IPv4 NAT · Awaiting probe'));
    }
    final old = DateTime.now().difference(time) > const Duration(minutes: 6);
    final state = old
        ? c.tr('历史结果', 'Last known')
        : switch (nat.state) {
            'complete' => c.tr('已分类', 'Classified'),
            'unavailable' => c.tr('探测失败', 'Probe failed'),
            _ => c.tr('部分结果', 'Partial results'),
          };
    final localTime = MaterialLocalizations.of(
      context,
    ).formatTimeOfDay(TimeOfDay.fromDateTime(time.toLocal()));
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text('IPv4 NAT · $state · $localTime'),
        Text(
          c.tr(
            '映射 ${behavior(nat.mapping)} / 过滤 ${behavior(nat.filtering)}',
            'Mapping ${behavior(nat.mapping)} / Filtering ${behavior(nat.filtering)}',
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final data = graph;
    final adjacent = <String>{...?data?.peers[focus]};
    for (final row
        in data?.peers.entries ?? const <MapEntry<String, List<String>>>[]) {
      if (row.value.contains(focus)) adjacent.add(row.key);
    }
    adjacent.remove(focus);
    const pageSize = 8;
    final shownPage = math.min(
      ringPage,
      adjacent.isEmpty ? 0 : (adjacent.length - 1) ~/ pageSize,
    );
    final peers = adjacent.skip(shownPage * pageSize).take(pageSize).toList();
    return AlertDialog(
      title: Text(c.tr('网络地图', 'Network map')),
      content: SizedBox(
        width: 610,
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (failed)
                Text(
                  c.tr(
                    '刷新网络地图失败，已保留上次读取结果。',
                    'Refresh failed. Showing the last available map.',
                  ),
                ),
              if (data == null && !failed) const LinearProgressIndicator(),
              if (data != null) ...[
                Text(
                  c.tr(
                    '最多 5 跳 · 点击节点切换中心',
                    'Up to 5 hops · Select a node to center the map',
                  ),
                ),
                if (data.partial)
                  Text(
                    c.tr(
                      '部分节点未响应或达到查询上限',
                      'Some nodes did not respond or the query reached its limit',
                    ),
                  ),
                SizedBox(
                  height: 250,
                  child: LayoutBuilder(
                    builder: (context, constraints) {
                      final center = Offset(
                        constraints.maxWidth / 2,
                        constraints.maxHeight / 2,
                      );
                      final ring = List.generate(peers.length, (index) {
                        final angle =
                            -math.pi / 2 + 2 * math.pi * index / peers.length;
                        return center +
                            Offset(
                              (center.dx - 74) * math.cos(angle),
                              (center.dy - 26) * math.sin(angle),
                            );
                      });
                      return Stack(
                        children: [
                          Positioned.fill(
                            child: CustomPaint(
                              painter: _StarLines(center, ring),
                            ),
                          ),
                          Positioned(
                            left: center.dx - 70,
                            top: center.dy - 19,
                            width: 140,
                            child: Chip(
                              label: Text(
                                label(focus),
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                          ),
                          for (var i = 0; i < peers.length; i++)
                            Positioned(
                              left: ring[i].dx - 70,
                              top: ring[i].dy - 19,
                              width: 140,
                              child: Tooltip(
                                message: label(peers[i]),
                                child: OutlinedButton(
                                  onPressed: () => setState(() {
                                    focus = peers[i];
                                    ringPage = 0;
                                  }),
                                  style: OutlinedButton.styleFrom(
                                    backgroundColor: Theme.of(
                                      context,
                                    ).colorScheme.surface,
                                  ),
                                  child: Text(
                                    label(peers[i]),
                                    overflow: TextOverflow.ellipsis,
                                  ),
                                ),
                              ),
                            ),
                        ],
                      );
                    },
                  ),
                ),
                if (adjacent.length > pageSize)
                  Row(
                    children: [
                      IconButton(
                        onPressed: shownPage == 0
                            ? null
                            : () => setState(() => ringPage = shownPage - 1),
                        icon: const Icon(Icons.chevron_left),
                      ),
                      Text(
                        '${shownPage + 1} / ${(adjacent.length + pageSize - 1) ~/ pageSize}',
                      ),
                      IconButton(
                        onPressed: (shownPage + 1) * pageSize >= adjacent.length
                            ? null
                            : () => setState(() => ringPage = shownPage + 1),
                        icon: const Icon(Icons.chevron_right),
                      ),
                    ],
                  ),
                diagnostic(data.nat[focus]),
                for (final peer in peers)
                  Builder(
                    builder: (_) {
                      final via =
                          data.relays[focus]?[peer] ??
                          data.relays[peer]?[focus];
                      return Text(
                        '${label(peer)} · ${via == null ? c.tr('直连', 'Direct') : c.tr('经 ${label(via)} 中继', 'Relayed via ${label(via)}')}',
                      );
                    },
                  ),
                if (adjacent.isEmpty)
                  Text(c.tr('当前节点没有在线邻居', 'This node has no online neighbors')),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(onPressed: refresh, child: Text(c.tr('刷新', 'Refresh'))),
        TextButton(
          onPressed: () => Navigator.pop(context),
          child: Text(c.tr('关闭', 'Close')),
        ),
      ],
    );
  }
}

class _StarLines extends CustomPainter {
  _StarLines(this.center, this.ring);
  final Offset center;
  final List<Offset> ring;
  @override
  void paint(Canvas canvas, Size size) {
    final paint = Paint()
      ..color = blue.withValues(alpha: .35)
      ..strokeWidth = 1.5;
    for (final node in ring) {
      canvas.drawLine(center, node, paint);
    }
  }

  @override
  bool shouldRepaint(covariant _StarLines oldDelegate) =>
      oldDelegate.center != center || !listEquals(oldDelegate.ring, ring);
}

class _UpdateCheck extends StatefulWidget {
  const _UpdateCheck({required this.english});
  final bool english;
  @override
  State<_UpdateCheck> createState() => _UpdateCheckState();
}

class _UpdateCheckState extends State<_UpdateCheck> {
  late final Future<ReleaseInfo> check = ReleaseInfo.fetch();
  String tr(String zh, String en) => widget.english ? en : zh;
  @override
  Widget build(BuildContext context) => FutureBuilder<ReleaseInfo>(
    future: check,
    builder: (context, snapshot) {
      final release = snapshot.data;
      return AlertDialog(
        title: Text(tr('检查更新', 'Check for updates')),
        content: Text(
          snapshot.hasError
              ? tr(
                  '暂时无法获取官网版本，请稍后再试。',
                  'The release is unavailable. Try again later.',
                )
              : release == null
              ? tr('正在检查官网发布版本…', 'Checking the latest release…')
              : release.newer
              ? tr(
                  '可以更新到 ${release.version}（当前 $gullixVersion）。',
                  'Version ${release.version} is available (installed: $gullixVersion).',
                )
              : tr(
                  '当前版本 $gullixVersion 无需更新。',
                  'Version $gullixVersion is up to date.',
                ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context),
            child: Text(tr('关闭', 'Close')),
          ),
          if (release?.newer == true)
            FilledButton(
              onPressed: () => Navigator.pop(context, release),
              child: Text(tr('官网下载', 'Download')),
            ),
        ],
      );
    },
  );
}
