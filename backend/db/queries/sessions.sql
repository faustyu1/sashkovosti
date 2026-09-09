-- name: CreateSession :exec
insert into sessions (token_hash, user_id, user_agent, expires_at)
values (@token_hash, @user_id, @user_agent, @expires_at);

-- name: GetUserBySession :one
select u.id, u.telegram_id, u.username, u.display_name, u.photo_url,
       u.is_editor, u.is_banned
from sessions s
join users u on u.id = s.user_id
where s.token_hash = @token_hash
  and s.expires_at > now();

-- name: DeleteSession :exec
delete from sessions where token_hash = @token_hash;

-- Просроченные сессии чистятся при каждом входе: отдельный крон ради
-- таблицы такого размера не нужен.
-- name: DeleteExpiredSessions :exec
delete from sessions where expires_at <= now();
