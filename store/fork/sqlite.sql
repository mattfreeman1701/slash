-- Tables added by this fork. Kept outside store/migration so that upstream's
-- numbered migrations can never be skipped because the fork used their number.
-- Applied on every start, so every statement must be safe to repeat.

-- shortcut_alias holds extra keywords that open the same shortcut.
CREATE TABLE IF NOT EXISTS shortcut_alias (
  name TEXT NOT NULL PRIMARY KEY,
  shortcut_id INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_shortcut_alias_shortcut_id ON shortcut_alias(shortcut_id);

-- A keyword belongs to one shortcut, either as its name or as an alias.
CREATE TRIGGER IF NOT EXISTS shortcut_alias_not_a_name
BEFORE INSERT ON shortcut_alias
WHEN EXISTS (SELECT 1 FROM shortcut WHERE name = NEW.name)
BEGIN
  SELECT RAISE(ABORT, 'keyword is already a shortcut name');
END;

CREATE TRIGGER IF NOT EXISTS shortcut_new_name_not_an_alias
BEFORE INSERT ON shortcut
WHEN EXISTS (SELECT 1 FROM shortcut_alias WHERE name = NEW.name)
BEGIN
  SELECT RAISE(ABORT, 'keyword is already an alias');
END;

CREATE TRIGGER IF NOT EXISTS shortcut_renamed_not_an_alias
BEFORE UPDATE OF name ON shortcut
WHEN NEW.name <> OLD.name AND EXISTS (SELECT 1 FROM shortcut_alias WHERE name = NEW.name)
BEGIN
  SELECT RAISE(ABORT, 'keyword is already an alias');
END;

-- Covers every way a shortcut is deleted, including when its creator is removed.
CREATE TRIGGER IF NOT EXISTS shortcut_alias_cleanup
AFTER DELETE ON shortcut
BEGIN
  DELETE FROM shortcut_alias WHERE shortcut_id = OLD.id;
END;
