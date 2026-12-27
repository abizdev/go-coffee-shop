create table products (
  id bigint generated always as identity primary key,
  name text not null,
  description text not null default '',
  price_cents bigint not null check(price_cents > 0),
  available boolean not null default true
)