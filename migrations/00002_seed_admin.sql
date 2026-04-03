-- +goose Up
INSERT INTO card_keys (key_name, key_value, version)
SELECT 'default-key', '00112233445566778899AABBCCDDEEFF', 1
WHERE NOT EXISTS (SELECT 1 FROM card_keys WHERE key_name = 'default-key');

INSERT INTO terminals (serial_number, installation_address, name, description)
SELECT 'TERM-001', 'Main station', 'Main terminal', 'Seed terminal'
WHERE NOT EXISTS (SELECT 1 FROM terminals WHERE serial_number = 'TERM-001');

INSERT INTO cards (card_number, balance, is_blocked, owner_name, key_id)
SELECT 'CARD-0001', 500.00, 0, 'Ivan Petrov', id
FROM card_keys
WHERE key_name = 'default-key'
  AND NOT EXISTS (SELECT 1 FROM cards WHERE card_number = 'CARD-0001');

-- +goose Down
DELETE FROM cards WHERE card_number = 'CARD-0001';
DELETE FROM terminals WHERE serial_number = 'TERM-001';
DELETE FROM card_keys WHERE key_name = 'default-key';
