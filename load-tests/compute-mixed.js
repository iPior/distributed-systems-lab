import http from 'k6/http';
import exec from 'k6/execution';
import { check } from 'k6';
import { Counter, Trend } from 'k6/metrics';

export const options = {
  vus: 4, iterations: 1200,
  summaryTrendStats: ['avg', 'med', 'p(95)', 'p(99)', 'max'],
  thresholds: { checks: ['rate==1'], http_req_failed: ['rate==0'] },
};

const sizes = ['small', 'medium', 'large'];
const rounds = [5000, 25000, 125000];
const hashes = [
  'd6ed2a206e8556e00135cff9eab76d963efa8f99859e2bdd5b7ea8687dbc2902',
  'de492c0e28d37706dac04897e9c825ee014b1e85bc277b3cddbd9a566451d7b6',
  '4254766d64ee4c99ab62749d38c2d56bb01e1244d2343ab5014cadcc97f62844',
];
const latency = sizes.map(s => new Trend(s + '_ms', true));
const nodes = ['dsl-node-01', 'dsl-node-02', 'dsl-node-03'];
const requests = nodes.map((_, i) => new Counter('api' + (i+1) + '_requests'));
const work = nodes.map((_, i) => new Counter('api' + (i+1) + '_hashes'));

// Shuffle each 20-request block identically across VUs and runs.
const order = [];
let seed = 42;
for (let b = 0; b < 60; b++) {
  const block = Array(14).fill(0).concat([1, 1, 1, 1, 1, 2]);
  for (let i = 19; i > 0; i--) {
    seed = seed * 16807 % 2147483647;
    const j = Math.floor(seed / 2147483647 * (i + 1));
    [block[i], block[j]] = [block[j], block[i]];
  }
  order.push(...block);
}

export default function () {
  const k = order[exec.scenario.iterationInTest];
  const url = 'http://192.168.2.56:8080/compute?size=' + sizes[k];
  const r = http.get(url, { timeout: '5s', redirects: 0 });
  const i = nodes.indexOf(r.headers['X-Instance-Id']);
  let body = null;
  try { body = r.json(); } catch (_) { /* Count invalid JSON below. */ }
  const valid = check(r, {
    'HTTP 200': () => r.status === 200,
    'known replica': () => i >= 0,
    'correct work': () => body !== null && body.iterations === rounds[k] && body.digest === hashes[k],
  });
  if (i >= 0) requests[i].add(1);
  if (valid) {
    work[i].add(rounds[k]);
    latency[k].add(r.timings.duration);
  }
}
