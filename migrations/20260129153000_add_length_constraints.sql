-- +goose Up
ALTER TABLE chats
  ALTER COLUMN title TYPE varchar(200);

ALTER TABLE chats
  DROP CONSTRAINT IF EXISTS chk_chats_title_len;

ALTER TABLE chats
  ADD CONSTRAINT chk_chats_title_len CHECK (length(title) >= 1);

ALTER TABLE messages
  ALTER COLUMN text TYPE varchar(5000);

ALTER TABLE messages
  DROP CONSTRAINT IF EXISTS chk_messages_text_len;

ALTER TABLE messages
  ADD CONSTRAINT chk_messages_text_len CHECK (length(text) >= 1);

-- +goose Down
ALTER TABLE messages
  DROP CONSTRAINT IF EXISTS chk_messages_text_len;

ALTER TABLE messages
  ALTER COLUMN text TYPE text;

ALTER TABLE chats
  DROP CONSTRAINT IF EXISTS chk_chats_title_len;

ALTER TABLE chats
  ALTER COLUMN title TYPE text;
