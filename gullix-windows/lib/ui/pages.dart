part of 'app.dart';

extension _Pages on _GullixShellState {
  Widget overview() {
    final online = c.snapshot.devices.where((d) => d.online).length;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              flex: 7,
              child: Container(
                padding: const EdgeInsets.all(25),
                decoration: BoxDecoration(
                  gradient: LinearGradient(
                    begin: Alignment.topLeft,
                    end: Alignment.bottomRight,
                    colors: dark
                        ? [const Color(0xFF202F4A), const Color(0xFF1E2635)]
                        : [const Color(0xFFEAF2FF), const Color(0xFFF2F7FF)],
                  ),
                  borderRadius: BorderRadius.circular(18),
                  border: Border.all(
                    color: dark
                        ? const Color(0xFF2D405E)
                        : const Color(0xFFDFEAFD),
                  ),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Container(
                          width: 45,
                          height: 45,
                          decoration: BoxDecoration(
                            color: blue.withValues(alpha: .1),
                            borderRadius: BorderRadius.circular(13),
                          ),
                          child: const Icon(
                            Icons.shield_outlined,
                            color: blue,
                            size: 26,
                          ),
                        ),
                        const SizedBox(width: 14),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                c.connected ? '你的连接，已就绪' : '让连接，从这里开始',
                                style: TextStyle(
                                  fontSize: 19,
                                  fontWeight: FontWeight.w700,
                                  color: ink,
                                ),
                              ),
                              const SizedBox(height: 6),
                              Text(
                                c.connected
                                    ? (c.gateway.demo
                                          ? '连接场景预览 · 当前为示例数据'
                                          : '核心正在本机运行 · 由你掌握连接')
                                    : '启动本地核心，安全连接你的设备',
                                style: const TextStyle(fontSize: 11),
                              ),
                            ],
                          ),
                        ),
                        statusPill(
                          c.connected ? '运行中' : '未启动',
                          c.connected ? green : const Color(0xFF8B98AE),
                        ),
                      ],
                    ),
                    const SizedBox(height: 25),
                    Row(
                      children: [
                        const Icon(
                          Icons.computer_rounded,
                          size: 17,
                          color: blue,
                        ),
                        const SizedBox(width: 8),
                        Expanded(
                          child: Text(
                            c.snapshot.name,
                            overflow: TextOverflow.ellipsis,
                            style: TextStyle(
                              color: ink,
                              fontWeight: FontWeight.w600,
                              fontSize: 12,
                            ),
                          ),
                        ),
                        TextButton.icon(
                          onPressed: c.snapshot.publicKey.isEmpty
                              ? null
                              : () => copy(c.snapshot.publicKey, '设备公钥'),
                          icon: const Icon(Icons.copy, size: 13),
                          label: const Text(
                            '复制公钥',
                            style: TextStyle(fontSize: 11),
                          ),
                        ),
                        const SizedBox(width: 7),
                        OutlinedButton(
                          onPressed: c.busy
                              ? null
                              : () => c.connected
                                    ? confirmStop()
                                    : perform(
                                        c.gateway.start,
                                        success: '核心已启动',
                                      ),
                          child: Text(c.connected ? '停止核心' : '启动核心'),
                        ),
                      ],
                    ),
                  ],
                ),
              ),
            ),
            const SizedBox(width: 18),
            Expanded(
              flex: 4,
              child: panel(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    sectionTitle('网络概况'),
                    const SizedBox(height: 21),
                    Row(
                      children: [
                        Expanded(
                          child: metric(
                            '$online',
                            '在线设备',
                            Icons.devices_rounded,
                            blue,
                          ),
                        ),
                        Container(
                          height: 45,
                          width: 1,
                          color: Theme.of(context).dividerColor,
                        ),
                        const SizedBox(width: 23),
                        Expanded(
                          child: metric(
                            '${c.snapshot.active.length}',
                            '活跃服务',
                            Icons.swap_horiz_rounded,
                            green,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 14),
                    Text(
                      '共 ${c.snapshot.devices.length} 台设备 · ${c.snapshot.published.length} 项本地发布',
                      style: const TextStyle(
                        fontSize: 11,
                        color: Color(0xFF96A0B2),
                      ),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 22),
        LayoutBuilder(
          builder: (context, constraints) {
            final compact = constraints.maxWidth < 850;
            final device = panel(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  sectionTitle(
                    '我的设备',
                    action: '查看全部  →',
                    onTap: () => navigate(1),
                  ),
                  const SizedBox(height: 6),
                  if (c.snapshot.devices.isEmpty)
                    empty(
                      '还没有连接设备',
                      '添加另一台电脑或硬件节点，开始第一次连接。',
                      Icons.devices_other_rounded,
                      action: '添加设备',
                      onTap: c.connected ? addDevice : null,
                    ),
                  for (final d in orderedDevices().take(3)) deviceRow(d),
                  if (c.snapshot.devices.isNotEmpty) ...[
                    const SizedBox(height: 12),
                    SizedBox(
                      width: double.infinity,
                      child: OutlinedButton.icon(
                        onPressed: c.connected ? addDevice : null,
                        icon: const Icon(Icons.add, size: 16),
                        label: const Text('连接另一台设备'),
                      ),
                    ),
                  ],
                ],
              ),
            );
            final traffic = trafficCard();
            return compact
                ? Column(
                    children: [device, const SizedBox(height: 18), traffic],
                  )
                : Row(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Expanded(flex: 7, child: device),
                      const SizedBox(width: 18),
                      Expanded(flex: 4, child: traffic),
                    ],
                  );
          },
        ),
        const SizedBox(height: 22),
        panel(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              sectionTitle(
                '快捷访问',
                action: '管理服务  →',
                onTap: () {
                  update(() => serviceTab = 0);
                  navigate(2);
                },
              ),
              const SizedBox(height: 9),
              if (c.snapshot.active.isEmpty)
                empty(
                  '常用服务会出现在这里',
                  '连接设备后，选择它发布的服务并映射到本机端口。',
                  Icons.grid_view_outlined,
                ),
              if (c.snapshot.active.isNotEmpty)
                Wrap(
                  spacing: 14,
                  runSpacing: 12,
                  children: [
                    for (final s in c.snapshot.active.take(4))
                      SizedBox(width: 265, child: serviceQuickCard(s)),
                    SizedBox(
                      width: 200,
                      child: OutlinedButton.icon(
                        onPressed: c.connected ? accessService : null,
                        icon: const Icon(Icons.add_link, size: 20),
                        label: const Text('访问远端服务'),
                      ),
                    ),
                  ],
                ),
            ],
          ),
        ),
        const SizedBox(height: 22),
        panel(
          child: Column(
            children: [
              sectionTitle('最近活动', action: '查看记录  →', onTap: showActivity),
              const SizedBox(height: 8),
              if (c.activities.isEmpty)
                const Padding(
                  padding: EdgeInsets.all(15),
                  child: Text('连接事件和操作结果会显示在这里'),
                ),
              for (final a in c.activities.take(3)) activityRow(a),
            ],
          ),
        ),
      ],
    );
  }

  Widget metric(String value, String title, IconData icon, Color color) =>
      Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Text(
                value,
                style: TextStyle(
                  fontSize: 30,
                  color: ink,
                  fontWeight: FontWeight.w700,
                ),
              ),
              const Spacer(),
              Icon(icon, size: 20, color: color),
            ],
          ),
          const SizedBox(height: 5),
          Text(title, style: const TextStyle(fontSize: 11)),
        ],
      );
  Widget trafficCard() => panel(
    child: Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        sectionTitle('实时流量'),
        const SizedBox(height: 16),
        Row(
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    '↓  接收',
                    style: TextStyle(color: blue, fontSize: 11),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    formatRate(c.down),
                    style: TextStyle(
                      color: ink,
                      fontWeight: FontWeight.w700,
                      fontSize: 21,
                    ),
                  ),
                ],
              ),
            ),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    '↑  发送',
                    style: TextStyle(color: green, fontSize: 11),
                  ),
                  const SizedBox(height: 6),
                  Text(
                    formatRate(c.up),
                    style: TextStyle(
                      color: ink,
                      fontWeight: FontWeight.w700,
                      fontSize: 21,
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
        const SizedBox(height: 14),
        SizedBox(
          height: 98,
          width: double.infinity,
          child: CustomPaint(painter: TrafficPainter(c.history, dark)),
        ),
        const SizedBox(height: 8),
        const Row(
          mainAxisAlignment: MainAxisAlignment.spaceBetween,
          children: [
            Text(
              '45 秒前',
              style: TextStyle(fontSize: 10, color: Color(0xFF9AA5B7)),
            ),
            Text(
              '现在',
              style: TextStyle(fontSize: 10, color: Color(0xFF9AA5B7)),
            ),
          ],
        ),
        const SizedBox(height: 14),
        Text(
          c.gateway.demo ? '示例曲线 · 每秒刷新' : '核心 UDP 收发速率，含协议开销',
          style: const TextStyle(fontSize: 10, color: Color(0xFF96A2B5)),
        ),
      ],
    ),
  );
  List<Device> orderedDevices() {
    final list = List.of(c.snapshot.devices);
    list.sort((a, b) {
      final fa = c.favorites.contains(a.key), fb = c.favorites.contains(b.key);
      return fa == fb
          ? a.name.compareTo(b.name)
          : fa
          ? -1
          : 1;
    });
    return list;
  }

  IconData deviceIcon(String name) => name.toLowerCase().contains('nas')
      ? Icons.dns_outlined
      : name.contains('节点')
      ? Icons.router_outlined
      : Icons.desktop_windows_outlined;
  Widget deviceRow(Device d) => InkWell(
    borderRadius: BorderRadius.circular(11),
    onTap: () => deviceDetails(d),
    child: Padding(
      padding: const EdgeInsets.symmetric(vertical: 14),
      child: Row(
        children: [
          Container(
            width: 43,
            height: 43,
            decoration: BoxDecoration(
              color: dark ? const Color(0xFF293342) : const Color(0xFFF2F5FA),
              borderRadius: BorderRadius.circular(12),
            ),
            child: Icon(
              deviceIcon(d.name),
              color: const Color(0xFF7D91B5),
              size: 23,
            ),
          ),
          const SizedBox(width: 13),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  d.name,
                  style: TextStyle(
                    color: ink,
                    fontWeight: FontWeight.w600,
                    fontSize: 12,
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  d.online ? '${d.services} 项活跃转发 · 点击查看详情' : '设备暂时离线',
                  style: const TextStyle(
                    fontSize: 10,
                    color: Color(0xFF94A0B3),
                  ),
                ),
              ],
            ),
          ),
          statusPill(
            d.online ? '已连接' : '离线',
            d.online ? green : const Color(0xFF99A3B5),
          ),
          const SizedBox(width: 6),
          const Icon(Icons.chevron_right, size: 17, color: Color(0xFFA4ADBC)),
        ],
      ),
    ),
  );
  Widget serviceQuickCard(ActiveService s) => InkWell(
    onTap: () => serviceDetails(s),
    borderRadius: BorderRadius.circular(12),
    child: Container(
      padding: const EdgeInsets.all(15),
      decoration: BoxDecoration(
        border: Border.all(color: Theme.of(context).dividerColor),
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          Container(
            width: 37,
            height: 37,
            decoration: BoxDecoration(
              color: blue.withValues(alpha: .08),
              borderRadius: BorderRadius.circular(10),
            ),
            child: const Icon(
              Icons.folder_open_outlined,
              color: blue,
              size: 21,
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  serviceLabel(s.name),
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    color: ink,
                    fontWeight: FontWeight.w600,
                    fontSize: 12,
                  ),
                ),
                const SizedBox(height: 5),
                Text(
                  s.device,
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(fontSize: 10),
                ),
              ],
            ),
          ),
          const Icon(Icons.north_east, size: 14, color: Color(0xFF9AA7BC)),
        ],
      ),
    ),
  );
  String serviceLabel(String name) {
    final parts = name.split('|');
    return parts.length >= 3
        ? '${parts.last.toUpperCase()} · ${parts[parts.length - 2]}'
        : name.replaceAll('_', ' · ');
  }

  Widget activityRow(Activity a) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 10),
    child: Row(
      children: [
        Icon(
          a.error ? Icons.error_outline : Icons.check_circle_outline,
          color: a.error ? const Color(0xFFD27A61) : green,
          size: 15,
        ),
        const SizedBox(width: 10),
        Expanded(
          child: Text(
            a.message,
            maxLines: 2,
            overflow: TextOverflow.ellipsis,
            style: const TextStyle(fontSize: 11),
          ),
        ),
        const SizedBox(width: 15),
        Text(
          '${a.time.hour.toString().padLeft(2, '0')}:${a.time.minute.toString().padLeft(2, '0')}:${a.time.second.toString().padLeft(2, '0')}',
          style: const TextStyle(fontSize: 10, color: Color(0xFF9AA5B7)),
        ),
      ],
    ),
  );
  Widget empty(
    String title,
    String description,
    IconData icon, {
    String? action,
    VoidCallback? onTap,
  }) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 30, horizontal: 12),
    child: Center(
      child: Column(
        children: [
          Icon(icon, size: 36, color: const Color(0xFFA9B9D2)),
          const SizedBox(height: 13),
          Text(
            title,
            style: TextStyle(
              color: ink,
              fontWeight: FontWeight.w600,
              fontSize: 14,
            ),
          ),
          const SizedBox(height: 7),
          Text(
            description,
            textAlign: TextAlign.center,
            style: const TextStyle(fontSize: 11, height: 1.7),
          ),
          if (action != null) ...[
            const SizedBox(height: 16),
            OutlinedButton(onPressed: onTap, child: Text(action)),
          ],
        ],
      ),
    ),
  );
  Widget devicesPage() {
    final list = orderedDevices()
        .where(
          (d) =>
              (d.name.toLowerCase().contains(query.toLowerCase()) ||
                  d.address.contains(query)) &&
              (deviceFilter == '全部' ||
                  (deviceFilter == '在线' ? d.online : !d.online)),
        )
        .toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        panel(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text(
                '先互相信任，再开始连接',
                style: TextStyle(fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 8),
              const Text(
                '① 添加对方公钥为信任节点  →  ② 对方添加你的公钥  →  ③ 发起连接',
                style: TextStyle(fontSize: 12, height: 1.7),
              ),
              Wrap(
                spacing: 8,
                children: [
                  TextButton.icon(
                    onPressed: c.connected && !c.busy ? addTrustedNode : null,
                    icon: const Icon(Icons.verified_user_outlined, size: 16),
                    label: const Text('添加信任节点'),
                  ),
                  TextButton(
                    onPressed: c.connected ? trustList : null,
                    child: const Text('管理信任'),
                  ),
                  TextButton(
                    onPressed: c.snapshot.publicKey.isEmpty
                        ? null
                        : () => copy(c.snapshot.publicKey, '本机公钥，请交给对方添加信任'),
                    child: const Text('复制本机公钥给对方'),
                  ),
                ],
              ),
            ],
          ),
        ),
        const SizedBox(height: 18),

        Row(
          children: [
            for (final filter in ['全部', '在线', '离线'])
              Padding(
                padding: const EdgeInsets.only(right: 9),
                child: ChoiceChip(
                  label: Text(filter),
                  selected: deviceFilter == filter,
                  onSelected: (_) => update(() => deviceFilter = filter),
                  showCheckmark: false,
                ),
              ),
            const Spacer(),
            SizedBox(
              width: 260,
              child: TextField(
                controller: search,
                onChanged: (s) => update(() => query = s),
                decoration: const InputDecoration(
                  hintText: '搜索设备名称或地址',
                  prefixIcon: Icon(Icons.search, size: 19),
                  isDense: true,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 22),
        if (list.isEmpty)
          panel(
            child: empty(
              query.isNotEmpty ? '没有找到匹配的设备' : '设备的故事，从连接开始',
              '在另一台设备启动 Gullix，交换公钥后即可建立连接。',
              Icons.devices_other_rounded,
              action: '添加设备',
              onTap: c.connected ? addDevice : null,
            ),
          ),
        LayoutBuilder(
          builder: (context, constraints) {
            final cols = constraints.maxWidth > 1000 ? 3 : 2;
            final cardWidth = (constraints.maxWidth - (cols - 1) * 18) / cols;
            return Wrap(
              spacing: 18,
              runSpacing: 18,
              children: [
                for (final d in list)
                  SizedBox(
                    width: cardWidth,
                    child: panel(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Row(
                            children: [
                              Icon(deviceIcon(d.name), color: blue, size: 29),
                              const Spacer(),
                              IconButton(
                                tooltip: '收藏设备',
                                onPressed: () => c.favorite(d.key),
                                icon: Icon(
                                  c.favorites.contains(d.key)
                                      ? Icons.star_rounded
                                      : Icons.star_border_rounded,
                                  color: c.favorites.contains(d.key)
                                      ? const Color(0xFFDEAC48)
                                      : const Color(0xFFAAB4C5),
                                  size: 21,
                                ),
                              ),
                              PopupMenuButton<String>(
                                tooltip: '设备操作',
                                onSelected: (v) => perform(
                                  () => c.gateway.deviceAction(
                                    d.key.isEmpty ? d.name : d.key,
                                    v,
                                  ),
                                  success: v == 'disconnect'
                                      ? '已断开设备'
                                      : v == 'remove'
                                      ? '已移除设备'
                                      : '已发送重连请求',
                                ),
                                itemBuilder: (_) => [
                                  PopupMenuItem(
                                    value: d.online
                                        ? 'disconnect'
                                        : 'reconnect',
                                    child: Text(d.online ? '断开连接' : '重新连接'),
                                  ),
                                  const PopupMenuItem(
                                    value: 'remove',
                                    child: Text('移除设备'),
                                  ),
                                ],
                              ),
                            ],
                          ),
                          const SizedBox(height: 17),
                          Text(
                            d.name,
                            style: TextStyle(
                              color: ink,
                              fontWeight: FontWeight.w700,
                              fontSize: 16,
                            ),
                          ),
                          const SizedBox(height: 9),
                          Text(
                            d.address,
                            style: const TextStyle(
                              fontSize: 11,
                              fontFamily: 'Consolas',
                            ),
                          ),
                          const SizedBox(height: 19),
                          Row(
                            children: [
                              statusPill(
                                d.online ? '已连接' : '离线',
                                d.online ? green : const Color(0xFF98A2B4),
                              ),
                              const Spacer(),
                              Text(
                                '${d.services} 项转发',
                                style: const TextStyle(fontSize: 11),
                              ),
                            ],
                          ),
                          const SizedBox(height: 17),
                          const Divider(height: 1),
                          const SizedBox(height: 8),
                          Row(
                            children: [
                              TextButton(
                                onPressed: () => deviceDetails(d),
                                child: const Text(
                                  '设备详情',
                                  style: TextStyle(fontSize: 12),
                                ),
                              ),
                              const Spacer(),
                              TextButton.icon(
                                onPressed: d.online && c.connected
                                    ? () => accessService(initialDevice: d)
                                    : null,
                                icon: const Icon(Icons.arrow_outward, size: 15),
                                label: const Text(
                                  '访问服务',
                                  style: TextStyle(fontSize: 12),
                                ),
                              ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
              ],
            );
          },
        ),
        const SizedBox(height: 22),
        infoBox(
          '设备身份通过公钥校验。双方开启白名单时，需要互相加入信任列表；仅输入公钥不会绕过对方授权。',
          Icons.verified_user_outlined,
        ),
      ],
    );
  }

  Widget servicesPage() => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      Row(
        children: [
          for (var i = 0; i < 2; i++)
            Padding(
              padding: const EdgeInsets.only(right: 8),
              child: ChoiceChip(
                label: Text(
                  i == 0
                      ? '我正在访问  ${c.snapshot.active.where((s) => !s.hosting).length}'
                      : '我发布的服务  ${c.snapshot.published.length}',
                ),
                selected: serviceTab == i,
                showCheckmark: false,
                onSelected: (_) => update(() => serviceTab = i),
              ),
            ),
        ],
      ),
      const SizedBox(height: 21),
      infoBox(
        serviceTab == 0
            ? '把对方发布的服务映射到本机端口，然后通过本地地址访问。'
            : '发布后，已连接并通过授权的设备可以请求访问这项本地服务。',
        serviceTab == 0 ? Icons.login_rounded : Icons.share_outlined,
      ),
      const SizedBox(height: 20),
      panel(
        child: Column(
          children: [
            sectionTitle(serviceTab == 0 ? '访问中的服务' : '本机发布的服务'),
            const SizedBox(height: 14),
            if (serviceTab == 0) ...[
              if (c.snapshot.active.where((s) => !s.hosting).isEmpty)
                empty(
                  '还没有访问中的服务',
                  '选择一台在线设备，查看它发布的服务。',
                  Icons.link_rounded,
                  action: '访问远端服务',
                  onTap: c.connected ? accessService : null,
                ),
              for (final s in c.snapshot.active.where((s) => !s.hosting))
                ListTile(
                  contentPadding: const EdgeInsets.symmetric(
                    vertical: 8,
                    horizontal: 0,
                  ),
                  leading: const Icon(Icons.swap_horiz_rounded, color: blue),
                  title: Text(
                    serviceLabel(s.name),
                    style: TextStyle(
                      color: ink,
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  subtitle: Text(
                    '${s.device}  ·  ${s.local}',
                    style: const TextStyle(fontSize: 11),
                  ),
                  onTap: () => serviceDetails(s),
                  trailing: OutlinedButton(
                    onPressed: c.busy
                        ? null
                        : () => perform(
                            () => c.gateway.closeService(
                              s.deviceKey.isEmpty ? s.device : s.deviceKey,
                              s.name,
                            ),
                            success: '已停止访问该服务',
                          ),
                    child: const Text('停止访问'),
                  ),
                ),
            ],
            if (serviceTab == 1) ...[
              if (c.snapshot.published.isEmpty)
                empty(
                  '把你的服务带到远方',
                  '例如本地网页、SSH、游戏服务器，支持 TCP / UDP。',
                  Icons.cloud_upload_outlined,
                  action: '发布本地服务',
                  onTap: c.connected ? publishService : null,
                ),
              for (final s in c.snapshot.published)
                ListTile(
                  contentPadding: const EdgeInsets.symmetric(
                    vertical: 8,
                    horizontal: 0,
                  ),
                  leading: const Icon(Icons.outbox_outlined, color: green),
                  title: Text(
                    s.note.isEmpty ? serviceLabel(s.name) : s.note,
                    style: TextStyle(
                      color: ink,
                      fontSize: 13,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  subtitle: Text(
                    '${s.protocol.toUpperCase()}  ·  ${s.address}',
                    style: const TextStyle(fontSize: 11),
                  ),
                  trailing: OutlinedButton(
                    onPressed: c.busy
                        ? null
                        : () => confirmAction(
                            '取消发布服务？',
                            '已建立的转发可能继续运行，请在设备详情中检查活跃转发。',
                            () => c.gateway.deletePublished(s.name),
                            '已取消发布',
                          ),
                    child: const Text('取消发布'),
                  ),
                ),
            ],
          ],
        ),
      ),
    ],
  );
  Widget infoBox(String text, IconData icon) => Container(
    width: double.infinity,
    padding: const EdgeInsets.all(15),
    decoration: BoxDecoration(
      color: blue.withValues(alpha: dark ? .1 : .055),
      borderRadius: BorderRadius.circular(12),
    ),
    child: Row(
      children: [
        Icon(icon, color: blue, size: 19),
        const SizedBox(width: 11),
        Expanded(
          child: Text(
            text,
            style: TextStyle(
              fontSize: 11,
              height: 1.7,
              color: dark ? const Color(0xFFA5BDE9) : const Color(0xFF647FA8),
            ),
          ),
        ),
      ],
    ),
  );
  Widget settingsPage() => Column(
    crossAxisAlignment: CrossAxisAlignment.start,
    children: [
      panel(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            sectionTitle('这台电脑'),
            const SizedBox(height: 14),
            settingRow(
              Icons.verified_user_outlined,
              '官网账号与激活',
              c.gateway.demo
                  ? '浏览器演示'
                  : (c.gateway.activated
                        ? '已绑定账号：${c.gateway.accountName} · 启动时在线验证'
                        : '尚未激活 · 在 2t2t.top 控制台获取 Key'),
              TextButton(
                onPressed: c.busy || !c.gateway.initialized || c.gateway.demo
                    ? null
                    : activateDevice,
                child: const Text('导入 Key'),
              ),
            ),
            const Divider(),
            if (!c.connected) ...[
              const SizedBox(height: 12),
              infoBox(c.error ?? '本地核心未连接，以下设备信息可能来自上次连接。', Icons.info_outline),
            ],
            const SizedBox(height: 14),
            settingRow(
              Icons.computer_outlined,
              '设备名称',
              c.snapshot.name,
              TextButton(
                onPressed: !c.connected ? null : renameDevice,
                child: const Text('修改'),
              ),
            ),
            const Divider(),
            settingRow(
              Icons.fingerprint_rounded,
              '设备公钥',
              c.snapshot.publicKey.isEmpty
                  ? '初始化身份后生成'
                  : shortKey(c.snapshot.publicKey),
              IconButton(
                tooltip: '复制完整公钥',
                onPressed: c.snapshot.publicKey.isEmpty
                    ? null
                    : () => copy(c.snapshot.publicKey, '设备公钥'),
                icon: const Icon(Icons.copy, size: 18),
              ),
            ),
            const Divider(),
            settingRow(
              Icons.folder_outlined,
              '数据目录',
              c.gateway.dataDirectory,
              IconButton(
                tooltip: '打开数据目录',
                onPressed: kIsWeb
                    ? null
                    : () => openDataDirectory(c.gateway.dataDirectory),
                icon: const Icon(Icons.folder_open_outlined, size: 19),
              ),
            ),
          ],
        ),
      ),
      const SizedBox(height: 20),
      panel(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            sectionTitle('外观与运行方式'),
            const SizedBox(height: 15),
            settingRow(
              Icons.palette_outlined,
              '外观主题',
              '选择你喜欢的界面风格',
              SegmentedButton<String>(
                segments: const [
                  ButtonSegment(
                    value: 'light',
                    icon: Icon(Icons.light_mode_outlined, size: 16),
                    label: Text('浅色'),
                  ),
                  ButtonSegment(
                    value: 'dark',
                    icon: Icon(Icons.dark_mode_outlined, size: 16),
                    label: Text('深色'),
                  ),
                  ButtonSegment(
                    value: 'system',
                    icon: Icon(Icons.brightness_auto_outlined, size: 16),
                    label: Text('系统'),
                  ),
                ],
                selected: {c.theme},
                onSelectionChanged: (v) => c.setTheme(v.first),
              ),
            ),
            const Divider(),
            settingRow(
              Icons.power_settings_new_rounded,
              '开机启动',
              '登录 Windows 后启动客户端',
              Switch(
                value: c.autoStart,
                onChanged: kIsWeb
                    ? null
                    : (v) async {
                        try {
                          await setStartup(v);
                          await c.setAutoStart(v);
                        } catch (e) {
                          toast(AppController.readableError(e), error: true);
                        }
                      },
              ),
            ),
            const Divider(),
            settingRow(
              Icons.minimize_rounded,
              '关闭窗口后留在托盘',
              '继续保持设备连接与服务运行',
              Switch(
                value: c.closeToTray,
                onChanged: kIsWeb ? null : c.setCloseToTray,
              ),
            ),
          ],
        ),
      ),
      const SizedBox(height: 20),
      panel(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            sectionTitle('核心与信任'),
            const SizedBox(height: 14),
            settingRow(
              Icons.cell_tower_outlined,
              '灯塔',
              c.connected && c.snapshot.bestLighthouse != null
                  ? '${c.snapshot.bestLighthouse!.name} · 发现服务可用 · ${c.snapshot.bestLighthouse!.latencyMs} ms'
                  : c.lighthouseLabel,
              TextButton(
                onPressed: lighthouseSettings,
                child: const Text('查看自动调度'),
              ),
            ),
            const Divider(),
            settingRow(
              Icons.memory_outlined,
              '本地核心',
              c.connected
                  ? '已连接 · ${c.gateway.ownsProcess ? '由本客户端启动' : '独立运行'}'
                  : '未连接',
              Wrap(
                spacing: 8,
                children: [
                  OutlinedButton(
                    onPressed: c.busy
                        ? null
                        : () => perform(c.gateway.restart, success: '核心已重新启动'),
                    child: const Text('重启核心'),
                  ),
                  OutlinedButton(
                    onPressed: showActivity,
                    child: const Text('诊断记录'),
                  ),
                ],
              ),
            ),
            const Divider(),
            settingRow(
              Icons.speed_outlined,
              'IPv6 加速',
              '双方启用且有可用 IPv6 路径时优先直连，失败后回退 IPv4',
              Switch(
                value: c.snapshot.preferIPv6,
                onChanged: c.connected && !c.busy
                    ? (value) => perform(
                        () => c.gateway.setPreferIPv6(value),
                        success: value ? '已启用 IPv6 优先' : '已关闭 IPv6 优先',
                      )
                    : null,
              ),
            ),
            const Divider(),
            settingRow(
              Icons.lan_outlined,
              '网络诊断与地图',
              c.snapshot.networkSummary.isEmpty
                  ? '等待核心上报'
                  : c.snapshot.networkSummary,
              TextButton(
                onPressed: c.connected ? showTopology : null,
                child: const Text('网络地图'),
              ),
            ),
            const Divider(),
            settingRow(
              Icons.hub_outlined,
              'TUN 模式组网',
              !c.connected
                  ? '启动核心后可设置；双方都需开启，并以管理员身份运行'
                  : c.snapshot.tunEnabled
                  ? '已允许 · ${c.snapshot.devices.where((d) => d.tun.isNotEmpty).length} 条虚拟连接；双方就绪后自动协商'
                  : '未开启；先互相信任并连接，再由双方开启',
              Switch(
                value: c.snapshot.tunEnabled,
                onChanged: c.connected && !c.busy ? toggleTun : null,
              ),
            ),
            const Divider(),
            settingRow(
              Icons.verified_user_outlined,
              '信任列表',
              '已授权 ${c.snapshot.trustedDevices.length} 台设备；删除信任不会自动断开已有会话',
              Wrap(
                spacing: 8,
                children: [
                  TextButton(
                    onPressed: c.connected && !c.busy ? addTrustedNode : null,
                    child: const Text('添加信任节点'),
                  ),
                  TextButton(
                    onPressed: c.connected ? trustList : null,
                    child: const Text('管理信任'),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
      const SizedBox(height: 20),
      panel(
        child: Row(
          children: [
            Image.asset('assets/branding/gullix.png', width: 48, height: 48),
            const SizedBox(width: 16),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Gullix',
                    style: TextStyle(
                      color: ink,
                      fontWeight: FontWeight.w700,
                      fontSize: 17,
                    ),
                  ),
                  const SizedBox(height: 6),
                  const Text(
                    'v0.4.0 · 面向个人设备的去中心化网络客户端',
                    style: TextStyle(fontSize: 11),
                  ),
                  const SizedBox(height: 5),
                  const Text(
                    'AGPL-3.0 · 让连接自由发生',
                    style: TextStyle(fontSize: 11, color: Color(0xFF99A4B7)),
                  ),
                ],
              ),
            ),
            TextButton(
              onPressed: () => showLicensePage(
                context: context,
                applicationName: 'Gullix',
                applicationVersion: '0.1.0',
                applicationLegalese:
                    'GNU Affero General Public License v3.0\n核心：X140J 及 Gullix 贡献者\n界面独立实现，视觉参考 FlClash。',
              ),
              child: const Text('开源许可'),
            ),
          ],
        ),
      ),
    ],
  );
  Widget settingRow(
    IconData icon,
    String title,
    String description,
    Widget trailing,
  ) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 13),
    child: Row(
      children: [
        Icon(icon, size: 21, color: const Color(0xFF8A9CB9)),
        const SizedBox(width: 15),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: TextStyle(
                  color: ink,
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                description,
                style: const TextStyle(fontSize: 11),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ],
          ),
        ),
        const SizedBox(width: 18),
        trailing,
      ],
    ),
  );
  String shortKey(String key) => key.length < 24
      ? key
      : '${key.substring(0, 16)} … ${key.substring(key.length - 12)}';
}

class TrafficPainter extends CustomPainter {
  TrafficPainter(List<double> values, this.dark) : values = List.of(values);
  final List<double> values;
  final bool dark;
  @override
  void paint(Canvas canvas, Size size) {
    final grid = Paint()
      ..color = (dark ? Colors.white : blue).withValues(alpha: .07)
      ..strokeWidth = 1;
    for (var i = 0; i < 4; i++) {
      final y = size.height * i / 3;
      canvas.drawLine(Offset(0, y), Offset(size.width, y), grid);
    }
    final maximum = math.max(1024, values.fold<double>(0, math.max) * 1.2);
    final path = Path();
    for (var i = 0; i < values.length; i++) {
      final x = size.width * i / (values.length - 1),
          y = size.height - 8 - values[i] / maximum * (size.height - 12);
      if (i == 0) {
        path.moveTo(x, y);
      } else {
        path.lineTo(x, y);
      }
    }
    final area = Path.from(path)
      ..lineTo(size.width, size.height)
      ..lineTo(0, size.height)
      ..close();
    canvas.drawPath(
      area,
      Paint()
        ..shader = LinearGradient(
          begin: Alignment.topCenter,
          end: Alignment.bottomCenter,
          colors: [blue.withValues(alpha: .22), blue.withValues(alpha: .01)],
        ).createShader(Offset.zero & size),
    );
    canvas.drawPath(
      path,
      Paint()
        ..color = blue
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2
        ..strokeJoin = StrokeJoin.round,
    );
  }

  @override
  bool shouldRepaint(TrafficPainter old) =>
      !listEquals(old.values, values) || old.dark != dark;
}
