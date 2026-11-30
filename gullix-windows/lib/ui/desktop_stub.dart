import '../core/controller.dart';
import 'package:url_launcher/url_launcher.dart';

Future<void> initializeDesktop(AppController controller) async {}
Future<void> setStartup(bool value) async {}
Future<void> minimizeWindow() async {}
Future<void> maximizeWindow() async {}
Future<void> closeWindow() async {}
Future<void> revealWindowForApproval() async {}
Future<void> openDataDirectory(String path) async {}
Future<void> openWebAddress(String address) async {
  await launchUrl(Uri.parse(address), mode: LaunchMode.externalApplication);
}

Future<void> startWindowDrag() async {}
