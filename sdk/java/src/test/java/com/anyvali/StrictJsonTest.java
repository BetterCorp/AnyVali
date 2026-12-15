package com.anyvali;

import com.anyvali.interchange.JsonHelper;
import org.junit.jupiter.api.Test;
import java.util.List;
import static org.junit.jupiter.api.Assertions.*;

class StrictJsonTest {
    @Test
    void requiresOneCompleteJsonValue() {
        for (String invalid : List.of("{} {}", "true false", "null trailing", "01", "1.", ".5", "1.e2",
                "\"\\q\"", "\"line\nfeed\"", "\"\\u12\"", "" + (char) 11 + "{}")) {
            assertThrows(IllegalArgumentException.class, () -> JsonHelper.parseJson(invalid), invalid);
        }
        assertEquals(12.5, JsonHelper.parseJson(" \t12.5\r\n"));
        assertEquals("line\nfeed", JsonHelper.parseJson("\"line\\nfeed\""));
        assertEquals(List.of(0, -1, 2.5), JsonHelper.parseJson("[0,-1,2.5]"));
    }
}
