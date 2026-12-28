import com.anyvali.interchange.Importer
import java.io.File

fun main() {
    val (schema, definitions) = Importer.importFromJson(File("address.json").readText())
    val good = mapOf("name" to "User", "city" to "Durban", "postcode" to "4001", "extra" to true)
    val bad = good + ("postcode" to "X")
    fun parse(input: Map<String, Any>) = schema.safeParse(input, definitions).isSuccess
    check(parse(good) && !parse(bad))
    repeat(6) {
        var count = 0
        val start = System.nanoTime()
        repeat(10000) { if (parse(if (it % 2 == 0) good else bad)) count++ }
        val elapsed = System.nanoTime() - start
        check(count == 5000)
        println("ns $elapsed")
    }
}
