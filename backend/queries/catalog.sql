-- name: ListCategories :many
SELECT * FROM categories WHERE active ORDER BY sort_order, id;

-- name: ListRegions :many
SELECT * FROM regions ORDER BY sort_order, id;
