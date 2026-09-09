-- Плоский список: дерево на два уровня собирается в Go, это дешевле,
-- чем рекурсивный запрос ради заведомо мелкой глубины.

-- name: ListCommentsByArticle :many
select
    c.id,
    c.parent_id,
    c.depth,
    c.body,
    c.created_at,
    u.display_name as author_name,
    u.username     as author_username,
    u.photo_url    as author_photo
from comments c
join users u on u.id = c.user_id
where c.article_id = sqlc.arg('article_id')
  and c.deleted_at is null
order by c.created_at, c.id;

-- Комментировать можно только то, что вышло: черновик и отложенное
-- недоступны даже по прямой ссылке.
-- name: GetPublishedArticleIDBySlug :one
select id from articles
where slug = @slug
  and status = 'published'
  and published_at <= now();

-- name: GetCommentForReply :one
select id, article_id, parent_id, depth, deleted_at
from comments
where id = @id;

-- name: CreateComment :one
insert into comments (article_id, parent_id, user_id, depth, body)
values (@article_id, sqlc.narg('parent_id'), @user_id, @depth, @body)
returning id, created_at;

-- Ограничение частоты: сколько реплик человек оставил за последние N секунд.
-- name: CountRecentCommentsByUser :one
select count(*)::int
from comments
where user_id = @user_id
  and created_at > now() - make_interval(secs => @window_seconds::int);

-- Постмодерация: гасим, а не удаляем. Ветка ответов остаётся на месте.
-- name: SoftDeleteComment :one
update comments
set deleted_at = now()
where id = @id and deleted_at is null
returning id, article_id;
