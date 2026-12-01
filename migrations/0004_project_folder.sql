-- A project card lives in `<folder>/<Name>/<Name>.md`. The folder is `Projects` in an English vault
-- and `Projets` in a French one, so each project remembers which one it was found in.

-- +goose Up
ALTER TABLE project ADD COLUMN folder TEXT NOT NULL DEFAULT 'Projects';

-- +goose Down
ALTER TABLE project DROP COLUMN folder;
