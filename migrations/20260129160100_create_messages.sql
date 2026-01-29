-- +goose Up
CREATE TABLE IF NOT EXISTS messages (
  id SERIAL PRIMARY KEY,
  chat_id INT NOT NULL,
  text TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT fk_chats_messages
    FOREIGN KEY (chat_id) REFERENCES chats(id)
);

-- +goose Down
DROP TABLE IF EXISTS messages;
