create table if not exists albums (
    id serial primary key,
    name varchar(20) not null,
    added_at timestamptz default now(),
    user_id int references users(id) on delete cascade
);

alter table images add column album_id int references albums(id) on delete set null;