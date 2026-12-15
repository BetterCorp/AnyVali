package com.anyvali

import com.anyvali.interchange.Importer
import kotlinx.serialization.json.*
import org.junit.jupiter.api.Test
import org.junit.jupiter.api.assertThrows
import kotlin.test.assertEquals

class DocumentExtensionTest {
    @Test
    fun `semantic extensions fail closed`() {
        for (namespace in listOf("vendor", "kotlin", "default")) {
            fun document(extension: JsonElement) = buildJsonObject {
                put("root", buildJsonObject { put("kind", "string") })
                put("extensions", buildJsonObject { put(namespace, extension) })
            }
            val error = assertThrows<ValidationError> {
                Importer.importFromJsonObject(document(buildJsonObject { put("_criticality", "semantic") }))
            }
            assertEquals(IssueCodes.UNSUPPORTED_EXTENSION, error.issues.first().code)
            for (invalid in listOf(JsonNull, JsonPrimitive(true), JsonPrimitive("unknown"))) {
                assertThrows<IllegalArgumentException> {
                    Importer.importFromJsonObject(document(buildJsonObject { put("_criticality", invalid) }))
                }
            }
            for (extension in listOf(buildJsonObject {}, buildJsonObject { put("_criticality", "informational") })) {
                Importer.importFromJsonObject(document(extension))
            }
            assertThrows<IllegalArgumentException> { Importer.importFromJsonObject(document(JsonPrimitive("invalid"))) }
        }
    }
    @Test
    fun `nested semantic extension fails closed`() {
        val error = assertThrows<ValidationError> {
            Importer.importFromJson("""{"root":{"kind":"array","items":{"kind":"string","extensions":{"vendor":{"_criticality":"semantic"}}}}}""")
        }
        assertEquals(IssueCodes.UNSUPPORTED_EXTENSION, error.issues.first().code)
    }
}
