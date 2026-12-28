using AnyVali;
using System.Diagnostics;

var schema = V.Import(AnyValiDocument.FromJson(File.ReadAllText("address.json")));
var good = new Dictionary<string, object> {
    ["name"]="User", ["city"]="Durban", ["postcode"]="4001", ["extra"]=true
};
var bad = new Dictionary<string, object>(good) { ["postcode"]="X" };
if (!schema.SafeParse(good).Success || schema.SafeParse(bad).Success)
    throw new Exception("Unexpected result");
for (int j=0; j<6; j++) {
    int count=0;
    var start=Stopwatch.GetTimestamp();
    for (int i=0; i<10000; i++)
        if (schema.SafeParse(i%2==0 ? good : bad).Success) count++;
    var elapsed=Stopwatch.GetElapsedTime(start);
    if (count!=5000) throw new Exception("Unexpected count");
    Console.WriteLine($"ns {(long)elapsed.TotalNanoseconds}");
}
