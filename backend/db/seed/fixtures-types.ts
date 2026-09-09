/**
 * Форма данных повторяет будущие таблицы Postgres: когда появится Go-API,
 * поменяется только источник, а компоненты останутся прежними.
 */

/** Редакционный приоритет. Управляет размером подачи в ленте. */
export type Priority = 1 | 2 | 3 | 4;

export interface Author {
  name: string;
  /** Telegram-логин без собаки. */
  username: string;
}

export interface Rubric {
  slug: string;
  title: string;
  /** Что редакция считает предметом рубрики. Показывается в шапке ленты. */
  scope: string;
}

export interface Comment {
  id: string;
  author: Author;
  text: string;
  /** ISO 8601. */
  at: string;
  /** Второй уровень. Глубже редакция не пускает. */
  replies?: Comment[];
}

export interface Article {
  id: string;
  slug: string;
  title: string;
  /** Подзаголовок. Есть у приоритетов 1-2, у мелких новостей его нет. */
  lead?: string;
  /** Город дейтлайна. */
  dateline: string;
  body: string[];
  priority: Priority;
  rubric: string;
  author: Author;
  publishedAt: string;
  comments: Comment[];
}
