CREATE TABLE products (
    id          text primary key not null,
    sku         text unique not null,
    name        text not null,
    description text not null,
    price       text not null,
    created_at  text not null
);
