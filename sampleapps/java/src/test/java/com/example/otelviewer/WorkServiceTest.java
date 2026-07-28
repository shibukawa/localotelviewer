package com.example.otelviewer;

import io.micronaut.test.extensions.junit5.annotation.MicronautTest;
import jakarta.inject.Inject;
import org.junit.jupiter.api.Test;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.assertThrows;

@MicronautTest(environments = "test")
class WorkServiceTest {
    @Inject
    WorkService workService;

    @Test
    void generatesWork() {
        var result = workService.run(10);
        assertEquals(10, result.iterations());
        assertTrue(result.result() > 0);
        assertTrue(result.elapsedMillis() >= 0);
    }

    @Test
    void canForceALateWorkflowFailure() {
        assertThrows(IllegalStateException.class, () -> workService.run(10, true));
    }
}
