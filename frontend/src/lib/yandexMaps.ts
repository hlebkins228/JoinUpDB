// Single-shot loader for the Yandex Maps JS API. The script is injected on
// first use, deduplicated across components, and resolves once `ymaps.ready`
// fires. Subsequent calls return the cached promise (and therefore the same
// `ymaps` namespace), which keeps multiple `<MiniMap>` / `<AddressPicker>`
// instances from racing each other.

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type Ymaps = any;

let pending: Promise<Ymaps> | null = null;

export class YandexMapsConfigError extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'YandexMapsConfigError';
  }
}

export function getYandexApiKey(): string {
  return (import.meta.env.VITE_YANDEX_MAPS_API_KEY ?? '').trim();
}

// Yandex requires a separate "suggest" key to enable the SuggestView widget.
// Without it the JS API loads but `new ymaps.SuggestView(...)` produces no
// suggestions. Keys are issued in the same developer cabinet as the JS API
// key but for the "Geosuggest" product.
export function getYandexSuggestApiKey(): string {
  return (import.meta.env.VITE_YANDEX_SUGGEST_API_KEY ?? '').trim();
}

export function loadYandexMaps(): Promise<Ymaps> {
  if (typeof window === 'undefined') {
    return Promise.reject(
      new Error('Yandex Maps API доступен только в браузере'),
    );
  }

  if (pending) return pending;

  if (window.ymaps) {
    return new Promise((resolve, reject) => {
      window.ymaps.ready(() => resolve(window.ymaps), reject);
    });
  }

  const apiKey = getYandexApiKey();
  if (!apiKey) {
    return Promise.reject(
      new YandexMapsConfigError('не задан ключ VITE_YANDEX_MAPS_API_KEY'),
    );
  }

  const params = new URLSearchParams({ lang: 'ru_RU', apikey: apiKey });
  const suggestKey = getYandexSuggestApiKey();
  if (suggestKey) params.set('suggest_apikey', suggestKey);

  const script = document.createElement('script');
  script.src = `https://api-maps.yandex.ru/2.1/?${params}`;
  script.async = true;

  pending = new Promise<Ymaps>((resolve, reject) => {
    script.onload = () => {
      if (!window.ymaps) {
        reject(new Error('Яндекс Карты не инициализировались'));
        return;
      }
      window.ymaps.ready(() => resolve(window.ymaps), reject);
    };
    script.onerror = () => reject(new Error('Не удалось загрузить Яндекс Карты'));
    document.head.appendChild(script);
  }).catch((error) => {
    pending = null;
    script.remove();
    throw error;
  });
  return pending;
}
