import http from 'k6/http';
import exec from 'k6/execution';
import { sleep } from 'k6';
import { Trend } from 'k6/metrics';

const stages = JSON.parse(__ENV.STAGES);
const errorPercent = Number(__ENV.ERROR_PERCENT);
const latency = new Trend('journey_http_ms', true);
const api = 'http://app:8080/api/v2';

export const options = {
  scenarios: {
    visits: {
      executor: 'ramping-vus',
      startVUs: stages[0].users,
      stages: stages.flatMap(({ users, seconds }) => [
        { duration: '0s', target: users },
        { duration: seconds + 's', target: users },
      ]),
      gracefulRampDown: '8s',
      gracefulStop: '10s',
    },
  },
};

function observe(res, operation, valid, injected = false) {
  latency.add(res.timings.blocked + res.timings.duration, {
    operation, injected, status: res.status,
    outcome: valid ? (injected ? 'expected' : 'ok') : 'failure',
    origin: exec.scenario.startTime,
  });
}

function think() {
  sleep(stages[0].seconds <= 6 ? 0.2 : 0.4 + Math.random() * 0.8);
}

export default function () {
  const json = { 'Content-Type': 'application/json' };
  const auth = http.post(api + '/token', JSON.stringify({
    login: 'visitor' + exec.vu.idInTest,
    password: 'joinup-load',
  }), { headers: json, timeout: '3s' });
  const token = auth.status === 200 && auth.json('token');
  observe(auth, 'login', Boolean(token));
  think();
  if (!token) return;

  const params = { headers: { Authorization: 'Bearer ' + token }, timeout: '3s' };
  const list = http.get(api + '/event?city=Moscow', params);
  const events = list.status === 200 && list.json('events');
  observe(list, 'search', Boolean(events && events.length));
  think();
  if (!events || !events.length) return;

  const iteration = exec.scenario.iterationInTest;
  const injected = (iteration * 3) % 10 < errorPercent * 3 / 10;
  const id = injected ? 0 : events[iteration % events.length].id;
  const detail = http.get(api + '/event/' + id, params);
  observe(detail, 'detail', injected ? detail.status === 422 :
    detail.status === 200 && detail.json('id') === id, injected);
  think();
}
