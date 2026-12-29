import com.anyvali.interchange.Importer
import com.fasterxml.jackson.databind.ObjectMapper
import com.networknt.schema.JsonSchemaFactory
import com.networknt.schema.SpecVersion
import java.io.File

fun main() {
    val (schema, definitions) = Importer.importFromJson(File("address.json").readText())
    val reference = JsonSchemaFactory.getInstance(SpecVersion.VersionFlag.V7)
        .getSchema(File("address.schema.json").readText())
    val mapper = ObjectMapper()
    System.err.println("Jackson Databind " + mapper.version())
    val nodes = mapper.readTree(File("cases.json"))
    val inputs = mapper.readValue(File("cases.json"), List::class.java)
    val checks = listOf(
        "AnyVali" to { i: Int -> schema.safeParse(inputs[i], definitions).isSuccess },
        "networknt" to { i: Int -> reference.validate(nodes.get(i)).isEmpty() }
    )
    for ((name, validate) in checks) {
        for (i in inputs.indices) check(validate(i) == (i % 2 == 0)) { "$name failed case $i" }
    }
    repeat(6) { round ->
        for ((name, validate) in if (round % 2 == 0) checks else checks.reversed()) {
            for ((mode, expected) in mapOf("valid" to 5000, "invalid" to 0, "mixed" to 2500)) {
                val indices = inputs.indices.filter {
                    mode == "mixed" || (it % 2 == 0) == (mode == "valid")
                }.toIntArray()
                var count = 0
                val start = System.nanoTime()
                repeat(5000) { if (validate(indices[it % indices.size])) count++ }
                val elapsed = System.nanoTime() - start
                check(count == expected) { name }
                println("ns $name $mode $elapsed")
            }
        }
    }
}
