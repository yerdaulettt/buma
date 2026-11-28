create extension if not exists pgcrypto;

insert into users (id, name, email, hash)
select i, random()::varchar(10), i::varchar(40), crypt(i::text, gen_salt('bf', 10)) from generate_series(1, 20) as i;

insert into albums (id, name, user_id) select generate_series(1, 300), random()::varchar(10), floor(random() * 20 + 1);

insert into images (id, image_type, s3_key, user_id, album_id)
select generate_series(1, 100000), 'png', random()::varchar(50), floor(random() * 20 + 1), floor(random() * 300 + 1);