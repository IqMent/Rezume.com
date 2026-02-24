-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS passwords (
    id FOREIGN KEY REFERENCES users(id),
    password_hash VARCHAR(32) NOT NULL,
    time BIGINT NOT NULL,
    memory BIGINT NOT NULL,
    threads INT NOT NULL,
    key_length INT NOT NULL,
    PRIMARY KEY (id)
)
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS passwords;
-- +goose StatementEnd
