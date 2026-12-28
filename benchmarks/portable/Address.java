import com.anyvali.interchange.Importer;
import com.anyvali.interchange.JsonHelper;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Map;

class Address {
    @SuppressWarnings("unchecked")
    public static void main(String[] args) throws Exception {
        var doc = JsonHelper.parseJson(Files.readString(Path.of("address.json")));
        var schema = Importer.importSchema((Map<String, Object>) doc);
        var good = Map.of("name","User","city","Durban","postcode","4001","extra",true);
        var bad = Map.of("name","User","city","Durban","postcode","X","extra",true);
        if (!schema.safeParse(good).success() || schema.safeParse(bad).success())
            throw new AssertionError("Unexpected result");
        for (int j=0; j<6; j++) {
            int count=0;
            long start = System.nanoTime();
            for (int i=0; i<10000; i++)
                if (schema.safeParse(i%2==0 ? good : bad).success()) count++;
            long elapsed = System.nanoTime() - start;
            if (count!=5000) throw new AssertionError("Unexpected count");
            System.out.println("ns " + elapsed);
        }
    }
}
