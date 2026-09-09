// Собирает db/seed/seed.sql из fixtures.ts — демо-редакции, с которой
// рисовался фронтенд. Руками SQL не переписываем: расхождение между
// заготовленным содержимым и базой обнаружилось бы позже и дороже.
//
//   node --experimental-strip-types db/seed/generate.mjs

import { writeFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import path from 'node:path';

const here = path.dirname(fileURLToPath(import.meta.url));
const { articles, rubrics } = await import(path.join(here, 'fixtures.ts'));

const q = (s) => `'${String(s).replaceAll("'", "''")}'`;
const arr = (items) => `array[${items.map(q).join(', ')}]`;

// Моки написаны на конкретную дату, а лента показывает только вышедшее.
// Поэтому время в сиде не абсолютное: всё сдвигается так, чтобы самая
// свежая запись оказалась минуту назад. Сид остаётся свежим и через месяц.
const stamps = articles.flatMap((a) => {
  const walk = (c) => [Date.parse(c.at), ...(c.replies ?? []).flatMap(walk)];
  return [Date.parse(a.publishedAt), ...a.comments.flatMap(walk)];
});
const anchor = Math.max(...stamps);
const ago = (iso) => {
  const seconds = Math.round((anchor - Date.parse(iso)) / 1000) + 60;
  return `now() - interval '${seconds} seconds'`;
};

// Редакция — псевдоавтор без телеграма: у неё нет и не будет аккаунта.
const REDAKCIYA = 'izdanie';

const people = new Map();
const remember = (person, isEditor) => {
  const seen = people.get(person.username);
  people.set(person.username, {
    ...person,
    isEditor: (seen?.isEditor ?? false) || isEditor,
  });
};

for (const a of articles) {
  remember(a.author, true);
  const walk = (c) => {
    remember(c.author, false);
    (c.replies ?? []).forEach(walk);
  };
  a.comments.forEach(walk);
}

const lines = [];
lines.push('-- Сгенерировано db/seed/generate.mjs из web/src/data/mock.ts.');
lines.push('-- Правки вносить в моки и перегенерировать, а не сюда.');
lines.push('');
lines.push('begin;');
lines.push('');
lines.push('truncate comments, articles, users, rubrics restart identity cascade;');
lines.push('');

lines.push('insert into rubrics (slug, title, scope, position) values');
lines.push(
  rubrics
    .map((r, i) => `    (${q(r.slug)}, ${q(r.title)}, ${q(r.scope)}, ${i})`)
    .join(',\n') + ';',
);
lines.push('');

lines.push('insert into users (telegram_id, username, display_name, is_editor) values');
lines.push(
  [...people.values()]
    .map((p, i) => {
      const tg = p.username === REDAKCIYA ? 'null' : String(1000 + i);
      return `    (${tg}, ${q(p.username)}, ${q(p.name)}, ${p.isEditor})`;
    })
    .join(',\n') + ';',
);
lines.push('');

lines.push('insert into articles');
lines.push('    (slug, title, lead, dateline, body, priority, rubric_id, author_id, status, published_at)');
lines.push('values');
lines.push(
  articles
    .map(
      (a) =>
        `    (${q(a.slug)}, ${q(a.title)}, ${a.lead ? q(a.lead) : 'null'}, ${q(a.dateline)},\n` +
        `     ${arr(a.body)}, ${a.priority},\n` +
        `     (select id from rubrics where slug = ${q(a.rubric)}),\n` +
        `     (select id from users where username = ${q(a.author.username)}),\n` +
        `     'published', ${ago(a.publishedAt)})`,
    )
    .join(',\n') + ';',
);
lines.push('');

// Комментарии вставляются по одному: ответу нужен id уже вставленного корня,
// а он берётся из внешнего ключа мока через временную таблицу соответствий.
lines.push('create temporary table seed_comment_ids (mock_id text primary key, id bigint not null) on commit drop;');
lines.push('');

const emitComment = (articleSlug, c, parentMockId) => {
  const depth = parentMockId ? 1 : 0;
  const parent = parentMockId
    ? `(select id from seed_comment_ids where mock_id = ${q(parentMockId)})`
    : 'null';
  lines.push(
    'with inserted as (',
    '    insert into comments (article_id, parent_id, user_id, depth, body, created_at)',
    `    values ((select id from articles where slug = ${q(articleSlug)}),`,
    `            ${parent},`,
    `            (select id from users where username = ${q(c.author.username)}),`,
    `            ${depth}, ${q(c.text)}, ${ago(c.at)})`,
    '    returning id',
    ')',
    `insert into seed_comment_ids (mock_id, id) select ${q(c.id)}, id from inserted;`,
    '',
  );
  for (const reply of c.replies ?? []) {
    emitComment(articleSlug, reply, c.id);
  }
};

for (const a of articles) {
  for (const c of a.comments) emitComment(a.slug, c, null);
}

lines.push('commit;');
lines.push('');

writeFileSync(path.join(here, 'seed.sql'), lines.join('\n'), 'utf8');

const commentCount = articles.reduce(
  (n, a) => n + a.comments.reduce((m, c) => m + 1 + (c.replies?.length ?? 0), 0),
  0,
);
console.log(
  `seed.sql: рубрик ${rubrics.length}, людей ${people.size}, ` +
    `материалов ${articles.length}, комментариев ${commentCount}`,
);
