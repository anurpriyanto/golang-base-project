create table if not exists account(
    id bigserial primary key,
    full_name varchar(200)not null,
    email varchar(200) not null unique,
    phone_number varchar(20) not null unique, 
    password varchar(255) not null
);

-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS partner_users (
                                             id VARCHAR(255) PRIMARY KEY,
                                             user_name VARCHAR(255) NOT NULL,
                                             password VARCHAR(255) NOT NULL,
                                             status INTEGER NOT NULL,
                                             created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                             updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                             created_by VARCHAR(255) NOT NULL,
                                             updated_by VARCHAR(255) NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_partner_users_user_name ON partner_users(user_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_partner_users_user_name;
DROP TABLE IF EXISTS partner_users;
-- +goose StatementEnd