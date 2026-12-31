-- name: ListOrders :many
select id, status, created_at
from orders
order by id;

-- name: CreateOrder :one
insert into orders default values
returning id, status, created_at;

-- name: CreateOrderItem :exec
insert into order_items (
  order_id,
  product_id,
  product_name,
  unit_price_cents,
  quantity
)
values ($1, $2, $3, $4, $5);