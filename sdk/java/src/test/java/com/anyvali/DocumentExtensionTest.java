package com.anyvali;

import com.anyvali.interchange.Importer;
import org.junit.jupiter.api.Test;
import java.util.*;
import static org.junit.jupiter.api.Assertions.*;

class DocumentExtensionTest {
    @Test
    void semanticExtensionsFailClosed() {
        for (String namespace : List.of("vendor", "java", "default")) {
            var doc = new HashMap<String, Object>();
            doc.put("root", Map.of("kind", "string"));
            doc.put("extensions", Map.of(namespace, Map.of("_criticality", "semantic")));
            var error = assertThrows(ValidationError.class, () -> Importer.importSchema(doc));
            assertEquals(IssueCodes.UNSUPPORTED_EXTENSION, error.getIssues().get(0).code());
            for (Object invalid : List.of(true, "unknown", List.of())) {
                doc.put("extensions", Map.of(namespace, Map.of("_criticality", invalid)));
                assertThrows(IllegalArgumentException.class, () -> Importer.importSchema(doc));
            }
            for (var extension : List.of(Map.of(), Map.of("_criticality", "informational"))) {
                doc.put("extensions", Map.of(namespace, extension));
                assertNotNull(Importer.importSchema(doc));
            }
            doc.put("extensions", Map.of(namespace, "invalid"));
            assertThrows(IllegalArgumentException.class, () -> Importer.importSchema(doc));
        }
    }
    @Test
    void nestedSemanticExtensionFailsClosed() {
        var root = Map.of("kind", "array", "items", Map.of("kind", "string", "extensions",
                Map.of("vendor", Map.of("_criticality", "semantic"))));
        var error = assertThrows(ValidationError.class, () -> Importer.importSchema(Map.of("root", root)));
        assertEquals(IssueCodes.UNSUPPORTED_EXTENSION, error.getIssues().get(0).code());
    }
}
