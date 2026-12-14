-- name: ListProducts :many
select id, name, description, price_cents, available
from products
order by id;

-- name: FindProductByID :one
select id, name, description, price_cents, available
from products
where id = $1;

-- name: CreateProduct :one
insert into products (name, description, price_cents, available)
values ($1, $2, $3, $4)
returning id, name, description, price_cents, available;

-- name: UpdateProduct :one
update products
set name = $2,
    description = $3,
    price_cents = $4,
    available = $5
where id = $1
returning id, name, description, price_cents, available;

-- name: DeleteProduct :execrows
delete from products
where id = $1;