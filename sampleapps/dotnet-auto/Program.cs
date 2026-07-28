using System.Diagnostics;

var builder = WebApplication.CreateBuilder(args);
var port = Environment.GetEnvironmentVariable("SAMPLE_PORT") ?? "8080";
builder.WebHost.UseUrls($"http://0.0.0.0:{port}");

var app = builder.Build();
var httpClient = new HttpClient { Timeout = TimeSpan.FromSeconds(2) };
var demoStages = new[] { "catalog", "inventory", "pricing", "payment", "notification" };

app.MapGet("/", (ILogger<Program> logger) =>
{
    logger.LogInformation("Index requested");
    return Results.Text("otelviewer .NET auto-instrumentation sample: try /work or /error\n");
});

app.MapGet("/work", async (int? iterations, bool? error, ILogger<Program> logger) =>
{
    var count = Math.Clamp(iterations ?? 25_000, 1, 10_000_000);
    var stopwatch = Stopwatch.StartNew();
    var orderId = $"ord-{Random.Shared.Next(100_000, 1_000_000)}";
    var shouldFail = error ?? Random.Shared.Next(100) < 12;
    var failureStage = shouldFail ? demoStages[Random.Shared.Next(demoStages.Length - 2, demoStages.Length)] : null;
    var stages = new List<StageResult>();

    try
    {
        foreach (var stage in demoStages)
        {
            var response = await httpClient.GetAsync(
                $"http://127.0.0.1:{port}/internal/{stage}?fail={stage == failureStage}");
            response.EnsureSuccessStatusCode();
            var stageResult = await response.Content.ReadFromJsonAsync<StageResult>();
            if (stageResult is not null)
            {
                stages.Add(stageResult);
            }
        }
    }
    catch (Exception exception)
    {
        logger.LogError(exception,
            "Checkout failed: order_id={OrderId}, failed_stage={FailedStage}, completed_stages={CompletedStages}",
            orderId, failureStage, stages.Count);
        return Results.Json(new { orderId, error = exception.Message, completedStages = stages.Count }, statusCode: 500);
    }

    var result = CpuWork(count + Random.Shared.Next(1, 500));
    stopwatch.Stop();
    logger.LogInformation(
        "Checkout completed: order_id={OrderId}, stages={StageCount}, result={Result}, elapsed_ms={ElapsedMilliseconds}",
        orderId, stages.Count, result, stopwatch.Elapsed.TotalMilliseconds);
    return Results.Json(new { orderId, iterations = count, result, elapsedMs = stopwatch.Elapsed.TotalMilliseconds, stages });
});

app.MapGet("/internal/{stage}", async (string stage, bool? fail, ILogger<Program> logger) =>
{
    var latencyMs = Random.Shared.Next(8, 43);
    await Task.Delay(latencyMs);
    if (fail == true)
    {
        logger.LogError("Internal stage rejected checkout: stage={Stage}, latency_ms={LatencyMs}", stage, latencyMs);
        return Results.Json(new { stage, error = "temporary downstream rejection" }, statusCode: 503);
    }

    var result = new StageResult(stage, latencyMs, Math.Round(20 + Random.Shared.NextDouble() * 480, 2));
    logger.LogInformation("Internal stage completed: stage={Stage}, latency_ms={LatencyMs}, value={Value}",
        result.Stage, result.LatencyMs, result.Value);
    return Results.Json(result);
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

public sealed record StageResult(string Stage, int LatencyMs, double Value);
