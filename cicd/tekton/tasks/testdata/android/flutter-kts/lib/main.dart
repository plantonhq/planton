import 'package:flutter/widgets.dart';
import 'package:path_provider/path_provider.dart';

void main() {
  runApp(const StoreApp());
}

class StoreApp extends StatelessWidget {
  const StoreApp({super.key});

  @override
  Widget build(BuildContext context) {
    return FutureBuilder(
      future: getTemporaryDirectory(),
      builder: (context, snapshot) => Center(
        child: Text(
          'Built by Planton${snapshot.hasData ? '' : '...'}',
          textDirection: TextDirection.ltr,
        ),
      ),
    );
  }
}
