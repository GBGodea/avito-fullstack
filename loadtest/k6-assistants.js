import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  vus: 20,
  duration: '30s',
  thresholds: {
    http_req_failed: ['rate<0.01'],
    http_req_duration: ['p(95)<500']
  }
};

const baseURL = __ENV.BASE_URL || 'http://localhost:8080';

export function setup() {
  const response = http.post(`${baseURL}/dummyLogin`, JSON.stringify({ role: 'user' }), {
    headers: { 'Content-Type': 'application/json' }
  });
  return { token: response.json('token') };
}

export default function (data) {
  const response = http.get(`${baseURL}/assistants?page=1&pageSize=12&search=code`, {
    headers: { Authorization: `Bearer ${data.token}` }
  });
  check(response, {
    'GET /assistants status is 200': (r) => r.status === 200,
    'response has items': (r) => Array.isArray(r.json('items'))
  });
  sleep(1);
}
