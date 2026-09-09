-- Лента: только опубликованное, время выхода уже наступило.
-- Пагинация keyset по паре (published_at, id) — она устойчива к тому,
-- что во время листания выходит новая новость.

-- name: ListFeed :many
select
    a.id,
    a.slug,
    a.title,
    a.lead,
    a.dateline,
    a.priority,
    a.published_at,
    r.slug  as rubric_slug,
    r.title as rubric_title,
    u.display_name as author_name,
    u.username     as author_username,
    (select count(*)
       from comments c
      where c.article_id = a.id
        and c.deleted_at is null)::int as comment_count
from articles a
join rubrics r on r.id = a.rubric_id
join users   u on u.id = a.author_id
where a.status = 'published'
  and a.published_at <= now()
  and (
        sqlc.narg('before_published_at')::timestamptz is null
     or (a.published_at, a.id)
        < (sqlc.narg('before_published_at')::timestamptz, sqlc.narg('before_id')::bigint)
  )
order by a.published_at desc, a.id desc
limit sqlc.arg('lim');

-- name: ListFeedByRubric :many
select
    a.id,
    a.slug,
    a.title,
    a.lead,
    a.dateline,
    a.priority,
    a.published_at,
    r.slug  as rubric_slug,
    r.title as rubric_title,
    u.display_name as author_name,
    u.username     as author_username,
    (select count(*)
       from comments c
      where c.article_id = a.id
        and c.deleted_at is null)::int as comment_count
from articles a
join rubrics r on r.id = a.rubric_id
join users   u on u.id = a.author_id
where a.status = 'published'
  and a.published_at <= now()
  and r.slug = sqlc.arg('rubric_slug')
  and (
        sqlc.narg('before_published_at')::timestamptz is null
     or (a.published_at, a.id)
        < (sqlc.narg('before_published_at')::timestamptz, sqlc.narg('before_id')::bigint)
  )
order by a.published_at desc, a.id desc
limit sqlc.arg('lim');

-- name: GetArticleBySlug :one
select
    a.id,
    a.slug,
    a.title,
    a.lead,
    a.dateline,
    a.body,
    a.priority,
    a.published_at,
    a.image_path,
    a.image_alt,
    r.slug  as rubric_slug,
    r.title as rubric_title,
    u.display_name as author_name,
    u.username     as author_username
from articles a
join rubrics r on r.id = a.rubric_id
join users   u on u.id = a.author_id
where a.slug = sqlc.arg('slug')
  and a.status = 'published'
  and a.published_at <= now();
