#!/usr/bin/env python3
"""LedgerFlow Fraud/Risk Scoring Service (port 8089)."""
import json
from http.server import BaseHTTPRequestHandler, HTTPServer

PORT = 8089

def score_risk(account_id: str, amount: int) -> dict:
    reasons = []
    score = 10
    if str(account_id).lower().startswith("blocked"):
        score = 100
        reasons.append("blocked_account")
    if amount > 100000:
        score = max(score, 95)
        reasons.append("amount_above_100k")
    elif amount > 50000:
        score = max(score, 60)
        reasons.append("amount_above_50k")
    elif amount <= 0:
        score = 100
        reasons.append("invalid_amount")

    if score >= 80:
        decision = "block"
    elif score >= 50:
        decision = "review"
    else:
        decision = "allow"
    return {"score": score, "decision": decision, "reasons": reasons}

class Handler(BaseHTTPRequestHandler):
    def _send(self, status, payload):
        body = json.dumps(payload).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path == "/health":
            self._send(200, {"status": "ok", "service": "fraud"})
        else:
            self._send(404, {"error": "not found"})

    def do_POST(self):
        if self.path != "/risk/score":
            self._send(404, {"error": "not found"})
            return
        length = int(self.headers.get("Content-Length", 0))
        raw = self.rfile.read(length) if length else b"{}"
        try:
            data = json.loads(raw.decode() or "{}")
        except Exception:
            self._send(400, {"error": "bad json"})
            return
        account_id = data.get("account_id", "")
        amount = int(data.get("amount", 0))
        result = score_risk(account_id, amount)
        self._send(200, result)

    def log_message(self, *args):
        pass

if __name__ == "__main__":
    print(f"Fraud API running on :{PORT}", flush=True)
    HTTPServer(("0.0.0.0", PORT), Handler).serve_forever()
