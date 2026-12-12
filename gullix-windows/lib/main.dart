import 'dart:ui';

import 'package:flutter/material.dart';
import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'core/controller.dart';
import 'core/diagnostics.dart';
import 'core/gateway.dart';
import 'core/release.dart';
import 'ui/app.dart';
import 'ui/desktop.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final diagnostics = ErrorDiagnostics();
  final presentFlutterError = FlutterError.onError;
  FlutterError.onError = (details) {
    diagnostics.record(DiagnosticCode.flutterException, stack: details.stack);
    presentFlutterError?.call(details);
  };
  final platformError = PlatformDispatcher.instance.onError;
  PlatformDispatcher.instance.onError = (error, stack) {
    diagnostics.record(
      DiagnosticCode.unhandledException,
      error: error,
      stack: stack,
    );
    return platformError?.call(error, stack) ?? true;
  };
  try {
    diagnostics.initialize(await SharedPreferences.getInstance());
  } on Exception catch (error, stack) {
    diagnostics.record(DiagnosticCode.appStart, error: error, stack: stack);
  }
  LicenseRegistry.addLicense(() async* {
    yield LicenseEntryWithLineBreaks([
      'Gullix',
    ], await rootBundle.loadString('LICENSE'));
  });
  final controller = AppController(createGateway(), diagnostics: diagnostics);
  try {
    await initializeDesktop(controller);
  } catch (error, stack) {
    diagnostics.record(DiagnosticCode.appStart, error: error, stack: stack);
  }
  runApp(GullixApp(controller: controller));
  await controller.initialize();
}

class GullixApp extends StatelessWidget {
  const GullixApp({
    super.key,
    required this.controller,
    this.loadRelease = ReleaseInfo.fetch,
  });
  final AppController controller;
  final Future<ReleaseInfo> Function() loadRelease;
  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: controller,
    builder: (context, child) => MaterialApp(
      title: 'Gullix',
      debugShowCheckedModeBanner: false,
      locale: controller.english
          ? const Locale('en')
          : const Locale('zh', 'CN'),
      supportedLocales: const [Locale('zh', 'CN'), Locale('en')],
      localizationsDelegates: GlobalMaterialLocalizations.delegates,
      theme: makeTheme(Brightness.light),
      darkTheme: makeTheme(Brightness.dark),
      themeMode: controller.theme == 'dark'
          ? ThemeMode.dark
          : controller.theme == 'system'
          ? ThemeMode.system
          : ThemeMode.light,
      home: GullixShell(controller: controller, loadRelease: loadRelease),
    ),
  );
}

ThemeData makeTheme(Brightness brightness) {
  final dark = brightness == Brightness.dark;
  final scheme =
      ColorScheme.fromSeed(
        seedColor: const Color(0xFF2968E8),
        brightness: brightness,
      ).copyWith(
        primary: const Color(0xFF3778EE),
        surface: dark ? const Color(0xFF1B202A) : Colors.white,
      );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    brightness: brightness,
    fontFamily: 'Segoe UI',
    fontFamilyFallback: const ['Microsoft YaHei', 'PingFang SC', 'sans-serif'],
    scaffoldBackgroundColor: dark
        ? const Color(0xFF131720)
        : const Color(0xFFF6F8FC),
    textTheme: TextTheme(
      bodyMedium: TextStyle(
        fontSize: 13,
        color: dark ? const Color(0xFFD4DBE8) : const Color(0xFF566178),
      ),
      bodySmall: TextStyle(
        fontSize: 12,
        color: dark ? const Color(0xFF8E9AAF) : const Color(0xFF8490A5),
      ),
    ),
    dividerColor: dark ? const Color(0xFF303744) : const Color(0xFFEDF0F5),
    cardTheme: CardThemeData(
      elevation: 0,
      margin: EdgeInsets.zero,
      color: scheme.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(18),
        side: BorderSide(
          color: dark ? const Color(0xFF2A3240) : const Color(0xFFE8EDF5),
        ),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        minimumSize: const Size(0, 43),
        padding: const EdgeInsets.symmetric(horizontal: 20),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(11)),
        textStyle: const TextStyle(fontSize: 13, fontWeight: FontWeight.w600),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        minimumSize: const Size(0, 40),
        side: BorderSide(
          color: dark ? const Color(0xFF3C4659) : const Color(0xFFDDE4EF),
        ),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(10)),
        textStyle: const TextStyle(fontSize: 13),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: dark ? const Color(0xFF121721) : const Color(0xFFF7F9FC),
      contentPadding: const EdgeInsets.symmetric(horizontal: 15, vertical: 15),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(11),
        borderSide: BorderSide.none,
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(11),
        borderSide: BorderSide(
          color: dark ? const Color(0xFF303744) : const Color(0xFFE9EEF5),
        ),
      ),
    ),
    tooltipTheme: const TooltipThemeData(
      waitDuration: Duration(milliseconds: 500),
    ),
  );
}
