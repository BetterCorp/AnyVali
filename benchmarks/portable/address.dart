import 'dart:convert';
import 'dart:io';
import 'package:anyvali/anyvali.dart' as av;

void main() {
  final schema = av.importSchema(jsonDecode(File('address.json').readAsStringSync()));
  final good = {'name':'User', 'city':'Durban', 'postcode':'4001', 'extra':true};
  final bad = {...good, 'postcode':'X'};
  if (!schema.safeParse(good).success || schema.safeParse(bad).success) {
    throw StateError('Unexpected result');
  }
  for (var j = 0; j < 6; j++) {
    var count = 0;
    final timer = Stopwatch()..start();
    for (var i = 0; i < 10000; i++) {
      if (schema.safeParse(i.isEven ? good : bad).success) count++;
    }
    timer.stop();
    if (count != 5000) throw StateError('Unexpected count');
    print('ns ${timer.elapsedTicks * 1000000000 ~/ timer.frequency}');
  }
}
