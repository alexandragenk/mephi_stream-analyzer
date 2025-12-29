import http from "k6/http";
import { check } from "k6";

const BASE_URL = __ENV.BASE_URL || "http://localhost:8080";

export const options = {
  scenarios: {
    test_1000rps: {
      executor: "constant-arrival-rate",
      rate: 1000,
      timeUnit: "1s",
      duration: "5m",
      preAllocatedVUs: 200,
      maxVUs: 800,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    http_req_duration: ["p(95)<200"],
  },
};

function nowTs() {
  return Math.floor(Date.now() / 1000);
}

export default function () {
  const body = JSON.stringify({
    ts: nowTs(),
    device: "load-dev",
    cpu: 0.2,
    rps: 100,
  });

  const res = http.post(`${BASE_URL}/ingest`, body, {
    headers: { "Content-Type": "application/json" },
  });

  check(res, { "ingest 202": (r) => r.status === 202 });
}
