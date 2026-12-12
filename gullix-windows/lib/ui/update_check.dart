part of 'app.dart';

extension _UpdateDialogs on _GullixShellState {
  Future<void> _checkForUpdatesAtStartup() async {
    final check = _releaseCheck = Future.sync(widget.loadRelease);
    try {
      final release = await check;
      if (mounted && !_showingUpdate && release.newer) {
        _pendingUpdate = release;
        _scheduleUpdateDialog();
      }
    } on Exception {
      // Startup checks are silent when the release service is unavailable.
    } finally {
      if (identical(_releaseCheck, check)) _releaseCheck = null;
    }
  }

  void _scheduleUpdateDialog() {
    if (_pendingUpdate == null) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final release = _pendingUpdate;
      if (!mounted ||
          release == null ||
          _showingConnectionRequest ||
          _showingUpdate ||
          ModalRoute.of(context)?.isCurrent != true) {
        return;
      }
      _pendingUpdate = null;
      unawaited(_showUpdate(Future.value(release), automatic: true));
    });
    WidgetsBinding.instance.ensureVisualUpdate();
  }

  Future<void> checkForUpdates() {
    if (_showingUpdate) return Future.value();
    final pending = _pendingUpdate;
    _pendingUpdate = null;
    return _showUpdate(
      pending == null
          ? _releaseCheck ?? Future.sync(widget.loadRelease)
          : Future.value(pending),
    );
  }

  Future<void> _showUpdate(
    Future<ReleaseInfo> check, {
    bool automatic = false,
  }) async {
    _showingUpdate = true;
    try {
      final download = await showDialog<bool>(
        context: context,
        builder: (context) => FutureBuilder<ReleaseInfo>(
          future: check,
          builder: (context, snapshot) {
            final release = snapshot.data;
            final available = release != null && release.newer;
            return AlertDialog(
              scrollable: true,
              title: Text(
                automatic
                    ? c.tr('发现新版本', 'Update available')
                    : c.tr('检查更新', 'Check for updates'),
              ),
              content: SizedBox(
                width: 480,
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(switch (snapshot) {
                      _ when snapshot.hasError => c.tr(
                        '暂时无法获取官网版本，请稍后再试。',
                        'The release is unavailable. Try again later.',
                      ),
                      _ when release == null => c.tr(
                        '正在检查官网发布版本…',
                        'Checking the latest release…',
                      ),
                      _ when available => c.tr(
                        '可以更新到 ${release.version}（当前 $gullixVersion）。',
                        'Version ${release.version} is available (installed: $gullixVersion).',
                      ),
                      _ => c.tr(
                        '当前版本 $gullixVersion 无需更新。',
                        'Version $gullixVersion is up to date.',
                      ),
                    }),
                    if (available) ...[
                      const Divider(height: 28),
                      Text(
                        c.tr('更新内容', 'Release notes'),
                        style: Theme.of(context).textTheme.titleSmall,
                      ),
                      const SizedBox(height: 8),
                      SelectableText(
                        release.notes.isEmpty
                            ? c.tr('暂无发布说明。', 'Release notes are unavailable.')
                            : release.notes,
                      ),
                    ],
                  ],
                ),
              ),
              actions: [
                TextButton(
                  onPressed: () => Navigator.pop(context),
                  child: Text(c.tr('关闭', 'Close')),
                ),
                if (available)
                  FilledButton(
                    onPressed: () => Navigator.pop(context, true),
                    child: Text(c.tr('官网下载', 'Download')),
                  ),
              ],
            );
          },
        ),
      );
      if (download == true && mounted) {
        await openWebAddress(ReleaseInfo.download.toString());
      }
    } finally {
      _showingUpdate = false;
    }
  }
}
