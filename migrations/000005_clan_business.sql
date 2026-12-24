-- 脉迹 KinTrace（宗族世系管理）业务表结构 —— goose 迁移 000005
-- 依据《族谱管理-需求规格说明书-V9》第三部分 M1 对象模型（14 张业务表 + 1 张快照台账表）
-- 公共字段：id BIGSERIAL 主键、flag SMALLINT DEFAULT 1（逻辑删除 0）、created_at/updated_at TEXT、
--          create_by/update_by BIGINT

-- +goose Up

-- OBJ-01 人员（AGG-PERSON-001 / Person）
CREATE TABLE IF NOT EXISTS person (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    gender VARCHAR(10) NOT NULL DEFAULT '男',
    generation INTEGER NOT NULL,
    person_type VARCHAR(20) NOT NULL DEFAULT '主要男性',
    branch_id BIGINT DEFAULT 0,
    gen_name_rel VARCHAR(100) DEFAULT '',
    is_alive VARCHAR(10) NOT NULL DEFAULT '未知',
    birth_date VARCHAR(32) DEFAULT '',
    lunar_birth VARCHAR(100) DEFAULT '',
    death_date VARCHAR(32) DEFAULT '',
    lunar_death VARCHAR(100) DEFAULT '',
    birth_place VARCHAR(255) DEFAULT '',
    burial_place VARCHAR(255) DEFAULT '',
    zi VARCHAR(50) DEFAULT '',
    hao VARCHAR(50) DEFAULT '',
    biao VARCHAR(50) DEFAULT '',
    hui VARCHAR(50) DEFAULT '',
    kao VARCHAR(50) DEFAULT '',
    bi VARCHAR(50) DEFAULT '',
    former_name VARCHAR(100) DEFAULT '',
    marriage_type VARCHAR(20) DEFAULT '未婚',
    rank INTEGER DEFAULT 0,
    show_in_main BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order INTEGER DEFAULT 0,
    adoption_type VARCHAR(10) NOT NULL DEFAULT '无',
    adoption_note VARCHAR(255) DEFAULT '',
    children_count INTEGER DEFAULT 0,
    death_cause VARCHAR(255) DEFAULT '',
    honor VARCHAR(255) DEFAULT '',
    biography TEXT DEFAULT '',
    important_dates VARCHAR(255) DEFAULT '',
    contact VARCHAR(100) DEFAULT '',
    photo_path VARCHAR(500) DEFAULT '',
    data_source VARCHAR(255) DEFAULT '',
    reliability VARCHAR(10) NOT NULL DEFAULT '中',
    remark TEXT DEFAULT '',
    archive_status VARCHAR(10) NOT NULL DEFAULT '正常',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_clan_person_name ON person(name);
CREATE INDEX IF NOT EXISTS idx_clan_person_gen ON person(generation);
CREATE INDEX IF NOT EXISTS idx_clan_person_branch ON person(branch_id);

-- OBJ-04 分支房派（AGG-BRANCH-001 / Branch）
CREATE TABLE IF NOT EXISTS branch (
    id BIGSERIAL PRIMARY KEY,
    branch_name VARCHAR(100) NOT NULL,
    parent_branch_id BIGINT DEFAULT 0,
    branch_type VARCHAR(50) DEFAULT 'branch',
    start_person_id BIGINT DEFAULT 0,
    generation_offset INTEGER DEFAULT 0,
    description VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);

-- OBJ-05 字辈表（AGG-GENSET-001 / GenNameSet）与子实体 字辈明细（GenName）
CREATE TABLE IF NOT EXISTS gen_name_set (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_genset_name ON gen_name_set(name) WHERE flag = 1;

CREATE TABLE IF NOT EXISTS gen_name (
    id BIGSERIAL PRIMARY KEY,
    set_id BIGINT NOT NULL,
    generation INTEGER NOT NULL,
    name_char VARCHAR(10) NOT NULL,
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_genname ON gen_name(set_id, generation) WHERE flag = 1;

-- OBJ-02 亲属关系（AGG-KINSHIP-001 / Kinship）
CREATE TABLE IF NOT EXISTS kinship (
    id BIGSERIAL PRIMARY KEY,
    relation_type VARCHAR(10) NOT NULL,
    person1_id BIGINT NOT NULL,
    person2_id BIGINT NOT NULL,
    relation_subtype VARCHAR(10) DEFAULT '亲生',
    belong_father_id BIGINT DEFAULT 0,
    remark VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_clan_kinship_p1 ON kinship(person1_id);
CREATE INDEX IF NOT EXISTS idx_clan_kinship_p2 ON kinship(person2_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_kinship ON kinship(person1_id, person2_id, relation_type) WHERE flag = 1;

-- OBJ-03 家庭（AGG-FAMILY-001 / Family）与子实体 家庭子女（FamilyChild）
CREATE TABLE IF NOT EXISTS family (
    id BIGSERIAL PRIMARY KEY,
    husband_id BIGINT DEFAULT 0,
    wife_id BIGINT DEFAULT 0,
    marriage_date VARCHAR(32) DEFAULT '',
    marriage_place VARCHAR(255) DEFAULT '',
    divorce_date VARCHAR(32) DEFAULT '',
    is_primary BOOLEAN NOT NULL DEFAULT TRUE,
    is_matrilocal BOOLEAN NOT NULL DEFAULT FALSE,
    spouse_label VARCHAR(50) DEFAULT '',
    remark VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);

CREATE TABLE IF NOT EXISTS family_child (
    id BIGSERIAL PRIMARY KEY,
    family_id BIGINT NOT NULL,
    child_id BIGINT NOT NULL,
    child_order INTEGER DEFAULT 0,
    relationship_type VARCHAR(10) NOT NULL DEFAULT '亲生',
    remark VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_family_child ON family_child(family_id, child_id) WHERE flag = 1;

-- OBJ-06 女儿详情（AGG-DAUGHTER-001 / DaughterDetail）
CREATE TABLE IF NOT EXISTS daughter_detail (
    id BIGSERIAL PRIMARY KEY,
    person_id BIGINT NOT NULL,
    marry_out_time VARCHAR(100) DEFAULT '',
    husband_name VARCHAR(100) DEFAULT '',
    husband_addr VARCHAR(255) DEFAULT '',
    husband_father VARCHAR(100) DEFAULT '',
    husband_contact VARCHAR(100) DEFAULT '',
    children_names VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_daughter_person ON daughter_detail(person_id) WHERE flag = 1;

-- OBJ-07 人生事件（AGG-EVENT-001 / LifeEvent）
CREATE TABLE IF NOT EXISTS life_event (
    id BIGSERIAL PRIMARY KEY,
    event_type VARCHAR(50) NOT NULL,
    person_id BIGINT DEFAULT 0,
    family_id BIGINT DEFAULT 0,
    event_date VARCHAR(32) DEFAULT '',
    lunar_date VARCHAR(100) DEFAULT '',
    event_place VARCHAR(255) DEFAULT '',
    description TEXT DEFAULT '',
    remark VARCHAR(500) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);

-- OBJ-08 导入批次（AGG-IMPORT-001 / ImportBatch）与子实体 导入明细行（ImportLine）
CREATE TABLE IF NOT EXISTS import_batch (
    id BIGSERIAL PRIMARY KEY,
    batch_no VARCHAR(50) NOT NULL,
    batch_name VARCHAR(200) NOT NULL,
    source_file VARCHAR(500) DEFAULT '',
    field_mapping TEXT DEFAULT '',
    total_rows INTEGER DEFAULT 0,
    planned_new INTEGER DEFAULT 0,
    imported_count INTEGER DEFAULT 0,
    skipped_count INTEGER DEFAULT 0,
    failed_count INTEGER DEFAULT 0,
    batch_status VARCHAR(20) NOT NULL DEFAULT '草稿',
    audit_opinion VARCHAR(500) DEFAULT '',
    submit_time TEXT,
    submit_by BIGINT DEFAULT 0,
    instance_id BIGINT DEFAULT 0,
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_import_no ON import_batch(batch_no) WHERE flag = 1;

CREATE TABLE IF NOT EXISTS import_line (
    id BIGSERIAL PRIMARY KEY,
    batch_id BIGINT NOT NULL,
    line_no INTEGER NOT NULL,
    row_data TEXT NOT NULL,
    handle_result VARCHAR(20) NOT NULL DEFAULT '待处理',
    fail_reason VARCHAR(500) DEFAULT '',
    person_id BIGINT DEFAULT 0,
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_clan_import_line_batch ON import_line(batch_id);

-- OBJ-09 数据校验问题（AGG-ISSUE-001 / QualityIssue）
CREATE TABLE IF NOT EXISTS quality_issue (
    id BIGSERIAL PRIMARY KEY,
    check_code VARCHAR(50) NOT NULL,
    issue_name VARCHAR(100) NOT NULL,
    category VARCHAR(20) NOT NULL DEFAULT '逻辑',
    severity VARCHAR(20) NOT NULL DEFAULT '待判',
    issue_desc TEXT DEFAULT '',
    person_ids_json TEXT DEFAULT '[]',
    suggestion VARCHAR(500) DEFAULT '',
    handle_status VARCHAR(20) NOT NULL DEFAULT '待处理',
    reason VARCHAR(500) DEFAULT '',
    scan_batch_no VARCHAR(50) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
CREATE INDEX IF NOT EXISTS idx_clan_issue_check ON quality_issue(check_code, handle_status);

-- OBJ-10 替换词条（AGG-REPLACE-001 / ReplaceEntry）
CREATE TABLE IF NOT EXISTS replace_entry (
    id BIGSERIAL PRIMARY KEY,
    original_word VARCHAR(100) NOT NULL,
    target_word VARCHAR(100) NOT NULL,
    is_protect BOOLEAN NOT NULL DEFAULT FALSE,
    remark VARCHAR(255) DEFAULT '',
    flag SMALLINT NOT NULL DEFAULT 1,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    create_by BIGINT DEFAULT 0,
    update_by BIGINT DEFAULT 0
);
CREATE UNIQUE INDEX IF NOT EXISTS uq_clan_replace_word ON replace_entry(original_word) WHERE flag = 1;

-- 全局单例 项目档案配置（AGG-PROJECT-001 / ProjectMeta）
CREATE TABLE IF NOT EXISTS project_meta (
    id BIGSERIAL PRIMARY KEY,
    project_name VARCHAR(200) DEFAULT '',
    hall_name VARCHAR(100) DEFAULT '',
    description VARCHAR(1000) DEFAULT '',
    icon VARCHAR(50) DEFAULT 'shrine',
    updated_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS')
);
INSERT INTO project_meta (id, project_name, hall_name, description, icon)
SELECT 1, '罗氏宗族世系谱', '敦本堂', '脉迹 KinTrace BS 版 · 宗族世系数据管理', 'shrine'
WHERE NOT EXISTS (SELECT 1 FROM project_meta WHERE id = 1);

-- 修复快照台账（支撑 FUNC-20/21/22 回滚快照，非独立业务对象）
CREATE TABLE IF NOT EXISTS repair_snapshot (
    id BIGSERIAL PRIMARY KEY,
    snapshot_path VARCHAR(500) NOT NULL,
    action_type VARCHAR(50) NOT NULL,
    summary VARCHAR(500) DEFAULT '',
    created_by BIGINT DEFAULT 0,
    created_at TEXT DEFAULT to_char(now(), 'YYYY-MM-DD HH24:MI:SS'),
    rolled_back SMALLINT NOT NULL DEFAULT 0,
    rolled_at TEXT
);

-- +goose Down
DROP TABLE IF EXISTS repair_snapshot;
DROP TABLE IF EXISTS project_meta;
DROP TABLE IF EXISTS replace_entry;
DROP TABLE IF EXISTS quality_issue;
DROP TABLE IF EXISTS import_line;
DROP TABLE IF EXISTS import_batch;
DROP TABLE IF EXISTS life_event;
DROP TABLE IF EXISTS daughter_detail;
DROP TABLE IF EXISTS family_child;
DROP TABLE IF EXISTS family;
DROP TABLE IF EXISTS kinship;
DROP TABLE IF EXISTS gen_name;
DROP TABLE IF EXISTS gen_name_set;
DROP TABLE IF EXISTS branch;
DROP TABLE IF EXISTS person;
