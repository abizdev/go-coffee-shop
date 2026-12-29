-- name: ListOrders :many
select id, status, created_at
from orders
order by id;

-- name: CreateOrder :one
insert into orders default values
returning id, status, created_at;