/**
 * Всё время в ленте — московское, независимо от часового пояса читателя.
 * Издание выходит в одном городе и живёт по его часам.
 */
const TZ = 'Europe/Moscow';

const timeFmt = new Intl.DateTimeFormat('ru-RU', {
  timeZone: TZ,
  hour: '2-digit',
  minute: '2-digit',
});

const dayFmt = new Intl.DateTimeFormat('ru-RU', {
  timeZone: TZ,
  day: 'numeric',
  month: 'long',
});

const weekdayFmt = new Intl.DateTimeFormat('ru-RU', {
  timeZone: TZ,
  weekday: 'long',
});

const keyFmt = new Intl.DateTimeFormat('en-CA', {
  timeZone: TZ,
  year: 'numeric',
  month: '2-digit',
  day: 'numeric',
});

export const time = (iso: string) => timeFmt.format(new Date(iso));
export const day = (iso: string) => dayFmt.format(new Date(iso));
export const weekday = (iso: string) => weekdayFmt.format(new Date(iso));

/** YYYY-MM-DD по московскому времени — ключ для группировки ленты по дням. */
export const dayKey = (iso: string) => keyFmt.format(new Date(iso));

/** Дейтлайн агентства: «МОСКВА, 8 сентября.» */
export const dateline = (city: string, iso: string) =>
  `${city.toUpperCase()}, ${day(iso)}.`;

/** Русское склонение по числу: 1 комментарий, 2 комментария, 5 комментариев. */
export function plural(n: number, one: string, few: string, many: string) {
  const mod10 = n % 10;
  const mod100 = n % 100;
  if (mod10 === 1 && mod100 !== 11) return one;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return few;
  return many;
}

export function comments(n: number) {
  return `${n} ${plural(n, 'комментарий', 'комментария', 'комментариев')}`;
}

export interface DayGroup<T> {
  key: string;
  label: string;
  weekday: string;
  items: T[];
}

/** Разбивает уже отсортированный список на дни, сохраняя порядок. */
export function groupByDay<T>(items: T[], at: (item: T) => string): DayGroup<T>[] {
  const groups: DayGroup<T>[] = [];
  for (const item of items) {
    const iso = at(item);
    const key = dayKey(iso);
    let group = groups.at(-1);
    if (!group || group.key !== key) {
      group = { key, label: day(iso), weekday: weekday(iso), items: [] };
      groups.push(group);
    }
    group.items.push(item);
  }
  return groups;
}
