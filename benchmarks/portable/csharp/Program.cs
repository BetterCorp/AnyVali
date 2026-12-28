using AnyVali;
using Json.Schema;
using System.Diagnostics;
using System.Text.Json;
using System.Text.Json.Nodes;

var schema = V.Import(AnyValiDocument.FromJson(File.ReadAllText("address.json")));
var reference = JsonSchema.FromText(File.ReadAllText("address.schema.json"));
var nodes = JsonNode.Parse(File.ReadAllText("cases.json")).AsArray();
// Materialize the native SDK inputs once, outside measurement.
var cases = nodes.Select(node => node.AsObject().ToDictionary(p => p.Key, p =>
    p.Value?.GetValueKind() switch {
        JsonValueKind.String => (object)p.Value.GetValue<string>(),
        JsonValueKind.Number => p.Value.GetValue<int>(),
        JsonValueKind.False or JsonValueKind.True => p.Value.GetValue<bool>(),
        _ => null
    })).ToArray();
var validators = new (string Name, Func<int,bool> Valid)[] {
    ("AnyVali", i => schema.SafeParse(cases[i]).Success),
    ("JsonSchema.Net", i => reference.Evaluate(nodes[i]).IsValid)
};
foreach (var (name, validate) in validators)
    for (int i=0; i<cases.Length; i++)
        if (validate(i) != (i%2==0)) throw new Exception($"{name} failed case {i}");

for (int round=0; round<6; round++) {
    foreach (var (name, validate) in validators) {
        foreach (var (mode, parity, expected) in new[] { ("valid",0,5000), ("invalid",1,0), ("mixed",2,2500) }) {
            var indices = Enumerable.Range(0, cases.Length).Where(i => parity==2 || i%2==parity).ToArray();
            int count=0;
            var start=Stopwatch.GetTimestamp();
            for (int i=0; i<5000; i++)
                if (validate(indices[i%indices.Length])) count++;
            var elapsed=Stopwatch.GetElapsedTime(start);
            if (count!=expected) throw new Exception(name);
            Console.WriteLine($"ns {name} {mode} {(long)elapsed.TotalNanoseconds}");
        }
    }
    Array.Reverse(validators);
}
