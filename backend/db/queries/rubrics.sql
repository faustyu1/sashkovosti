-- name: ListRubrics :many
select id, slug, title, scope
from rubrics
order by position, title;

-- name: GetRubricBySlug :one
select id, slug, title, scope
from rubrics
where slug = $1;
