-- +goose Up
ALTER TABLE messages DROP CONSTRAINT IF EXISTS fk_chats_messages;

ALTER TABLE messages
  ADD CONSTRAINT fk_chats_messages
  FOREIGN KEY (chat_id) REFERENCES chats(id)
  ON DELETE CASCADE;

-- +goose Down
ALTER TABLE messages DROP CONSTRAINT IF EXISTS fk_chats_messages;

ALTER TABLE messages
  ADD CONSTRAINT fk_chats_messages
  FOREIGN KEY (chat_id) REFERENCES chats(id);
