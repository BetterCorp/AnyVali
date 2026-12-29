import com.anyvali.interchange.Importer;
import com.anyvali.interchange.JsonHelper;
import com.fasterxml.jackson.databind.ObjectMapper;
import com.networknt.schema.JsonSchemaFactory;
import com.networknt.schema.SpecVersion;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.List;
import java.util.Map;
import java.util.function.IntPredicate;
import java.util.stream.IntStream;

class Address {
    record Check(String name, IntPredicate validate) {}

    @SuppressWarnings("unchecked")
    public static void main(String[] args) throws Exception {
        var mapper = new ObjectMapper();
        System.err.println("Jackson Databind " + mapper.version());
        var doc = JsonHelper.parseJson(Files.readString(Path.of("address.json")));
        var schema = Importer.importSchema((Map<String, Object>) doc);
        var reference = JsonSchemaFactory.getInstance(SpecVersion.VersionFlag.V7)
            .getSchema(Files.readString(Path.of("address.schema.json")));
        var json = Files.readString(Path.of("cases.json"));
        var inputs = (List<?>) JsonHelper.parseJson(json);
        var nodes = mapper.readTree(json);
        var checks = List.of(
            new Check("AnyVali", i -> schema.safeParse(inputs.get(i)).success()),
            new Check("networknt", i -> reference.validate(nodes.get(i)).isEmpty()));
        for (var check : checks) {
            for (int i = 0; i < inputs.size(); i++)
                if (check.validate.test(i) != (i % 2 == 0))
                    throw new AssertionError(check.name + " failed case " + i);
        }
        for (int round = 0; round < 6; round++) {
            for (int j = 0; j < checks.size(); j++) {
                var check = checks.get((round + j) % checks.size());
                for (String mode : List.of("valid", "invalid", "mixed")) {
                    int[] indices = IntStream.range(0, inputs.size())
                        .filter(i -> mode.equals("mixed") || (i % 2 == 0) == mode.equals("valid"))
                        .toArray();
                    int count = 0;
                    long start = System.nanoTime();
                    for (int i = 0; i < 5000; i++)
                        if (check.validate.test(indices[i % indices.length])) count++;
                    long elapsed = System.nanoTime() - start;
                    int expected = mode.equals("mixed") ? 2500 : mode.equals("valid") ? 5000 : 0;
                    if (count != expected) throw new AssertionError(check.name);
                    System.out.println("ns " + check.name + " " + mode + " " + elapsed);
                }
            }
        }
    }
}
