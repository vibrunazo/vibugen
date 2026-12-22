"""A small client for the MCP server inside Affinity (SSE on [::1]:6767), standard library only.

    with Affinity() as affinity:
        print(affinity.run("console.log('hello')"))

The server is on while Affinity runs and "Enable MCP server" is ticked in its settings.
"""

from __future__ import annotations

import http.client
import json
import queue
import threading

HOST, PORT = "::1", 6767


class AffinityError(RuntimeError):
    """The server is not there, or a script failed inside Affinity."""


class Affinity:
    def __init__(self) -> None:
        self.stream = http.client.HTTPConnection(HOST, PORT, timeout=120)
        try:
            self.stream.request("GET", "/sse", headers={"Accept": "text/event-stream"})
            self.response = self.stream.getresponse()
        except OSError as error:
            raise AffinityError(f"no answer on [{HOST}]:{PORT}: is Affinity running with its MCP server on? ({error})") from None
        self.events: queue.Queue[tuple[str, str]] = queue.Queue()
        self.last_id = 0
        threading.Thread(target=self._read, daemon=True).start()
        kind, data = self.events.get(timeout=15)
        if kind != "endpoint":
            raise AffinityError(f"expected the endpoint event, got {kind}: {data[:200]}")
        self.endpoint = data.strip()
        self._request("initialize", {"protocolVersion": "2025-11-25", "capabilities": {}, "clientInfo": {"name": "spark-build", "version": "1"}})
        self._post({"jsonrpc": "2.0", "method": "notifications/initialized"})
        # The server refuses scripts on a connection that has not read this topic.
        self._call("read_sdk_documentation_topic", {"filename": "preamble"})

    def __enter__(self) -> Affinity:
        return self

    def __exit__(self, *_: object) -> None:
        self.stream.close()

    def run(self, script: str) -> str:
        """Runs JavaScript inside Affinity and returns what it printed."""
        return self._call("execute_script", {"script": script})

    def _read(self) -> None:
        kind, data = "", []
        try:
            for raw in self.response:
                line = raw.decode("utf-8", "replace").rstrip("\r\n")
                if line.startswith("event:"):
                    kind = line[6:].strip()
                elif line.startswith("data:"):
                    data.append(line[5:].lstrip(" "))
                elif not line and (kind or data):
                    self.events.put((kind or "message", "\n".join(data)))
                    kind, data = "", []
        except (OSError, ValueError, AttributeError) as error:
            self.events.put(("closed", str(error)))
        else:
            self.events.put(("closed", "end of stream"))

    def _post(self, message: dict) -> None:
        connection = http.client.HTTPConnection(HOST, PORT, timeout=60)
        connection.request("POST", self.endpoint, json.dumps(message).encode(), {"Content-Type": "application/json"})
        reply = connection.getresponse()
        body = reply.read()
        connection.close()
        if reply.status >= 300:
            raise AffinityError(f"POST -> {reply.status} {body[:300]!r}")

    def _request(self, method: str, params: dict) -> dict:
        self.last_id += 1
        self._post({"jsonrpc": "2.0", "id": self.last_id, "method": method, "params": params})
        while True:
            try:
                kind, data = self.events.get(timeout=90)
            except queue.Empty:
                raise AffinityError(f"{method}: no answer within 90 s") from None
            if kind == "closed":
                raise AffinityError(f"the connection closed: {data}")
            try:
                message = json.loads(data)
            except ValueError:
                continue
            if isinstance(message, dict) and message.get("id") == self.last_id:  # the rest are pings and progress
                if "error" in message:
                    raise AffinityError(json.dumps(message["error"]))
                return message["result"]

    def _call(self, tool: str, arguments: dict) -> str:
        result = self._request("tools/call", {"name": tool, "arguments": arguments})
        text = "\n".join(part.get("text", "") for part in result.get("content", []))
        if result.get("isError"):
            raise AffinityError(text)
        return text
