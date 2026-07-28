package com.example.otelviewer;

import io.micronaut.core.annotation.ReflectiveAccess;
import io.opentelemetry.api.common.AttributeKey;
import io.opentelemetry.api.metrics.DoubleHistogram;
import io.opentelemetry.api.metrics.LongCounter;
import io.opentelemetry.api.metrics.LongUpDownCounter;
import io.opentelemetry.api.trace.Span;
import io.opentelemetry.api.trace.StatusCode;
import io.opentelemetry.api.trace.Tracer;
import io.opentelemetry.api.OpenTelemetry;
import io.opentelemetry.context.Scope;
import io.opentelemetry.instrumentation.annotations.SpanAttribute;
import io.opentelemetry.instrumentation.annotations.WithSpan;
import jakarta.inject.Singleton;
import jdk.jfr.Description;
import jdk.jfr.Event;
import jdk.jfr.Label;
import org.slf4j.Logger;
import org.slf4j.LoggerFactory;

import java.util.List;
import java.util.concurrent.ThreadLocalRandom;

@Singleton
public class WorkService {
    private static final Logger LOG = LoggerFactory.getLogger(WorkService.class);
    private static final AttributeKey<String> OUTCOME = AttributeKey.stringKey("sample.outcome");
    private static final List<String> DEMO_STAGES = List.of(
            "authenticate", "load-customer", "catalog-lookup", "reserve-inventory", "calculate-price",
            "apply-discount", "fraud-check", "authorize-payment", "create-shipment", "send-notification");

    private final Tracer tracer;
    private final LongCounter requests;
    private final LongCounter iterations;
    private final LongUpDownCounter activeRequests;
    private final DoubleHistogram duration;

    public WorkService(OpenTelemetry openTelemetry) {
        tracer = openTelemetry.getTracer("localotelviewer/sampleapps/java");
        var meter = openTelemetry.getMeter("localotelviewer/sampleapps/java");
        requests = meter.counterBuilder("sample.requests")
                .setDescription("Completed sample requests")
                .build();
        iterations = meter.counterBuilder("sample.work.iterations")
                .setDescription("CPU work iterations")
                .build();
        activeRequests = meter.upDownCounterBuilder("sample.requests.active")
                .setDescription("Requests currently doing work")
                .build();
        duration = meter.histogramBuilder("sample.work.duration")
                .setUnit("ms")
                .setDescription("CPU work duration")
                .build();
    }

    public WorkResult run(@SpanAttribute("sample.iterations") int requestedIterations) {
        return run(requestedIterations, false);
    }

    @WithSpan("checkout.workflow")
    public WorkResult run(@SpanAttribute("sample.iterations") int requestedIterations,
                          @SpanAttribute("demo.force_failure") boolean forceFailure) {
        int count = Math.max(1, Math.min(requestedIterations, 10_000_000));
        long started = System.nanoTime();
        activeRequests.add(1);
        String orderId = "ord-" + ThreadLocalRandom.current().nextInt(100_000, 1_000_000);
        int failureStage = forceFailure
                ? ThreadLocalRandom.current().nextInt(DEMO_STAGES.size() - 2, DEMO_STAGES.size())
                : -1;

        var event = new WorkProfileEvent();
        event.iterations = count;
        event.begin();
        try (Scope ignored = Span.current().makeCurrent()) {
            Span.current().setAttribute("demo.order.id", orderId);
            Span.current().setAttribute("demo.items.count", ThreadLocalRandom.current().nextInt(1, 9));
            Span.current().setAttribute("demo.order.amount", ThreadLocalRandom.current().nextDouble(25, 500));

            long result = 0;
            for (int index = 0; index < DEMO_STAGES.size(); index++) {
                String stageName = DEMO_STAGES.get(index);
                Span stage = tracer.spanBuilder("checkout." + stageName).startSpan();
                try (Scope stageScope = stage.makeCurrent()) {
                    int latencyMs = ThreadLocalRandom.current().nextInt(6, 36);
                    stage.setAttribute("demo.stage.index", index + 1L);
                    stage.setAttribute("demo.stage.latency_ms", latencyMs);
                    stage.setAttribute("demo.region", List.of("ap-northeast-1", "us-west-2", "eu-west-1")
                            .get(ThreadLocalRandom.current().nextInt(3)));
                    Thread.sleep(latencyMs);
                    if (index == failureStage) {
                        throw new IllegalStateException(stageName + " rejected order " + orderId);
                    }
                    result += cpuWork(Math.max(1, count / DEMO_STAGES.size())) + index;
                    stage.setAttribute("demo.stage.result", result);
                    LOG.info("checkout stage completed: order_id={}, stage={}, latency_ms={}", orderId, stageName, latencyMs);
                } catch (InterruptedException exception) {
                    Thread.currentThread().interrupt();
                    stage.recordException(exception);
                    stage.setStatus(StatusCode.ERROR, "interrupted");
                    throw new IllegalStateException("checkout interrupted", exception);
                } catch (RuntimeException exception) {
                    stage.recordException(exception);
                    stage.setStatus(StatusCode.ERROR, exception.getMessage());
                    LOG.error("checkout stage failed: order_id={}, stage={}", orderId, stageName, exception);
                    throw exception;
                } finally {
                    stage.end();
                }
            }
            double elapsedMs = (System.nanoTime() - started) / 1_000_000.0;

            Span.current().setAttribute("sample.result", result);
            requests.add(1, io.opentelemetry.api.common.Attributes.of(OUTCOME, "success"));
            iterations.add(count);
            duration.record(elapsedMs);
            LOG.info("checkout completed: order_id={}, iterations={}, result={}, elapsed_ms={}", orderId, count, result, elapsedMs);

            event.result = result;
            event.elapsedNanos = System.nanoTime() - started;
            return new WorkResult(count, result, elapsedMs);
        } catch (RuntimeException exception) {
            Span.current().recordException(exception);
            requests.add(1, io.opentelemetry.api.common.Attributes.of(OUTCOME, "error"));
            LOG.error("work failed", exception);
            throw exception;
        } finally {
            event.commit();
            activeRequests.add(-1);
        }
    }

    private static long cpuWork(int count) {
        long value = 0;
        for (int i = 1; i <= count; i++) {
            value += (long) Math.sqrt((double) i * 31) % 97;
        }
        return value;
    }

    @ReflectiveAccess
    public record WorkResult(int iterations, long result, double elapsedMillis) {
    }

    @Label("Sample CPU Work")
    @Description("CPU workload generated by the localotelviewer Micronaut sample")
    static class WorkProfileEvent extends Event {
        @Label("Iterations")
        int iterations;

        @Label("Result")
        long result;

        @Label("Elapsed Time")
        @jdk.jfr.Timespan(jdk.jfr.Timespan.NANOSECONDS)
        long elapsedNanos;
    }
}
