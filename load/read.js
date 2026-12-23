import http from 'k6/http';
import { Rate } from 'k6/metrics';

const backends = [
  { name: 'app', target: 50, metric: 'primary' },
  { name: 'app-read-1', target: 25, metric: 'reader1' },
  { name: 'app-read-2', target: 25, metric: 'reader2' },
];
const invalid = new Rate('invalid');
const thresholds = {
  invalid: ['rate<0.01'],
  http_req_duration: ['p(95)<250'],
  dropped_iterations: ['count==0'],
  http_reqs: ['count>=3000', 'rate>=49'],
};

for (const node of backends) {
  node.share = new Rate(node.metric);
  thresholds[node.metric] = ['rate>=' + (node.target - 1) / 100, 'rate<=' + (node.target + 1) / 100];
}

export const options = {
  scenarios: {
    reads: {
      executor: 'constant-arrival-rate',
      rate: 50,
      timeUnit: '1s',
      duration: '60s',
      preAllocatedVUs: 20,
      maxVUs: 50,
    },
  },
  summaryTrendStats: ['avg', 'med', 'p(95)', 'p(99)', 'max'],
  thresholds,
};

export default function () {
  const response = http.get('http://127.0.0.1/api/v2/categories', { redirects: 0, timeout: '3s' });
  const backend = response.headers['X-Backend'];
  for (const node of backends) {
    node.share.add(backend === node.name);
  }

  let valid = false;
  if (response.status === 200 && backends.some(node => node.name === backend)) {
    try {
      valid = Array.isArray(response.json('categories'));
    } catch {
      valid = false;
    }
  }
  invalid.add(!valid);
}

export function handleSummary(data) {
  const metrics = data.metrics;
  const requests = metrics.http_reqs.values;
  const latency = metrics.http_req_duration.values;
  const errors = metrics.invalid.values;
  const failed = Object.keys(thresholds).filter(name =>
    Object.values(metrics[name].thresholds).some(t => !t.ok)
  );
  const rows = backends.map(node => {
    const share = metrics[node.metric].values;
    return `| ${node.name} | ${node.target}% ± 1 п. п. | ${share.passes} | ${(share.rate * 100).toFixed(2)}% |`;
  });
  const conclusion = failed.length
    ? 'Не все целевые показатели достигнуты. Нарушены пороги по метрикам ' + failed.join(', ') + '.'
    : 'Стенд выдержал заданную нагрузку. Задержка и доля ошибок уложились в целевые значения. Распределение чтений соответствует весам 2:1:1 в пределах допуска.';

  return { stdout: `# Нагрузочное тестирование JoinUp

Прогон завершён ${new Date().toISOString()}. Проект Compose \`${__ENV.PROJECT}\`, образ \`${__ENV.IMAGE}\`.

## Условия и ожидания

Генератор на том же Docker-хосте обращается к NGINX. Три Go-сервера читают из PostgreSQL 16.6 на primary. Ожидается распределение по весам 2:1:1 и HTTP 200 с массивом categories.

Одна итерация выполняет один GET /api/v2/categories без перенаправлений. Таймаут 3 с. Задано 50 стартов в секунду в течение 60 с, около 3 000 запросов. Выделено 20 виртуальных пользователей с возможностью увеличения до 50.

## Результаты

| Показатель | Цель | Измерено |
| --- | --- | --- |
| Запросы | ≥ 3 000 | ${requests.count} |
| Пропущенные итерации | 0 | ${metrics.dropped_iterations.values.count} |
| Запросы в секунду | ≥ 49 при плане 50 | ${requests.rate.toFixed(2)} |
| Ошибочные ответы или сетевые сбои | < 1% | ${errors.passes} из ${requests.count} (${(errors.rate * 100).toFixed(3)}%) |
| Время ответа p95 | < 250 мс | ${latency['p(95)'].toFixed(2)} мс |

Среднее время ответа ${latency.avg.toFixed(2)} мс, медиана ${latency.med.toFixed(2)} мс, p99 ${latency['p(99)'].toFixed(2)} мс, максимум ${latency.max.toFixed(2)} мс.

| X-Backend | Цель | Ответы | Доля всех запросов |
| --- | --- | --- | --- |
${rows.join('\n')}

## Вывод

${conclusion}

Результат характеризует чтение справочника при заданной интенсивности. Предел пропускной способности, запись и зеркало в этом сценарии не измерялись.
` };
}
