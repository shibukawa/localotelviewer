import com.sun.net.httpserver.HttpExchange;
import com.sun.net.httpserver.HttpServer;

import java.io.IOException;
import java.net.InetSocketAddress;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.Executors;
import java.util.logging.Logger;

public final class SampleApp {
    private static final Logger LOG = Logger.getLogger(SampleApp.class.getName());

    private SampleApp() {
    }

    public static void main(String[] args) throws IOException {
        int port = Integer.parseInt(System.getenv().getOrDefault("SAMPLE_PORT", "8080"));
        HttpServer server = HttpServer.create(new InetSocketAddress(port), 0);
        server.createContext("/", SampleApp::index);
        server.createContext("/work", SampleApp::work);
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
        long result = cpuWork(iterations);
        double elapsedMillis = (System.nanoTime() - started) / 1_000_000.0;
        int completedIterations = iterations;
        LOG.info(() -> "work completed: iterations=" + completedIterations
                + ", result=" + result + ", elapsed_ms=" + elapsedMillis);
        respond(exchange, 200, "{\"iterations\":" + iterations + ",\"result\":" + result + "}\n");
    }

    private static void error(HttpExchange exchange) throws IOException {
        LOG.severe("request failed intentionally");
        respond(exchange, 500, "{\"error\":\"intentional sample failure\"}\n");
    }

    private static int queryInt(String query, String name, int fallback) {
        if (query == null) {
            return fallback;
        }
        for (String item : query.split("&")) {
            String[] parts = item.split("=", 2);
            if (parts.length == 2 && parts[0].equals(name)) {
                try {
                    return Integer.parseInt(parts[1]);
                } catch (NumberFormatException ignored) {
                    return fallback;
                }
            }
        }
        return fallback;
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
