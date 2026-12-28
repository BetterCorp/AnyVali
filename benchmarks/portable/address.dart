import 'dart:convert';
import 'dart:io';
import 'package:anyvali/anyvali.dart' as av;
import 'package:json_schema/json_schema.dart';

void main() {
  final schema = av.importSchema(jsonDecode(File('address.json').readAsStringSync()));
  final reference = JsonSchema.create(File('address.schema.json').readAsStringSync());
  final cases = jsonDecode(File('cases.json').readAsStringSync()) as List;
  final checks = <String,bool Function(dynamic)>{
    'AnyVali': (x) => schema.safeParse(x).success,
    'json_schema': (x) => reference.validate(x).isValid,
  }.entries.toList();
  for (final check in checks) {
    for (var i=0; i<cases.length; i++) {
      if (check.value(cases[i]) != i.isEven) throw StateError('${check.key} failed case $i');
    }
  }
  for (var round=0; round<6; round++) {
    for (final check in round.isEven ? checks : checks.reversed) {
      for (final batch in {'valid':5000,'invalid':0,'mixed':2500}.entries) {
        final inputs = [for (var i=0;i<cases.length;i++)
          if (batch.key=='mixed' || i.isEven==(batch.key=='valid')) cases[i]];
        var count=0;
        final timer = Stopwatch()..start();
        for (var i=0; i<5000; i++) {
          if (check.value(inputs[i % inputs.length])) count++;
        }
        timer.stop();
        if (count != batch.value) throw StateError(check.key);
        print('ns ${check.key} ${batch.key} ${timer.elapsedTicks * 1000000000 ~/ timer.frequency}');
      }
    }
  }
}
