-- Редакционные запросы: видят всё, включая черновики и отложенное.
-- Отделены от публичных намеренно — чтобы нельзя было случайно отдать
-- неопубликованное в ленту.

-- name: ListAllArticles :many
select
    a.id,
    a.slug,
    a.title,
    a.priority,
    a.status,
    a.published_at,
    a.updated_at,
    r.slug  as rubric_slug,
    r.title as rubric_title,
    u.display_name as author_name,
    (select count(*)
       from comments c
      where c.article_id = a.id
        and c.deleted_at is null)::int as comment_count
from articles a
join rubrics r on r.id = a.rubric_id
join users   u on u.id = a.author_id
order by coalesce(a.published_at, a.updated_at) desc, a.id desc;

-- name: GetArticleForEdit :one
select
    a.id, a.slug, a.title, a.lead, a.dateline, a.body, a.priority,
    a.status, a.published_at, a.image_path, a.image_alt,
    a.rubric_id, a.author_id,
    r.slug as rubric_slug
from articles a
join rubrics r on r.id = a.rubric_id
where a.id = $1;

-- «Опубликовать сейчас» — это пустое время выхода: его проставляет сама
-- база своим now(). Часы процесса и часы Postgres расходятся на десятки
-- миллисекунд, и время, поставленное процессом, может на мгновение
-- оказаться в будущем — тогда лента материал не покажет.
-- Выражение вынесено в CTE: иначе sqlc сворачивает его в простой параметр.

-- name: CreateArticle :one
with input as (
    select @status::text                        as status,
           sqlc.narg('published_at')::timestamptz as at
)
insert into articles
    (slug, title, lead, dateline, body, priority, rubric_id, author_id,
     status, published_at, image_path, image_alt)
select @slug, @title, sqlc.narg('lead'), @dateline, @body, @priority,
       @rubric_id, @author_id,
       input.status,
       coalesce(input.at, case when input.status <> 'draft' then now() end),
       sqlc.narg('image_path'), @image_alt
from input
returning id, slug;

-- name: UpdateArticle :one
with input as (
    select @status::text                        as status,
           sqlc.narg('published_at')::timestamptz as at
)
update articles set
    slug         = @slug,
    title        = @title,
    lead         = sqlc.narg('lead'),
    dateline     = @dateline,
    body         = @body,
    priority     = @priority,
    rubric_id    = @rubric_id,
    status       = input.status,
    published_at = coalesce(input.at, case when input.status <> 'draft' then now() end),
    image_path   = sqlc.narg('image_path'),
    image_alt    = @image_alt,
    updated_at   = now()
from input
where articles.id = @id
returning articles.id, articles.slug;

-- name: DeleteArticle :one
delete from articles where id = $1 returning id;

-- name: SlugTaken :one
select exists (
    select 1 from articles where slug = @slug and id <> @exclude_id
)::boolean;

-- Рубрики. Меняются редко, но заводить их через psql — не дело:
-- редакция должна справляться сама.

-- name: ListRubricsWithCounts :many
select r.id, r.slug, r.title, r.scope, r.position,
       (select count(*) from articles a where a.rubric_id = r.id)::int as article_count
from rubrics r
order by r.position, r.title;

-- name: CreateRubric :one
insert into rubrics (slug, title, scope, position)
values (@slug, @title, @scope, @position)
returning id, slug;

-- name: UpdateRubric :one
update rubrics
set slug = @slug, title = @title, scope = @scope, position = @position
where id = @id
returning id, slug;

-- Рубрику с материалами не удалить: внешний ключ стоит на restrict,
-- но проверяем заранее, чтобы сказать это словами, а не кодом ошибки.
-- name: CountArticlesInRubric :one
select count(*)::int from articles where rubric_id = @rubric_id;

-- name: DeleteRubric :one
delete from rubrics where id = $1 returning id;

-- name: RubricSlugTaken :one
select exists (
    select 1 from rubrics where slug = @slug and id <> @exclude_id
)::boolean;
