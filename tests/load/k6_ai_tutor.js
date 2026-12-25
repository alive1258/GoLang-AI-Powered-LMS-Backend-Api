import http from "k6/http";
import { check, sleep } from "k6";

export const options = {
  scenarios: {
    ai_tutor: {
      executor: "ramping-vus",
      startVUs: 5,
      stages: [
        { duration: "30s", target: 50 },
        { duration: "1m", target: 200 },
        { duration: "30s", target: 500 },
        { duration: "30s", target: 0 },
      ],
    },
  },
  thresholds: {
    http_req_duration: ["p(95)<300"],
    http_req_failed: ["rate<0.02"],
  },
};

const BASE = __ENV.BASE_URL || "http://localhost:8080";
const TOKEN = __ENV.ACCESS_TOKEN;
const COURSE_ID = __ENV.COURSE_ID;

export default function () {
  const res = http.post(
    `${BASE}/api/v1/ai/tutor/chat`,
    JSON.stringify({
      course_id: COURSE_ID,
      question: "Explain Go goroutines with a small example.",
    }),
    {
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${TOKEN}`,
      },
    },
  );
  check(res, { "status is 200": (r) => r.status === 200 });
  sleep(1);
}
