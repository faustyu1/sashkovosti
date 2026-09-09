-- Ограничение частоты считает комментарии пользователя за последнюю минуту.
-- Без индекса это перебор всей таблицы на каждую отправку.
create index comments_author_recent_idx on comments (user_id, created_at desc);
