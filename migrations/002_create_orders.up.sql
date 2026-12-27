create type order_status as enum (
  'pending',
  'processing',
  'completed',
  'canceled'
);

create table orders (
  id bigint generated always as identity primary key,
  status order_status not null default 'pending',
  created_at timestamptz not null default now()
);

create table order_items (
  id bigint generated always as identity primary key,
  order_id bigint not null references orders(id) on delete cascade,
  product_id bigint not null references products(id) on delete restrict,
  product_name text not null,
  unit_price_cents bigint not null check(unit_price_cents > 0),
  quantity int not null check (quantity > 0)
);

create index idx_order_items_order_id on order_items(order_id);