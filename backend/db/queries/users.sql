-- Вход через Telegram: тот же человек — та же строка. Имя и фото
-- обновляются при каждом входе, права и бан — нет.

-- name: UpsertTelegramUser :one
insert into users (telegram_id, username, display_name, photo_url)
values (@telegram_id, sqlc.narg('username'), @display_name, sqlc.narg('photo_url'))
on conflict (telegram_id) do update
set username     = excluded.username,
    display_name = excluded.display_name,
    photo_url    = excluded.photo_url
returning id, telegram_id, username, display_name, photo_url, is_editor, is_banned;

-- name: GetUserByID :one
select id, telegram_id, username, display_name, photo_url, is_editor, is_banned
from users
where id = $1;

-- Права редактора выдаются вручную: список редакции меняется раз в год.
-- name: SetEditor :exec
update users set is_editor = @is_editor where id = @id;
