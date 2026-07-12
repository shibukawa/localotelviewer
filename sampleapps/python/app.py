import logging
import os
from time import perf_counter

from flask import Flask, jsonify, request


app = Flask(__name__)
logger = logging.getLogger("otelviewer.python-sample")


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
    result = cpu_work(iterations)
    logger.info(
        "work completed",
        extra={
            "sample_iterations": iterations,
            "sample_result": result,
            "sample_elapsed_ms": round((perf_counter() - started) * 1_000, 3),
        },
    )
    return jsonify(iterations=iterations, result=result)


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
    app.run(host=host, port=port, use_reloader=False)
