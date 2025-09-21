import http from 'k6/http';
import { sleep } from 'k6';
import { Counter } from 'k6/metrics';

export const options = {
  scenarios: {
    burst: {
      executor: 'constant-arrival-rate',
      rate: 1000,
      timeUnit: '1s',
      duration: '5s',
      preAllocatedVUs: 100,
      maxVUs: 200,
    },
  },
};

const s200 = new Counter('status_200');
const s304 = new Counter('status_304');
const s429 = new Counter('status_429');
const sOther = new Counter('status_other');

export default function () {
  const res = http.get('http://127.0.0.1:8002/section_hero_publik');
  if (res.status === 200) s200.add(1);
  else if (res.status === 304) s304.add(1);
  else if (res.status === 429) s429.add(1);
  else sOther.add(1);
  sleep(0.01);
}
