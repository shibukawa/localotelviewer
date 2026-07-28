import json
import logging
import os
import random
from time import perf_counter
from time import sleep
from urllib.error import HTTPError
from urllib.parse import urlencode
from urllib.request import urlopen

from flask import Flask, jsonify, request


app = Flask(__name__)
logger = logging.getLogger("otelviewer.python-sample")
DEMO_STAGES = ("catalog", "inventory", "pricing", "payment", "notification")


def cpu_work(iterations: int) -> int:
    value = 0
    for index in range(iterations):
        value = (value + index * 31) % 1_000_003
    return value


@app.get("/")
def index():
    logger.info("index requested")
    return "otelviewer Python sample: try /work or /error\n"


@app.get("/work")
def work():
    iterations = request.args.get("iterations", default=25_000, type=int)
    iterations = max(1, min(iterations or 25_000, 10_000_000))
    started = perf_counter()
    order_id = f"ord-{random.randint(100_000, 999_999)}"
    error_option = request.args.get("error")
    should_fail = error_option == "true" or (error_option is None and random.random() < 0.12)
    failure_stage = random.choice(DEMO_STAGES[-2:]) if should_fail else None
    use_fanout = request.args.get("fanout", "true").lower() != "false"
    stages = []

    try:
        for stage in DEMO_STAGES:
            if use_fanout:
                target = f"{request.host_url}internal/{stage}?{urlencode({'fail': str(stage == failure_stage).lower()})}"
                with urlopen(target, timeout=2) as response:
                    stages.append(json.loads(response.read()))
            else:
                stages.append(run_stage(stage, stage == failure_stage, delay=False))
    except (HTTPError, RuntimeError) as error:
        logger.exception("checkout failed", extra={"order_id": order_id, "failed_stage": failure_stage})
        return jsonify(orderId=order_id, error=str(error), completedStages=len(stages)), 500

    result = cpu_work(iterations + random.randint(1, 500))
    elapsed_ms = round((perf_counter() - started) * 1_000, 3)
    logger.info("checkout completed", extra={"order_id": order_id, "stage_count": len(stages), "sample_result": result, "sample_elapsed_ms": elapsed_ms})
    return jsonify(orderId=order_id, iterations=iterations, result=result, elapsedMs=elapsed_ms, stages=stages)


@app.get("/internal/<stage>")
def internal_stage(stage: str):
    try:
        return jsonify(run_stage(stage, request.args.get("fail") == "true"))
    except RuntimeError as error:
        logger.exception("internal stage rejected checkout", extra={"stage": stage})
        return jsonify(stage=stage, error=str(error)), 503


def run_stage(stage: str, fail: bool, delay: bool = True) -> dict:
    latency_ms = random.randint(8, 42)
    if delay:
        sleep(latency_ms / 1_000)
    if fail:
        raise RuntimeError(f"{stage} temporarily rejected the checkout")
    value = round(random.uniform(20, 500), 2)
    logger.info("internal stage completed", extra={"stage": stage, "latency_ms": latency_ms, "value": value})
    return {"stage": stage, "latencyMs": latency_ms, "value": value}


@app.get("/error")
def fail():
    logger.error("request failed intentionally")
    return jsonify(error="intentional sample failure"), 500


@app.get("/healthz")
def healthz():
    return "", 204


def listen_address() -> tuple[str, int]:
    address = os.getenv("SAMPLE_ADDR", ":8080")
    host, separator, port = address.rpartition(":")
    if not separator:
        return "0.0.0.0", int(address)
    return host or "0.0.0.0", int(port)


if __name__ == "__main__":
    logging.basicConfig(level=logging.INFO)
    host, port = listen_address()
    app.run(host=host, port=port, use_reloader=False, threaded=True)
