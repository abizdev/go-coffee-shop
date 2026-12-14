--  name: ListProucts :many
select id, name desctiption, price_cents, available
from products
order by idl