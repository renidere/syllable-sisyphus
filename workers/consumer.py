"""Shared Redis Streams consumer for the audio-analysis workers.

Each worker calls ``run_worker(stream, handler)``: it creates the consumer group,
blocks on ``XREADGROUP``, invokes ``handler(redis, job)`` per message, and
``XACK``s. A handler that raises does NOT silently drop the job: the raw payload
and the error are dead-lettered to ``<stream>:dead`` and then acked, so a failure
is observable and the pending-entries list does not grow unbounded. Iteration 1
handlers are no-op stubs that only prove the API -> queue -> worker seam. The full
contract is in ``docs/audio-pipeline.md``.
"""

import json
import os
import signal
import socket
import sys

import redis

CONSUMER_GROUP = "workers"


def _connect() -> "redis.Redis":
    url = os.environ.get("REDIS_URL", "redis://localhost:6379")
    return redis.from_url(url, decode_responses=True)


def _ensure_group(r: "redis.Redis", stream: str, group: str) -> None:
    try:
        r.xgroup_create(name=stream, groupname=group, id="0", mkstream=True)
    except redis.ResponseError as exc:
        if "BUSYGROUP" not in str(exc):
            raise


def run_worker(stream: str, handler, group: str = CONSUMER_GROUP) -> None:
    r = _connect()
    _ensure_group(r, stream, group)
    consumer = f"{stream}-{socket.gethostname()}-{os.getpid()}"

    running = True

    def stop(*_):
        nonlocal running
        running = False

    signal.signal(signal.SIGINT, stop)
    signal.signal(signal.SIGTERM, stop)

    print(f"[{stream}] worker up as {consumer}; waiting for jobs", flush=True)
    while running:
        resp = r.xreadgroup(group, consumer, {stream: ">"}, count=1, block=2000)
        if not resp:
            continue
        for _stream, messages in resp:
            for msg_id, fields in messages:
                try:
                    job = json.loads(fields.get("data", "{}"))
                    handler(r, job)
                    r.xack(stream, group, msg_id)
                except Exception as exc:  # don't silently drop: dead-letter, then ack
                    print(f"[{stream}] error on {msg_id}: {exc}", file=sys.stderr, flush=True)
                    r.xadd(
                        f"{stream}:dead",
                        {"data": fields.get("data", "{}"), "error": str(exc), "source_id": msg_id},
                    )
                    r.xack(stream, group, msg_id)
    print(f"[{stream}] worker stopped", flush=True)
