-- Издание: рубрики, люди, материалы, обсуждение, сессии.
-- Одна база на один сайт: у знакомого будет своя, схема та же.

create table rubrics (
    id         bigserial primary key,
    slug       text        not null unique,
    title      text        not null,
    -- Что редакция считает предметом рубрики. Показывается в шапке ленты.
    scope      text        not null default '',
    position   integer     not null default 0,
    created_at timestamptz not null default now()
);

-- Читатели и редакция в одной таблице: редактор — это тот же вход через
-- Telegram, только с флагом. У псевдоавтора «Редакция» telegram_id пуст.
create table users (
    id           bigserial primary key,
    telegram_id  bigint unique,
    username     text,
    display_name text        not null,
    photo_url    text,
    is_editor    boolean     not null default false,
    is_banned    boolean     not null default false,
    created_at   timestamptz not null default now()
);

create table articles (
    id           bigserial primary key,
    slug         text        not null unique,
    title        text        not null,
    -- Подзаголовок. Есть у приоритетов 1-2, у мелких новостей его нет.
    lead         text,
    -- Город дейтлайна: «МОСКВА, 8 сентября.»
    dateline     text        not null default 'Москва',
    -- Абзацы. Форматирования внутри нет — подача сухая, агентская.
    body         text[]      not null default '{}',
    -- Редакционный приоритет. Управляет размером подачи в ленте:
    -- 1 — молния во весь экран, 4 — строка сводки.
    priority     smallint    not null check (priority between 1 and 4),
    rubric_id    bigint      not null references rubrics (id) on delete restrict,
    author_id    bigint      not null references users (id) on delete restrict,
    status       text        not null default 'draft'
                 check (status in ('draft', 'scheduled', 'published')),
    published_at timestamptz,
    created_at   timestamptz not null default now(),
    updated_at   timestamptz not null default now(),

    -- Опубликованное обязано иметь время выхода, черновик — не обязан.
    constraint articles_published_has_time
        check (status <> 'published' or published_at is not null),
    constraint articles_scheduled_has_time
        check (status <> 'scheduled' or published_at is not null)
);

create index articles_feed_idx
    on articles (published_at desc, id desc)
    where status = 'published';

create index articles_rubric_feed_idx
    on articles (rubric_id, published_at desc, id desc)
    where status = 'published';

-- Обсуждение: два уровня и не глубже. Ответ на ответ уходит в тот же уровень.
create table comments (
    id         bigserial primary key,
    article_id bigint      not null references articles (id) on delete cascade,
    parent_id  bigint      references comments (id) on delete cascade,
    user_id    bigint      not null references users (id) on delete cascade,
    depth      smallint    not null default 0 check (depth in (0, 1)),
    body       text        not null check (length(btrim(body)) between 1 and 4000),
    created_at timestamptz not null default now(),
    -- Постмодерация: комментарий гасится, ветка ответов остаётся на месте.
    deleted_at timestamptz,

    constraint comments_root_has_no_parent
        check ((depth = 0) = (parent_id is null))
);

create index comments_article_idx on comments (article_id, created_at);
create index comments_parent_idx on comments (parent_id) where parent_id is not null;

-- Сессия хранится хешем: в базе нет ничего, чем можно войти.
create table sessions (
    token_hash bytea primary key,
    user_id    bigint      not null references users (id) on delete cascade,
    user_agent text        not null default '',
    created_at timestamptz not null default now(),
    expires_at timestamptz not null
);

create index sessions_user_idx on sessions (user_id);
create index sessions_expiry_idx on sessions (expires_at);
