/**
 * Клиент бэкенда издания.
 *
 * Ходит в API только сервер: API_URL — переменная без префикса PUBLIC_,
 * в браузер она не попадает. Формы данных повторяют ответы Go
 * (backend/internal/httpapi/dto.go).
 */

/**
 * Адрес читается из окружения процесса, а не из сборки: образ web один,
 * а поднимают его и локально, и на сервере с разными адресами API.
 * import.meta.env вшивается на этапе сборки и для этого не годится.
 */
const runtimeEnv = typeof process !== 'undefined' ? process.env : undefined;

const BASE = (runtimeEnv?.API_URL ?? import.meta.env.API_URL ?? 'http://localhost:8080').replace(
  /\/+$/,
  '',
);
const TIMEOUT_MS = 5000;

/**
 * Origin API для форм и ссылок в браузере.
 *
 * На сервере фронт и бэкенд стоят за одним nginx, и путь `/api/...`
 * достаточен. В разработке они на разных портах, поэтому нужен полный адрес.
 */
export const PUBLIC_API = (import.meta.env.PUBLIC_API_ORIGIN ?? '').replace(/\/+$/, '');

/** Кто читает страницу. */
export interface Me {
  id: number;
  name: string;
  username?: string;
  isEditor: boolean;
}

/** Редакционный приоритет. Управляет размером подачи в ленте. */
export type Priority = 1 | 2 | 3 | 4;

export interface Rubric {
  slug: string;
  title: string;
  /** Что редакция считает предметом рубрики. Показывается в шапке ленты. */
  scope?: string;
}

export interface Author {
  name: string;
  /** Telegram-логин без собаки. У «Редакции» его нет. */
  username?: string;
  /** Аватар из Telegram. У «Редакции» его нет. */
  photoUrl?: string;
}

export interface FeedItem {
  slug: string;
  title: string;
  /** Подзаголовок. Есть у приоритетов 1-2, у мелких новостей его нет. */
  lead?: string;
  priority: Priority;
  publishedAt: string;
  rubric: Rubric;
  author: Author;
  commentCount: number;
}

export interface Feed {
  items: FeedItem[];
  /** Курсор следующей страницы. Пусто — лента кончилась. */
  next?: string;
}

export interface Comment {
  id: number;
  author: Author;
  text: string;
  at: string;
  /** Второй и последний уровень. */
  replies?: Comment[];
}

export interface Article {
  slug: string;
  title: string;
  lead?: string;
  imagePath?: string;
  imageAlt?: string;
  /** Город дейтлайна. */
  dateline: string;
  body: string[];
  priority: Priority;
  publishedAt: string;
  rubric: Rubric;
  author: Author;
  comments: Comment[];
}

export class ApiError extends Error {
  constructor(
    readonly status: number,
    message: string,
  ) {
    super(message);
    this.name = 'ApiError';
  }

  /** Материала или рубрики нет — страница должна отдать 404, а не 500. */
  get isNotFound() {
    return this.status === 404;
  }

  /** Бэкенд лежит или молчит. Читателю нужен другой текст, чем при 404. */
  get isUnavailable() {
    return this.status === 0 || this.status >= 500;
  }
}

async function request<T>(path: string, cookie?: string | null): Promise<T> {
  let response: Response;
  try {
    response = await fetch(BASE + path, {
      // Cookie сессии передаём вручную: запрос идёт от сервера Astro,
      // а не от браузера, и сам по себе ничего о читателе не знает.
      headers: cookie
        ? { Accept: 'application/json', Cookie: cookie }
        : { Accept: 'application/json' },
      signal: AbortSignal.timeout(TIMEOUT_MS),
    });
  } catch (cause) {
    // Сеть, таймаут, отказ соединения — для страницы это одно и то же.
    throw new ApiError(0, `Бэкенд не отвечает: ${String(cause)}`);
  }

  if (!response.ok) {
    let message = `${response.status} ${response.statusText}`;
    try {
      const body = (await response.json()) as { error?: string };
      if (body.error) message = body.error;
    } catch {
      // Ответ без JSON — оставляем код статуса.
    }
    throw new ApiError(response.status, message);
  }

  return (await response.json()) as T;
}

function feedQuery(options: { limit?: number; after?: string } = {}) {
  const params = new URLSearchParams();
  if (options.limit) params.set('limit', String(options.limit));
  if (options.after) params.set('after', options.after);
  const query = params.toString();
  return query ? `?${query}` : '';
}

export function getFeed(options?: { limit?: number; after?: string }) {
  return request<Feed>(`/api/v1/feed${feedQuery(options)}`);
}

export function getRubricFeed(slug: string, options?: { limit?: number; after?: string }) {
  return request<Feed>(`/api/v1/rubrics/${encodeURIComponent(slug)}/feed${feedQuery(options)}`);
}

export function getArticle(slug: string) {
  return request<Article>(`/api/v1/articles/${encodeURIComponent(slug)}`);
}

/**
 * Кто читает. Не бросает: страница обязана отрисоваться и для анонима,
 * и когда бэкенд молчит.
 */
export async function getMe(cookie: string | null): Promise<Me | null> {
  if (!cookie) return null;
  try {
    const { user } = await request<{ user: Me | null }>('/api/v1/me', cookie);
    return user;
  } catch {
    return null;
  }
}

// Рубрики стоят в шапке каждой страницы и меняются в лучшем случае раз в месяц.
// Держим их в памяти процесса минуту, чтобы не дёргать бэкенд на каждый запрос.
let rubricsCache: { at: number; items: Rubric[] } | null = null;
const RUBRICS_TTL_MS = 60_000;

export async function getRubrics(): Promise<Rubric[]> {
  if (rubricsCache && Date.now() - rubricsCache.at < RUBRICS_TTL_MS) {
    return rubricsCache.items;
  }
  const { items } = await request<{ items: Rubric[] }>('/api/v1/rubrics');
  rubricsCache = { at: Date.now(), items };
  return items;
}

export function getRubric(slug: string, rubrics: Rubric[]) {
  return rubrics.find((r) => r.slug === slug);
}

// ---------------------------------------------------------------------------
// Редакционная часть. Видит черновики и отложенное, поэтому все запросы
// идут с cookie редактора и никогда не кешируются.

export type ArticleStatus = 'draft' | 'scheduled' | 'published';

export interface AdminListItem {
  id: number;
  slug: string;
  title: string;
  priority: Priority;
  status: ArticleStatus;
  publishedAt?: string;
  rubric: Rubric;
  author: string;
  commentCount: number;
}

export interface AdminArticle {
  id: number;
  slug: string;
  title: string;
  lead?: string;
  dateline: string;
  body: string[];
  priority: Priority;
  status: ArticleStatus;
  publishedAt?: string;
  rubric: string;
  imagePath?: string;
  imageAlt: string;
}

export function getAdminArticles(cookie: string | null) {
  return request<{ items: AdminListItem[] }>('/api/v1/admin/articles', cookie);
}

export function getAdminArticle(id: number, cookie: string | null) {
  return request<AdminArticle>(`/api/v1/admin/articles/${id}`, cookie);
}

/** Рубрика в редакции: с числом материалов, чтобы было видно, что удалять нельзя. */
export interface AdminRubric extends Rubric {
  id: number;
  position: number;
  articleCount: number;
}

export function getAdminRubrics(cookie: string | null) {
  return request<{ items: AdminRubric[] }>('/api/v1/admin/rubrics', cookie);
}

/** Адрес обложки для страницы. */
export function coverURL(path: string) {
  return `${PUBLIC_API}/media/${path}`;
}

/** Сколько реплик в обсуждении с учётом ответов. */
export function countComments(article: Article): number {
  return article.comments.reduce((sum, c) => sum + 1 + (c.replies?.length ?? 0), 0);
}
