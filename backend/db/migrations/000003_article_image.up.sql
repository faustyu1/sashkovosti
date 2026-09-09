-- Обложка. В ленте её нет намеренно — лента типографическая, — но
-- превью в Telegram и ВК без картинки выглядит пустым, а издание живёт
-- на репостах. Поэтому обложка показывается на странице материала
-- и уходит в Open Graph.
alter table articles
    add column image_path text,
    add column image_alt  text not null default '';

-- Описание без картинки — бессмыслица, картинка без описания — недоступна
-- тем, кто её не видит. Либо оба поля, либо ни одного.
alter table articles
    add constraint articles_image_has_alt
        check (image_path is null or length(btrim(image_alt)) > 0);
