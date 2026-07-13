using System.Diagnostics;

var builder = WebApplication.CreateBuilder(args);
var port = Environment.GetEnvironmentVariable("SAMPLE_PORT") ?? "8080";
builder.WebHost.UseUrls($"http://0.0.0.0:{port}");

var app = builder.Build();

app.MapGet("/", (ILogger<Program> logger) =>
{
    logger.LogInformation("Index requested");
    return Results.Text("otelviewer .NET auto-instrumentation sample: try /work or /error\n");
});

app.MapGet("/work", (int? iterations, ILogger<Program> logger) =>
{
    var count = Math.Clamp(iterations ?? 25_000, 1, 10_000_000);
    var stopwatch = Stopwatch.StartNew();
    var result = CpuWork(count);
    stopwatch.Stop();
    logger.LogInformation(
        "Work completed: iterations={Iterations}, result={Result}, elapsed_ms={ElapsedMilliseconds}",
        count,
        result,
        stopwatch.Elapsed.TotalMilliseconds);
    return Results.Json(new { iterations = count, result });
});

app.MapGet("/error", (ILogger<Program> logger) =>
{
    logger.LogError("Request failed intentionally");
    return Results.Json(new { error = "intentional sample failure" }, statusCode: 500);
});

app.MapGet("/healthz", () => Results.NoContent());

app.Run();

static long CpuWork(int iterations)
{
    long value = 0;
    for (var index = 0; index < iterations; index++)
    {
        value = (value + (long)index * 31) % 1_000_003;
    }
    return value;
}

public partial class Program { }
