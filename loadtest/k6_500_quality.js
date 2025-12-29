import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Counter } from "k6/metrics";

const BASE_URL = __ENV.BASE_URL || "http://stream-analyzer.local";

// один device, чтобы окно 50 набиралось и статистика была консистентной
const DEVICE = __ENV.DEVICE || "stream-dev";

const BASELINE = Number(__ENV.BASELINE || 100);
const NOISE = Number(__ENV.NOISE || 5);

const ANOMALY_VALUE = Number(__ENV.ANOMALY_VALUE || 450);

// пульс аномалии: каждые 20 секунд делаем 3 секунды пик
const ANOMALY_PERIOD_SEC = Number(__ENV.ANOMALY_PERIOD_SEC || 20);
const ANOMALY_DURATION_SEC = Number(__ENV.ANOMALY_DURATION_SEC || 3);


export const quality_accuracy = new Rate("quality_accuracy");
export const quality_tp = new Counter("quality_tp");
export const quality_tn = new Counter("quality_tn");
export const quality_fp = new Counter("quality_fp");
export const quality_fn = new Counter("quality_fn");

export const options = {
  scenarios: {
    test_500rps: {
      executor: "constant-arrival-rate",
      rate: 500,
      timeUnit: "1s",
      duration: "5m",
      preAllocatedVUs: 100,
      maxVUs: 400,
    },
  },
  thresholds: {
    http_req_failed: ["rate<0.01"],
    quality_accuracy: ["rate>0.70"],
  },
};

function nowTs() {
  return Math.floor(Date.now() / 1000);
}

function randInt(min, max) {
  return Math.floor(Math.random() * (max - min + 1)) + min;
}

function normalRps() {
  return BASELINE + randInt(-NOISE, NOISE);
}

function isPulseAnomaly(ts) {
  // ts % period < duration => в эти секунды шлём пик
  return (ts % ANOMALY_PERIOD_SEC) < ANOMALY_DURATION_SEC;
}

function payload(rps) {
  return JSON.stringify({ ts: nowTs(), device: DEVICE, cpu: 0.2, rps });
}

function postIngest(rps) {
  return http.post(`${BASE_URL}/ingest`, payload(rps), {
    headers: { "Content-Type": "application/json" },
  });
}

function getAnalyzeWithRetry(retries = 3, delaySec = 0.05) {
  for (let i = 0; i < retries; i++) {
    const a = http.get(`${BASE_URL}/analyze`);
    if (a.status === 200) {
      try {
        return a.json();
      } catch (_) {
        // ignore
      }
    }
    sleep(delaySec);
  }
  return null;
}

export default function () {
  const ts = nowTs();
  const anomalySent = isPulseAnomaly(ts);
  const rps = anomalySent ? ANOMALY_VALUE : normalRps();

  const res = postIngest(rps);
  check(res, { "ingest 202": (r) => r.status === 202 });


  sleep(0.05);

  const st = getAnalyzeWithRetry(4, 0.05);
  if (!st) return;

  const predicted = !!st.anomaly;


  if (anomalySent && predicted) quality_tp.add(1);
  if (!anomalySent && !predicted) quality_tn.add(1);
  if (!anomalySent && predicted) quality_fp.add(1);
  if (anomalySent && !predicted) quality_fn.add(1);
  quality_accuracy.add(predicted === anomalySent);
}
