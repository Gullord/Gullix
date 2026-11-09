/// Recent service health, independent of one unusually fast RTT sample.
class LighthouseHealth {
  final List<bool> _samples = [];
  double? _rtt;
  double _jitter = 0;
  int consecutiveFailures = 0, consecutiveSuccesses = 0;
  double get successRate =>
      _samples.isEmpty ? 0 : _samples.where((v) => v).length / _samples.length;
  double get score =>
      (_rtt ?? 3000) +
      2 * _jitter +
      (1 - successRate) * 5000 +
      consecutiveFailures * 2000;
  void record(int? latencyMs) {
    final success = latencyMs != null;
    _samples.add(success);
    if (_samples.length > 20) _samples.removeAt(0);
    if (success) {
      final sample = latencyMs.toDouble();
      _jitter = _rtt == null ? 0 : .75 * _jitter + .25 * (sample - _rtt!).abs();
      _rtt = _rtt == null ? sample : .75 * _rtt! + .25 * sample;
      consecutiveFailures = 0;
      consecutiveSuccesses++;
    } else {
      consecutiveFailures++;
      consecutiveSuccesses = 0;
    }
  }
}
