package com.example.otelviewer;

import io.micronaut.http.HttpResponse;
import io.micronaut.http.MediaType;
import io.micronaut.http.annotation.Controller;
import io.micronaut.http.annotation.Get;
import io.micronaut.http.annotation.QueryValue;
import io.micronaut.core.annotation.Nullable;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.Map;
import java.util.concurrent.ThreadLocalRandom;

@Controller
public class SampleController {
    private static final Logger LOG = LoggerFactory.getLogger(SampleController.class);
    private final WorkService workService;

    public SampleController(WorkService workService) {
        this.workService = workService;
    }

    @Get(uri = "/", produces = MediaType.APPLICATION_JSON)
    public Map<String, Object> index() {
        return Map.of(
                "service", "micronaut-otel-sample",
                "endpoints", new String[]{"/work?iterations=250000", "/error", "/healthz"},
                "signals", new String[]{"traces", "metrics", "logs", "JFR profiles"}
        );
    }

    @Get(uri = "/work{?iterations}", produces = MediaType.APPLICATION_JSON)
    public WorkService.WorkResult work(@QueryValue(defaultValue = "250000") int iterations,
                                       @Nullable @QueryValue Boolean error) {
        boolean shouldFail = error != null ? error : ThreadLocalRandom.current().nextInt(100) < 12;
        return workService.run(iterations, shouldFail);
    }

    @Get("/error")
    public HttpResponse<Map<String, String>> error() {
        var exception = new IllegalStateException("intentional sample failure");
        LOG.error("intentional request failure", exception);
        return HttpResponse.serverError(Map.of("error", exception.getMessage()));
    }

    @Get("/healthz")
    public HttpResponse<?> health() {
        return HttpResponse.noContent();
    }
}
