import http from 'k6/http';
import { check } from 'k6';

export const options = {
  vus: 1,
  duration: '30s',
};

export default function () {
  const response = http.get(`${__ENV.BASE_URL}/healthz`, {
    timeout: '5s',
  });

  check(response, {
    'status is 200': (r) => r.status === 200,
    'instance is correct': (r) =>
      ['dsl-node-01', 'dsl-node-02', 'dsl-node-03']
        .includes(r.json('instance')),
    'status is ok': (r) => r.json('status') === 'ok',
  });
}
