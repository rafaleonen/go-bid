-- name: CreateProduct :one
INSERT INTO products (
    seller_id, product_name, description,
    base_price, auction_end
)
VALUES ($1, $2, $3, $4, $5)
RETURNING id;

-- name: ListProducts :many
SELECT
    p.id,
    p.seller_id,
    p.product_name,
    p.description,
    p.base_price,
    p.auction_end,
    p.created_at,
    p.updated_at,
    u.user_name AS seller_name
FROM products p
JOIN users u ON p.seller_id = u.id
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg(page_size) OFFSET sqlc.arg(page_offset);

-- name: CountProducts :one
SELECT count(*) FROM products;

-- name: GetProductById :one
SELECT * FROM products
WHERE id = $1
LIMIT 1;
