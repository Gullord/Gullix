part of 'app.dart';

extension _Dialogs on _GullixShellState {
  Future<void> lighthouseSettings() async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('灯塔自动调度'),
        content: SizedBox(
          width: 580,
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  '系统自动获取灯塔池，持续验证身份与发现服务，根据近期成功率、连续失败、延迟和延迟波动选择稳定的连接。当前灯塔失效时自动切换；短暂的延迟变化不会频繁切换。',
                  style: TextStyle(fontSize: 12, height: 1.7),
                ),
                const SizedBox(height: 16),
                ...c.snapshot.lighthouses.map(
                  (l) => Padding(
                    padding: const EdgeInsets.only(bottom: 10),
                    child: Text(
                      '${l.selected ? "自动选用 · " : "候选 · "}${l.name} · ${c.connected ? l.label : "等待核心启动"}'
                      '${c.connected && l.available ? " · ${l.latencyMs} ms" : ""}'
                      '${l.successRate == null ? "" : " · 近期成功率 ${(l.successRate! * 100).round()}%"}',
                      style: const TextStyle(fontSize: 12, height: 1.7),
                    ),
                  ),
                ),
                const Text(
                  '用户无需指定灯塔。自建灯塔由运营方验证并接入候选池后参与自动调度。',
                  style: TextStyle(fontSize: 12, height: 1.7),
                ),
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('关闭'),
          ),
        ],
      ),
    );
  }

  Future<void> copy(String value, String name) async {
    await Clipboard.setData(ClipboardData(text: value));
    toast('已复制$name');
  }

  Future<void> showActivity() async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('活动与诊断'),
        content: SizedBox(
          width: 650,
          height: 380,
          child: ListenableBuilder(
            listenable: c,
            builder: (context, child) => Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  c.gateway.demo
                      ? '当前为演示模式'
                      : '本地核心 · ${c.connected ? '已连接' : '未连接'}',
                  style: const TextStyle(fontSize: 12),
                ),
                const SizedBox(height: 8),
                if (c.error != null)
                  Text(
                    c.error!,
                    style: const TextStyle(
                      fontSize: 11,
                      color: Color(0xFFCA795F),
                    ),
                  ),
                const Divider(),
                Expanded(
                  child: ListView(
                    children: [for (final a in c.activities) activityRow(a)],
                  ),
                ),
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => copy(
              c.activities
                  .map(
                    (a) =>
                        '${a.time.toIso8601String()} ${a.error ? 'ERROR' : 'INFO'} ${a.message}',
                  )
                  .join('\n'),
              '诊断记录',
            ),
            child: const Text('复制记录'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('关闭'),
          ),
        ],
      ),
    );
  }

  Future<void> confirmAction(
    String title,
    String body,
    Future<void> Function() action,
    String success,
  ) async {
    final yes = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: SizedBox(width: 420, child: Text(body)),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: const Text('确认'),
          ),
        ],
      ),
    );
    if (yes == true) await perform(action, success: success);
  }

  Future<void> confirmStop() => confirmAction(
    '停止本地核心？',
    '设备连接和转发服务将中断。之后可以随时重新启动。',
    c.gateway.stop,
    '本地核心已停止',
  );
  Future<void> onboarding() async {
    final value = await inputDialog(
      '为这台电脑命名',
      '设备名称',
      '我的Windows电脑',
      helper: '激活后自动追加官网用户名标签，例如“我的Windows电脑#panda”。同账号同名设备还会追加短设备标识。私钥只保存在本地。',
      validate: validName,
    );
    if (value != null) {
      await perform(() async {
        await c.gateway.createIdentity(value);
      }, success: '本机身份已创建，请导入激活 Key');
      if (c.gateway.initialized && mounted) await activateDevice();
    }
  }

  Future<void> activateDevice() async {
    final key = await inputDialog(
      '激活这台 Windows 电脑',
      '官网激活 Key',
      '',
      helper: '访问 2t2t.top 注册并验证邮箱，在控制台复制 GX1- 开头的激活 Key。认证会绑定本机公钥，私钥保留在本地。',
      obscure: true,
      validate: (value) => RegExp(r'^GX1-[0-9a-f]{64}$').hasMatch(value.trim())
          ? null
          : '请输入完整的 GX1- 激活 Key',
    );
    if (key == null) return;
    await perform(() async {
      await c.gateway.activate(key.trim());
      await c.gateway.start();
    }, success: '设备已激活，核心已启动');
  }

  String? validName(String s) =>
      s.trim() != s ||
          s.isEmpty ||
          s == 'null' ||
          s.runes.length > 64 ||
          RegExp(r'[|\r\n\x00=\[\];]').hasMatch(s)
      ? '名称不能为空或包含协议、配置分隔符'
      : null;
  String? validPort(String s) {
    final p = int.tryParse(s);
    return p == null || p < 1 || p > 65535 ? '端口范围为 1–65535' : null;
  }

  String? validAddress(String s) {
    final split = s.lastIndexOf(':');
    if (split < 1) return '请输入 主机名或IP:端口';
    return validPort(s.substring(split + 1));
  }

  Future<String?> inputDialog(
    String title,
    String label,
    String initial, {
    String? helper,
    bool obscure = false,
    String? Function(String)? validate,
  }) async {
    final controller = TextEditingController(text: initial),
        form = GlobalKey<FormState>();
    final result = await showDialog<String>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: SizedBox(
          width: 440,
          child: Form(
            key: form,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                if (helper != null) ...[
                  Text(
                    helper,
                    style: const TextStyle(fontSize: 12, height: 1.7),
                  ),
                  const SizedBox(height: 18),
                ],
                TextFormField(
                  controller: controller,
                  obscureText: obscure,
                  enableSuggestions: !obscure,
                  autocorrect: !obscure,
                  autofocus: true,
                  decoration: InputDecoration(labelText: label),
                  validator: (v) => validate?.call(v ?? ''),
                  onFieldSubmitted: (_) {
                    if (form.currentState!.validate()) {
                      Navigator.pop(ctx, controller.text);
                    }
                  },
                ),
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () {
              if (form.currentState!.validate()) {
                Navigator.pop(ctx, controller.text);
              }
            },
            child: const Text('确定'),
          ),
        ],
      ),
    );
    Future<void>.delayed(const Duration(milliseconds: 400), controller.dispose);
    return result;
  }

  Future<void> renameDevice() async {
    final current = c.snapshot.name;
    final tagStart = current.indexOf('#');
    final tag = tagStart < 0 ? '' : current.substring(tagStart);
    final value = await inputDialog(
      '修改设备名称',
      '设备名称（前缀）',
      tagStart < 0 ? current : current.substring(0, tagStart),
      helper: tag.isEmpty ? '保存后重启核心生效。' : '账号标签 $tag 固定。保存后重启核心生效。',
      validate: (name) =>
          name.contains('#') ? '账号标签固定，请只输入设备名称' : validName('$name$tag'),
    );
    if (value != null) {
      await perform(() => c.gateway.saveName(value), success: '名称已保存，重启核心后生效');
    }
  }

  Future<void> addDevice() async {
    final addr = TextEditingController(),
        key = TextEditingController(),
        label = TextEditingController();
    final form = GlobalKey<FormState>();
    var method = 0;
    final result = await showDialog<int>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setLocal) => AlertDialog(
          title: const Text('连接另一台设备'),
          content: SizedBox(
            width: 480,
            child: SingleChildScrollView(
              child: Form(
                key: form,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    const Text(
                      '先在双方分别添加对方公钥并“仅授权”，再由任意一方发起连接。仅在本机信任对方，无法让对方信任本机。',
                      style: TextStyle(fontSize: 12, height: 1.7),
                    ),
                    const SizedBox(height: 18),
                    SegmentedButton<int>(
                      segments: const [
                        ButtonSegment(value: 0, label: Text('通过地址')),
                        ButtonSegment(value: 1, label: Text('通过公钥发现')),
                      ],
                      selected: {method},
                      onSelectionChanged: (s) =>
                          setLocal(() => method = s.first),
                    ),
                    const SizedBox(height: 19),
                    if (method == 0) ...[
                      TextFormField(
                        controller: addr,
                        decoration: const InputDecoration(
                          labelText: '对方地址',
                          hintText: '192.168.1.10:5502',
                        ),
                        validator: (s) => validAddress(s ?? ''),
                      ),
                      const SizedBox(height: 15),
                    ],
                    TextFormField(
                      controller: key,
                      maxLines: 2,
                      decoration: InputDecoration(
                        labelText: method == 0 ? '对方公钥（加入本机信任）' : '对方公钥',
                        hintText: '64 位十六进制公钥',
                      ),
                      validator: (s) =>
                          RegExp(r'^[a-fA-F0-9]{64}$').hasMatch(s ?? '')
                          ? null
                          : '请输入有效的 64 位设备公钥',
                    ),
                    const SizedBox(height: 15),
                    TextFormField(
                      controller: label,
                      decoration: const InputDecoration(
                        labelText: '信任备注（可选）',
                        hintText: '例如：家里的 NAS',
                      ),
                      validator: (s) => RegExp(r'[\r\n\x00=]').hasMatch(s ?? '')
                          ? '备注包含无效字符'
                          : null,
                    ),
                    const SizedBox(height: 16),
                    infoBox(
                      method == 0
                          ? '填写对方设备的 IP 或域名与 UDP 端口，例如 192.168.1.10:5502 或 [IPv6地址]:5502，不加 https://。同一局域网可直接使用局域网 IP；跨网络需要公网可达或端口映射。这里的公钥来自对方客户端，不是官网激活 Key。双方都需信任彼此的设备公钥。'
                          : '双方接入同一灯塔后，输入对方设备公钥即可发起发现与 UDP 打洞。请先确认顶部显示“灯塔 · 发现可用”。双方仍需互相信任；某些网络会限制 UDP，灯塔不会自动成为流量中转。',
                      Icons.info_outline,
                    ),
                  ],
                ),
              ),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx),
              child: const Text('取消'),
            ),
            TextButton(
              onPressed: () {
                if (RegExp(r'^[a-fA-F0-9]{64}$').hasMatch(key.text.trim()) &&
                    !RegExp(r'[\r\n\x00=]').hasMatch(label.text)) {
                  Navigator.pop(ctx, 0);
                } else {
                  form.currentState!.validate();
                }
              },
              child: const Text('仅授权，等待对方'),
            ),
            FilledButton(
              onPressed: () {
                if (form.currentState!.validate()) Navigator.pop(ctx, 1);
              },
              child: const Text('授权并连接'),
            ),
          ],
        ),
      ),
    );
    if (result != null) {
      final address = addr.text.trim(),
          publicKey = key.text.trim().toLowerCase(),
          note = label.text;
      await perform(
        () async {
          await c.gateway.trust(publicKey, note);
          if (result == 0) return;
          if (method == 0) {
            await c.gateway.connectAddress(address);
          } else {
            await c.gateway.connectKey(publicKey);
          }
        },
        success: result == 0
            ? '已授权对方。请在对方设备添加本机公钥，然后发起连接'
            : method == 0
            ? '连接请求已完成，请查看设备状态'
            : '已发送公钥发现请求',
      );
    }
    Future<void>.delayed(const Duration(milliseconds: 400), () {
      addr.dispose();
      key.dispose();
      label.dispose();
    });
  }

  Future<void> deviceDetails(Device d) async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Row(
          children: [
            Icon(deviceIcon(d.name), color: blue),
            const SizedBox(width: 12),
            Text(d.name),
          ],
        ),
        content: SizedBox(
          width: 530,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              statusPill(
                d.online ? '已连接' : '离线',
                d.online ? green : const Color(0xFF98A2B4),
              ),
              const SizedBox(height: 20),
              detailLine('设备地址', d.address),
              detailLine('连接时间', d.since.isEmpty ? '暂无' : d.since),
              detailLine('设备公钥', shortKey(d.key)),
              TextButton.icon(
                onPressed: () => copy(d.key, '设备公钥'),
                icon: const Icon(Icons.copy, size: 14),
                label: const Text('复制完整公钥'),
              ),
              const Divider(),
              const SizedBox(height: 12),
              Text(
                '虚拟组网',
                style: TextStyle(color: ink, fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 10),
              Text(
                !c.snapshot.tunEnabled
                    ? '请先在设置中开启 TUN 模式组网；双方都需开启'
                    : d.tun.isEmpty
                    ? '已允许组网，等待双方就绪；当前尚未分配虚拟地址'
                    : '虚拟地址：${d.tun}',
                style: const TextStyle(fontSize: 12),
              ),
              const SizedBox(height: 9),
              const Text(
                '虚拟网卡可用于需要 IP 直连的应用。Windows 需要管理员权限和 Wintun；开启后可能修改路由与 hosts。',
                style: TextStyle(fontSize: 11, height: 1.8),
              ),
              const SizedBox(height: 15),
              OutlinedButton.icon(
                onPressed: d.online && d.tun.isEmpty && c.snapshot.tunEnabled
                    ? () {
                        Navigator.pop(ctx);
                        confirmAction(
                          '开启虚拟组网？',
                          '此操作将请求创建虚拟网卡并修改本机网络配置。请先确认当前核心具有管理员权限，并安装 Wintun。',
                          () => c.gateway.deviceAction(
                            d.key.isEmpty ? d.name : d.key,
                            'tun',
                          ),
                          '虚拟组网请求已完成',
                        );
                      }
                    : null,
                icon: const Icon(Icons.lan_outlined, size: 17),
                label: Text(d.tun.isEmpty ? '开启虚拟组网' : '虚拟组网已开启'),
              ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('关闭'),
          ),
          FilledButton(
            onPressed: d.online
                ? () {
                    Navigator.pop(ctx);
                    accessService(initialDevice: d);
                  }
                : null,
            child: const Text('访问服务'),
          ),
        ],
      ),
    );
  }

  Widget detailLine(String label, String value) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 8),
    child: Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          width: 85,
          child: Text(label, style: const TextStyle(fontSize: 12)),
        ),
        Expanded(
          child: SelectableText(
            value,
            style: TextStyle(fontSize: 12, color: ink),
          ),
        ),
      ],
    ),
  );

  Future<void> publishService() async {
    final ip = TextEditingController(text: '127.0.0.1'),
        port = TextEditingController(),
        note = TextEditingController();
    var protocol = 'tcp';
    final form = GlobalKey<FormState>();
    final yes = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setLocal) => AlertDialog(
          title: const Text('发布本地服务'),
          content: SizedBox(
            width: 460,
            child: Form(
              key: form,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  infoBox(
                    '只向已连接、通过授权的设备提供服务。发布前请确保本地应用正在运行。',
                    Icons.verified_user_outlined,
                  ),
                  const SizedBox(height: 18),
                  TextFormField(
                    controller: note,
                    decoration: const InputDecoration(
                      labelText: '服务备注',
                      hintText: '例如：我的开发网站',
                    ),
                  ),
                  const SizedBox(height: 15),
                  Row(
                    children: [
                      Expanded(
                        flex: 2,
                        child: TextFormField(
                          controller: ip,
                          decoration: const InputDecoration(labelText: '服务 IP'),
                          validator: (s) =>
                              s == null ||
                                  !RegExp(
                                    r'^(\d{1,3}\.){3}\d{1,3}$',
                                  ).hasMatch(s) ||
                                  s.split('.').any((p) => int.parse(p) > 255)
                              ? '请输入 IPv4 地址'
                              : null,
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: TextFormField(
                          controller: port,
                          decoration: const InputDecoration(
                            labelText: '端口',
                            hintText: '3000',
                          ),
                          keyboardType: TextInputType.number,
                          validator: (s) => validPort(s ?? ''),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 17),
                  SegmentedButton<String>(
                    segments: const [
                      ButtonSegment(value: 'tcp', label: Text('TCP')),
                      ButtonSegment(value: 'udp', label: Text('UDP')),
                    ],
                    selected: {protocol},
                    onSelectionChanged: (s) =>
                        setLocal(() => protocol = s.first),
                  ),
                ],
              ),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: const Text('取消'),
            ),
            FilledButton(
              onPressed: () {
                if (form.currentState!.validate()) Navigator.pop(ctx, true);
              },
              child: const Text('发布服务'),
            ),
          ],
        ),
      ),
    );
    if (yes == true) {
      await perform(
        () => c.gateway.publish(ip.text, protocol, port.text, note.text),
        success: '本地服务已发布',
      );
    }
    Future<void>.delayed(const Duration(milliseconds: 400), () {
      ip.dispose();
      port.dispose();
      note.dispose();
    });
  }

  Future<void> accessService({Device? initialDevice}) async {
    final devices = c.snapshot.devices.where((d) => d.online).toList();
    if (devices.isEmpty) {
      toast('先连接一台设备，再访问它发布的服务');
      return;
    }
    var selected = initialDevice ?? devices.first;
    List<PublishedService> services = [];
    PublishedService? chosen;
    bool fetching = true;
    String? remoteError;
    final addr = TextEditingController(text: '127.0.0.1:15000');
    final form = GlobalKey<FormState>();
    Future<void> load(StateSetter setLocal, BuildContext ctx) async {
      final target = selected.key.isEmpty ? selected.name : selected.key;
      setLocal(() {
        fetching = true;
        remoteError = null;
        chosen = null;
      });
      try {
        final list = await c.gateway.remoteServices(target);
        if (ctx.mounted &&
            target == (selected.key.isEmpty ? selected.name : selected.key)) {
          setLocal(() {
            services = list;
            chosen = list.firstOrNull;
          });
        }
      } catch (e) {
        if (ctx.mounted &&
            target == (selected.key.isEmpty ? selected.name : selected.key)) {
          setLocal(() => remoteError = AppController.readableError(e));
        }
      } finally {
        if (ctx.mounted &&
            target == (selected.key.isEmpty ? selected.name : selected.key)) {
          setLocal(() => fetching = false);
        }
      }
    }

    bool requested = false;
    final yes = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setLocal) {
          if (!requested) {
            requested = true;
            WidgetsBinding.instance.addPostFrameCallback(
              (_) => load(setLocal, ctx),
            );
          }
          return AlertDialog(
            title: const Text('访问远端服务'),
            content: SizedBox(
              width: 490,
              child: Form(
                key: form,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    DropdownButtonFormField<String>(
                      initialValue: selected.key,
                      decoration: const InputDecoration(labelText: '选择设备'),
                      items: [
                        for (final d in devices)
                          DropdownMenuItem(value: d.key, child: Text(d.name)),
                      ],
                      onChanged: (v) {
                        selected = devices.firstWhere((d) => d.key == v);
                        load(setLocal, ctx);
                      },
                    ),
                    const SizedBox(height: 18),
                    if (fetching)
                      const Padding(
                        padding: EdgeInsets.all(20),
                        child: Center(child: CircularProgressIndicator()),
                      ),
                    if (remoteError != null)
                      Text(
                        remoteError!,
                        style: const TextStyle(color: Colors.red),
                      ),
                    if (!fetching && remoteError == null && services.isEmpty)
                      const Padding(
                        padding: EdgeInsets.all(14),
                        child: Text('这台设备还没有发布服务'),
                      ),
                    if (!fetching && services.isNotEmpty) ...[
                      DropdownButtonFormField<String>(
                        key: ValueKey(
                          '${selected.key}:${services.map((s) => s.name).join(',')}',
                        ),
                        initialValue: chosen?.name,
                        isExpanded: true,
                        decoration: const InputDecoration(labelText: '选择服务'),
                        items: [
                          for (final s in services)
                            DropdownMenuItem(
                              value: s.name,
                              child: Text(
                                '${s.note.isEmpty ? s.address : s.note} · ${s.protocol.toUpperCase()}',
                                overflow: TextOverflow.ellipsis,
                              ),
                            ),
                        ],
                        onChanged: (v) => setLocal(
                          () =>
                              chosen = services.firstWhere((s) => s.name == v),
                        ),
                      ),
                      const SizedBox(height: 18),
                      TextFormField(
                        controller: addr,
                        decoration: const InputDecoration(labelText: '映射到本机地址'),
                        validator: (s) {
                          if (s == null || !s.startsWith('127.0.0.1:')) {
                            return '请使用 127.0.0.1:端口，避免暴露本机服务';
                          }
                          return validAddress(s);
                        },
                      ),
                      const SizedBox(height: 14),
                      const Text(
                        '端口映射建立后，你可以通过这个本地地址访问对方的服务。请使用未被占用的端口。',
                        style: TextStyle(fontSize: 11, height: 1.7),
                      ),
                    ],
                  ],
                ),
              ),
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.pop(ctx, false),
                child: const Text('取消'),
              ),
              FilledButton(
                onPressed: fetching || chosen == null
                    ? null
                    : () {
                        if (form.currentState!.validate()) {
                          Navigator.pop(ctx, true);
                        }
                      },
                child: const Text('开始访问'),
              ),
            ],
          );
        },
      ),
    );
    if (yes == true && chosen != null) {
      await perform(
        () => c.gateway.openService(
          selected.key.isEmpty ? selected.name : selected.key,
          chosen!.name,
          addr.text,
        ),
        success: '服务映射已建立',
      );
    }
    Future<void>.delayed(const Duration(milliseconds: 400), addr.dispose);
  }

  Future<void> serviceDetails(ActiveService s) async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('服务访问详情'),
        content: SizedBox(
          width: 460,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              detailLine('服务', serviceLabel(s.name)),
              detailLine('设备', s.device),
              detailLine('协议', s.protocol.toUpperCase()),
              detailLine('本机地址', s.local),
              detailLine('远端地址', s.remote),
              const SizedBox(height: 12),
              infoBox('请使用适合该服务的应用访问，例如浏览器、SSH 或游戏客户端。', Icons.info_outline),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => copy(s.local, '本机访问地址'),
            child: const Text('复制地址'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('关闭'),
          ),
        ],
      ),
    );
  }

  Future<void> showTopology() async {
    final future = c.gateway.topology();
    await showDialog<void>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: const Text('网络地图'),
        content: SizedBox(
          width: 490,
          height: 340,
          child: FutureBuilder<NetworkTopology>(
            future: future,
            builder: (context, snapshot) {
              if (snapshot.hasError) {
                return const Text('读取网络地图失败，请检查本地核心连接后重试。');
              }
              final graph = snapshot.data;
              if (graph == null) {
                return const Center(child: CircularProgressIndicator());
              }
              String label(String key) => key == c.snapshot.publicKey
                  ? '本机'
                  : c.snapshot.devices
                            .where((d) => d.key == key)
                            .firstOrNull
                            ?.name ??
                        shortKey(key);
              final edges = <Widget>[
                if (graph.partial)
                  const ListTile(title: Text('部分节点未响应或达到查询上限')),
                for (final row in graph.peers.entries)
                  for (final peer in row.value)
                    ListTile(
                      title: Text('${label(row.key)} → ${label(peer)}'),
                      subtitle: Text(
                        graph.relays[row.key]?[peer] != null
                            ? '经 ${label(graph.relays[row.key]![peer]!)} 中继'
                            : '直连',
                      ),
                    ),
              ];
              return edges.isEmpty
                  ? const Center(child: Text('暂无线上的设备连接'))
                  : ListView(children: edges);
            },
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(dialogContext),
            child: const Text('关闭'),
          ),
        ],
      ),
    );
  }

  Future<void> toggleTun(bool enabled) async {
    if (enabled) {
      await confirmAction(
        '开启 TUN 模式组网？',
        '双方必须先互相信任、建立设备连接，并在各自设置中开启 TUN。Windows 核心需要管理员权限和 Wintun。开启后系统自动协商虚拟网卡、路由及本地解析；开关打开不代表虚拟网络已建立，请以设备详情中的虚拟地址为准。',
        () => c.gateway.setTunEnabled(true),
        '已允许 TUN 组网，双方就绪后自动协商',
      );
    } else {
      await perform(
        () => c.gateway.setTunEnabled(false),
        success: '已关闭 TUN 组网；设备连接和普通服务转发继续保持',
      );
    }
  }

  Future<void> addTrustedNode() async {
    final key = TextEditingController(), label = TextEditingController();
    final form = GlobalKey<FormState>();
    final result = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('添加信任节点'),
        content: SizedBox(
          width: 500,
          child: SingleChildScrollView(
            child: Form(
              key: form,
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    '第 1 步：在这里保存对方的完整设备公钥。\n第 2 步：把你的公钥交给对方，让对方也添加信任。\n第 3 步：双方完成后，再通过公钥发现或地址连接。',
                    style: TextStyle(fontSize: 12, height: 1.8),
                  ),
                  const SizedBox(height: 16),
                  TextFormField(
                    controller: key,
                    maxLines: 2,
                    decoration: const InputDecoration(
                      labelText: '对方设备公钥',
                      hintText: '64 位十六进制公钥，非 GX1 激活 Key',
                    ),
                    validator: (v) {
                      final k = (v ?? '').trim().toLowerCase();
                      if (!RegExp(r'^[a-f0-9]{64}$').hasMatch(k)) {
                        return '请输入完整的 64 位设备公钥';
                      }
                      if (k == c.snapshot.publicKey) return '请添加对方的公钥，不能添加本机';
                      return null;
                    },
                  ),
                  const SizedBox(height: 12),
                  TextFormField(
                    controller: label,
                    decoration: const InputDecoration(
                      labelText: '节点备注（可选）',
                      hintText: '例如：panda 的笔记本',
                    ),
                    validator: (v) =>
                        RegExp(r'[\r\n\x00=]').hasMatch(v ?? '') ||
                            (v ?? '').startsWith('@lighthouse:')
                        ? '备注包含无效或保留内容'
                        : null,
                  ),
                  const SizedBox(height: 12),
                  TextButton.icon(
                    onPressed: c.snapshot.publicKey.isEmpty
                        ? null
                        : () => copy(c.snapshot.publicKey, '本机公钥，请交给对方添加信任'),
                    icon: const Icon(Icons.copy, size: 16),
                    label: const Text('复制本机公钥给对方'),
                  ),
                  const Text(
                    '这里只保存本机信任，不会自动连接，也不能替对方授权。',
                    style: TextStyle(fontSize: 12, height: 1.7),
                  ),
                ],
              ),
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          FilledButton(
            onPressed: () {
              if (form.currentState!.validate()) Navigator.pop(ctx, true);
            },
            child: const Text('添加信任'),
          ),
        ],
      ),
    );
    if (result == true) {
      await perform(
        () => c.gateway.trust(key.text.trim().toLowerCase(), label.text.trim()),
        success: '已添加本机信任。请让对方也添加你的公钥，然后再连接',
      );
    }
    Future<void>.delayed(const Duration(milliseconds: 400), () {
      key.dispose();
      label.dispose();
    });
  }

  Future<void> trustList() async {
    await showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('信任的设备'),
        content: SizedBox(
          width: 550,
          height: 300,
          child: ListenableBuilder(
            listenable: c,
            builder: (context, child) => ListView(
              children: [
                if (c.snapshot.trustedDevices.isEmpty)
                  empty(
                    '尚未添加信任设备',
                    '先添加对方公钥，再让对方添加本机公钥；双方完成信任后才能通信。',
                    Icons.verified_user_outlined,
                  ),
                for (final entry in c.snapshot.trustedDevices.entries)
                  ListTile(
                    title: Text(
                      entry.value.isEmpty ? '未命名设备' : entry.value,
                      style: const TextStyle(fontSize: 13),
                    ),
                    subtitle: Text(
                      shortKey(entry.key),
                      style: const TextStyle(fontSize: 11),
                    ),
                    trailing: IconButton(
                      tooltip: '撤销信任',
                      onPressed: c.busy
                          ? null
                          : () => confirmAction(
                              '撤销此设备的信任？',
                              '之后的新连接将被拒绝。已有连接请在设备页手动断开。',
                              () =>
                                  c.gateway.trust(entry.key, '', remove: true),
                              '已撤销设备信任',
                            ),
                      icon: const Icon(Icons.delete_outline, size: 19),
                    ),
                  ),
              ],
            ),
          ),
        ),
        actions: [
          FilledButton.icon(
            onPressed: c.connected && !c.busy ? addTrustedNode : null,
            icon: const Icon(Icons.add, size: 16),
            label: const Text('添加信任节点'),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('关闭'),
          ),
        ],
      ),
    );
  }
}
