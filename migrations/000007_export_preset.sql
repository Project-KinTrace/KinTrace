-- 成谱导出方案（参照原软件导出方案保存/载入/重命名/删除）
-- +goose Up

CREATE TABLE IF NOT EXISTS export_preset (
    id         BIGSERIAL PRIMARY KEY,
    name       VARCHAR(120) NOT NULL,
    config     JSONB        NOT NULL,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    flag       SMALLINT     NOT NULL DEFAULT 1
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_export_preset_name ON export_preset(name) WHERE flag = 1;

-- +goose Down
DROP INDEX IF EXISTS uq_clan_export_preset_name;
DROP TABLE IF EXISTS export_preset;
