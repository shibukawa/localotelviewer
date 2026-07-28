import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.nio.charset.StandardCharsets;
import java.time.Duration;
import java.util.ArrayList;
import java.util.List;
import java.util.concurrent.Executors;
import java.util.concurrent.ThreadLocalRandom;
import java.util.logging.Logger;

public final class SampleApp {
    private static final Logger LOG = Logger.getLogger(SampleApp.class.getName());
    private static final List<String> DEMO_STAGES = List.of("catalog", "inventory", "pricing", "payment", "notification");
    private static final HttpClient HTTP_CLIENT = HttpClient.newBuilder().connectTimeout(Duration.ofSeconds(2)).build();
    private static int serverPort;

    private SampleApp() {
    }

    public static void main(String[] args) throws IOException {
        int port = Integer.parseInt(System.getenv().getOrDefault("SAMPLE_PORT", "8080"));
        serverPort = port;
        HttpServer server = HttpServer.create(new InetSocketAddress(port), 0);
        server.createContext("/", SampleApp::index);
        server.createContext("/work", SampleApp::work);
        server.createContext("/internal", SampleApp::internalStage);
        server.createContext("/error", SampleApp::error);
        server.createContext("/healthz", exchange -> respond(exchange, 204, ""));
        server.setExecutor(Executors.newVirtualThreadPerTaskExecutor());
        server.start();
        LOG.info(() -> "Java auto-instrumentation sample listening on http://localhost:" + port);
    }

    private static void index(HttpExchange exchange) throws IOException {
        LOG.info("index requested");
        respond(exchange, 200, "otelviewer Java auto-instrumentation sample: try /work or /error\n");
    }

    private static void work(HttpExchange exchange) throws IOException {
        int iterations = queryInt(exchange.getRequestURI().getRawQuery(), "iterations", 25_000);
        iterations = Math.max(1, Math.min(iterations, 10_000_000));
        long started = System.nanoTime();
        String orderId = "ord-" + ThreadLocalRandom.current().nextInt(100_000, 1_000_000);
        String errorOption = queryValue(exchange.getRequestURI().getRawQuery(), "error");
        boolean shouldFail = "true".equals(errorOption) || (errorOption == null && ThreadLocalRandom.current().nextInt(100) < 12);
        String failureStage = shouldFail
                ? DEMO_STAGES.get(ThreadLocalRandom.current().nextInt(DEMO_STAGES.size() - 2, DEMO_STAGES.size()))
                : null;
        var stageResults = new ArrayList<String>();

        try {
            for (String stage : DEMO_STAGES) {
                URI target = URI.create("http://127.0.0.1:" + serverPort + "/internal/" + stage
                        + "?fail=" + stage.equals(failureStage));
                var request = HttpRequest.newBuilder(target).timeout(Duration.ofSeconds(2)).GET().build();
                var response = HTTP_CLIENT.send(request, HttpResponse.BodyHandlers.ofString());
                if (response.statusCode() >= 400) {
                    throw new IOException(stage + " returned HTTP " + response.statusCode());
                }
                stageResults.add(response.body().strip());
            }
        } catch (InterruptedException exception) {
            Thread.currentThread().interrupt();
            throw new IOException("checkout interrupted", exception);
        } catch (IOException exception) {
            LOG.severe(() -> "checkout failed: order_id=" + orderId + ", stage=" + failureStage + ", error=" + exception);
            respond(exchange, 500, "{\"orderId\":\"" + orderId + "\",\"error\":\"" + exception.getMessage() + "\"}\n");
            return;
        }

        long result = cpuWork(iterations + ThreadLocalRandom.current().nextInt(1, 500));
        double elapsedMillis = (System.nanoTime() - started) / 1_000_000.0;
        LOG.info(() -> "checkout completed: order_id=" + orderId + ", stages=" + stageResults.size()
                + ", result=" + result + ", elapsed_ms=" + elapsedMillis);
        respond(exchange, 200, "{\"orderId\":\"" + orderId + "\",\"iterations\":" + iterations
                + ",\"result\":" + result + ",\"elapsedMs\":" + elapsedMillis
                + ",\"stages\":[" + String.join(",", stageResults) + "]}\n");
    }

    private static void internalStage(HttpExchange exchange) throws IOException {
        String stage = exchange.getRequestURI().getPath().substring("/internal/".length());
        int latencyMillis = ThreadLocalRandom.current().nextInt(8, 43);
        try {
            Thread.sleep(latencyMillis);
        } catch (InterruptedException exception) {
            Thread.currentThread().interrupt();
            respond(exchange, 503, "{\"stage\":\"" + stage + "\",\"error\":\"interrupted\"}\n");
            return;
        }
        if ("true".equals(queryValue(exchange.getRequestURI().getRawQuery(), "fail"))) {
            LOG.severe(() -> "internal stage rejected checkout: stage=" + stage + ", latency_ms=" + latencyMillis);
            respond(exchange, 503, "{\"stage\":\"" + stage + "\",\"error\":\"temporary downstream rejection\"}\n");
            return;
        }
        double value = Math.round(ThreadLocalRandom.current().nextDouble(20, 500) * 100.0) / 100.0;
        LOG.info(() -> "internal stage completed: stage=" + stage + ", latency_ms=" + latencyMillis + ", value=" + value);
        respond(exchange, 200, "{\"stage\":\"" + stage + "\",\"latencyMs\":" + latencyMillis + ",\"value\":" + value + "}");
    }

    private static void error(HttpExchange exchange) throws IOException {
        LOG.severe("request failed intentionally");
        respond(exchange, 500, "{\"error\":\"intentional sample failure\"}\n");
    }

    private static int queryInt(String query, String name, int fallback) {
        String value = queryValue(query, name);
        if (value == null) {
            return fallback;
        }
        try {
            return Integer.parseInt(value);
        } catch (NumberFormatException ignored) {
            return fallback;
        }
    }

    private static String queryValue(String query, String name) {
        if (query == null) {
            return null;
        }
        for (String item : query.split("&")) {
            String[] parts = item.split("=", 2);
            if (parts.length == 2 && parts[0].equals(name)) {
                return parts[1];
            }
        }
        return null;
    }

    private static long cpuWork(int iterations) {
        long value = 0;
        for (int index = 0; index < iterations; index++) {
            value = (value + (long) index * 31) % 1_000_003;
        }
        return value;
    }

    private static void respond(HttpExchange exchange, int status, String body) throws IOException {
        byte[] bytes = body.getBytes(StandardCharsets.UTF_8);
        if (status != 204) {
            exchange.getResponseHeaders().set("Content-Type", "application/json; charset=utf-8");
        }
        exchange.sendResponseHeaders(status, status == 204 ? -1 : bytes.length);
        try (var output = exchange.getResponseBody()) {
            output.write(bytes);
        }
    }
}
