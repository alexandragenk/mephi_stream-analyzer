import http from "k6/http";
import { check } from "k6";

const BASE_URL = __ENV.BASE_URL || "http://stream-analyzer.local";
const DEVICE = __ENV.DEVICE || "device-1";

const BASE_MIN = 95;
const BASE_MAX = 105;
const SPIKE = 400;

// пульс аномалии: каждые 20 секунд делаем 2 секунды спайк
const PULSE_PERIOD_SEC = Number(__ENV.PULSE_PERIOD_SEC || 20);
const PULSE_LEN_SEC = Number(__ENV.PULSE_LEN_SEC || 2);

export const options = {
  scenarios: {
    rps_500: {
      executor: "constant-arrival-rate",
      rate: 500,
      timeUnit: "1s",
      duration: "5m",
      preAllocatedVUs: 100,
      maxVUs: 400,
    },
  },
  thresholds: { http_req_failed: ["rate<0.01"] },
};

const startedAt = Date.now();

function nowTs() {
  return Math.floor(Date.now() / 1000);
}

function randInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

function baselineRps() {
  return randInt(BASE_MIN, BASE_MAX); // 95..105
}

function inSpikeWindow() {
  const elapsedSec = Math.floor((Date.now() - startedAt) / 1000);
  return (elapsedSec % PULSE_PERIOD_SEC) < PULSE_LEN_SEC;
}

export default function () {
  const rps = inSpikeWindow() ? SPIKE : baselineRps();

  const res = http.post(
    `${BASE_URL}/ingest`,
    JSON.stringify({ ts: nowTs(), device: DEVICE, cpu: 0.2, rps }),
    { headers: { "Content-Type": "application/json" } }
  );

  check(res, { "ingest 202": (r) => r.status === 202 });
}
