import http from "k6/http";
import { check } from "k6";

export const options = {
  vus: 200,
  duration: "30s",
  thresholds: { http_req_duration: ["p(95)<200"] },
};

const BASE = __ENV.BASE_URL || "http://localhost:8080";

export default function () {
  const res = http.get(`${BASE}/api/v1/courses?page=1&page_size=20`);
  check(res, { "status 200": (r) => r.status === 200 });
}
