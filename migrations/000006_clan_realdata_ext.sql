-- 真实族谱数据导入扩展字段（唯一ID / OCR 溯源 / 原谱属性保留）
-- +goose Up

ALTER TABLE person
    ADD COLUMN IF NOT EXISTS unique_code       VARCHAR(40)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS father_code       VARCHAR(40)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS mother_code       VARCHAR(40)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS spouse_code       VARCHAR(80)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS child_codes       TEXT         DEFAULT '',
    ADD COLUMN IF NOT EXISTS grandfather_code  VARCHAR(40)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS origin_record_id  VARCHAR(160) DEFAULT '',
    ADD COLUMN IF NOT EXISTS generation_label  VARCHAR(40)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS descendant_count  INTEGER      DEFAULT 0,
    ADD COLUMN IF NOT EXISTS rank_label        VARCHAR(20)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS marriage_label    VARCHAR(20)  DEFAULT '',
    ADD COLUMN IF NOT EXISTS bi_label          VARCHAR(120) DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_person_code ON person(unique_code) WHERE flag = 1 AND unique_code <> '';
CREATE INDEX IF NOT EXISTS idx_clan_person_fcode ON person(father_code);
CREATE INDEX IF NOT EXISTS idx_clan_person_mcode ON person(mother_code);
CREATE INDEX IF NOT EXISTS idx_clan_person_scodes ON person(spouse_code);

-- +goose Down
DROP INDEX IF EXISTS idx_clan_person_scodes;
DROP INDEX IF EXISTS idx_clan_person_mcode;
DROP INDEX IF EXISTS idx_clan_person_fcode;
DROP INDEX IF EXISTS uq_clan_person_code;
