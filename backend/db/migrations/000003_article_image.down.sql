alter table articles drop constraint if exists articles_image_has_alt;
alter table articles drop column if exists image_alt;
alter table articles drop column if exists image_path;
