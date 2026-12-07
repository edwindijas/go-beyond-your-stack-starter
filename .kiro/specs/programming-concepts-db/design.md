# Design Document

## 1. Current architecture and schema assessment

Findings from inspecting `apps/server` (the repository was not modified while writing this spec):

| Area | Current state | Consequence for this design |
|---|---|---|
| Database | Postgres 16 via docker compose, `pgx/v5` pool | Use the same engine and driver. No new dependency. |
| Migrations | `golang-migrate`, `migrations/NNNNNN_name.{up,down}.sql`, sequential, versions 1 to 3 | Add `000004` to `000007`. Create with `make migrate-create name=...`. |
| Existing tables | `skills` (`BIGINT` identity ID, technologies such as "Python"), enum `skill_type`, function `set_updated_at()` | `skills` is **not** the table `skill_id` refers to (AD2). Its `BIGINT GENERATED ALWAYS AS IDENTITY` key and `pgtype.Int8` parent are the pattern the new primary key follows. Reuse `set_updated_at()` and the `TIMESTAMPTZ NOT NULL DEFAULT now()` timestamp convention. |
| Constraint style | Named `CHECK` constraints (`skills_name_not_blank`, `skills_no_self_parent`), `ON DELETE RESTRICT` for parent links, Postgres enum for a closed value set | Follow it: named constraints, RESTRICT for hierarchy, enums for `level`, `relationship`, `learning_action`. |
| sqlc | `sqlc.yaml` v2, one `sql` entry, `schema: migrations`, `queries: features/skills/queries`, `out: features/skills/db`, package `db`, `sql_package: pgx/v5`, `emit_json_tags`, override `timestamptz` to `time.Time`. sqlc v1.31.1 | Add a second `sql` entry to the same file. Same engine, package name, driver and override. |
| Feature layout | `features/<name>/{routes,controllers,services,repositories,db,queries,internal}`. A feature may not import another feature. | New feature `features/concepts` with its own `db/`, `queries/`, `repositories/`, `internal/testdb`. |
| Tests | `testing` plus `rapid`. DB tests use `features/skills/internal/testdb`, which applies every `*.up.sql` and drops `skills`, `skill_type` and `set_updated_at()` on cleanup. | The skills helper breaks once new migrations exist. It must be updated (section 9). A new `internal/testdb` is needed for `concepts` because Go's `internal` rule blocks importing the skills one. |
| Catalogue data | 391 `concept.json` (28 roots, 515 prerequisite links, 588 related links, 785 objectives, 536 distinct tags). 390 `comparison.json` with usable mappings. | Sizes the indexes and the load test. |
| Mapping data | `comparison.json` maps `source_lang -> target_lang -> [entry]`. Entries have `source`, `target`, `scores{7 keys}`, `overall_similarity`, `relationship`, `learning_action`. 55,185 entries have a non-null source. 38,853 have a non-null target and are unique per (concept, source, target). The other 16,332 have `target: null`, `relationship: none`, `learning_action: new`. 0 duplicates. 0 entries with `source = target`. Scores are in [0,1] with at most 2 decimals. | Drives the nullability, uniqueness and range decisions in section 3. |
| Data problems found | `data/programming/basic/comparison-operators/` contains `comparison.json` but no `concept.json`. | A future importer must skip or fail on it, because its `skill_id` has no concept row. Out of scope here, listed in Risks. |

Assumptions: language-specific IDs (`bash.functions`) are not stored in any table, so `source` and `target` are plain `TEXT` without a foreign key. `data/lang/constructs.json` holds those constructs, but loading it is not part of this task.

## 2. Architecture decisions

| ID | Decision | Alternatives | Reason |
|---|---|---|---|
| AD1 | New feature `features/concepts` with its own `db/` and `queries/`, and a second `sql` entry in the existing `sqlc.yaml`. | Put queries in `features/skills`. Add a second config file. | Matches "one folder per feature" and the rule that features do not import each other. One config file as required. |
| AD2 | `skill_id` references `programming_concepts(id)`. | Reference `skills(id)`. | `skills` holds technologies. Mapping data is keyed by catalogue concepts (`prog.*`), so only `programming_concepts` fits. Both keys are `BIGINT`, so the type does not distinguish them. The foreign key to `programming_concepts` is what keeps them apart. |
| AD3 | Mappings are directional: one row per (skill, source, target). | One row per unordered pair. | 6,808 of the 37,726 reverse pairs in the data have different scores each way. Storing both rows keeps the data as is, and a lookup by source or target needs no `OR`. |
| AD4 | Rows with `target: null` are not stored. Absence of a mapping means "no equivalent, learn new". | Nullable `target` column. | Keeps `UNIQUE (skill_id, source, target)` meaningful (NULLs never collide in a unique constraint) and removes 16,332 rows that carry no information beyond absence. The application treats a missing mapping as `none` / `new`. |
| AD5 | Related concepts are stored in both directions. | One row per pair with `concept_id < related_concept_id`. | The catalogue guarantees symmetry. Reads are a plain indexed lookup. The add and remove queries write both rows atomically. |
| AD6 | `NUMERIC(4,3)` with `CHECK BETWEEN 0 AND 1`, mapped to `float64` through a sqlc override. | `REAL`, `DOUBLE PRECISION`, `NUMERIC` mapped to `pgtype.Numeric`. | Exact decimals in storage, three decimals of headroom over the data. `float64` is easy to use in Go. The error from rounding is below 0.0005 and irrelevant for scores. |
| AD7 | Postgres enums for `level`, `relationship`, `learning_action`. | `TEXT` plus `CHECK`. | Same pattern as `skill_type`. sqlc generates typed constants. Adding a value later needs `ALTER TYPE ... ADD VALUE`, which is acceptable for these closed sets. |
| AD8 | `sub_concepts` is derived from `parent_id`. | Separate table. | Required by the brief. A duplicate would drift from `parent_id`. |
| AD9 | Objective position is 0-based and `UNIQUE (concept_id, position)` is `DEFERRABLE INITIALLY DEFERRED`. | Immediate unique, gaps allowed. | A reorder (swap) in a single statement would fail an immediate unique check. Deferred checks run at commit. Consequence: `ON CONFLICT` cannot use this constraint, so objective inserts are plain inserts. |
| AD11 | `programming_concepts.id` is a `BIGINT` identity. The catalogue's `prog.*` string is kept as `code` (`NOT NULL UNIQUE`). | Keep the string as primary key. Drop the string and keep only the title in `name`. | The brief asked for a numeric key. Numeric foreign keys are smaller and match `skills`. The string is still the identifier in the catalogue files, in `comparison.json` and in any API, so it stays as a unique column. `name` stays the display title. |
| AD10 | Cycles of length two or more in `parent_id` and in prerequisites are not prevented by the database. | Triggers. | Only self references are cheap to forbid with `CHECK`. The catalogue validator already checks cycles. The hierarchy query carries a visited-path guard so a bad cycle cannot loop. |

Log these as worklog decisions when the first code lands: AD1 (feature and sqlc layout), AD3 and AD4 (mapping model), AD6 (score type), AD11 (numeric key and `code`). Use the next free IDs (currently D6 to D10), add them to `.worklog/README.md` in the same commit as the first migration, and end that commit message with the `Decision: Dn` trailers. Do not include personal details.

## 3. Proposed schema

### 3.1 Entity relationship diagram

```mermaid
erDiagram
    programming_concepts ||--o{ programming_concepts : "parent_id (RESTRICT)"
    programming_concepts ||--o{ concept_prerequisites : "concept_id (CASCADE)"
    programming_concepts ||--o{ concept_prerequisites : "prerequisite_concept_id (CASCADE)"
    programming_concepts ||--o{ concept_related_concepts : "concept_id (CASCADE)"
    programming_concepts ||--o{ concept_related_concepts : "related_concept_id (CASCADE)"
    programming_concepts ||--o{ concept_learning_objectives : "concept_id (CASCADE)"
    programming_concepts ||--o{ concept_tags : "concept_id (CASCADE)"
    tags ||--o{ concept_tags : "tag_id (RESTRICT)"
    programming_concepts ||--o{ skill_similarity_mappings : "skill_id (CASCADE)"

    programming_concepts {
        bigint id PK
        text code UK
        text name
        text slug
        text description
        concept_level level
        text category
        bigint parent_id FK "nullable"
        timestamptz created_at
        timestamptz updated_at
    }
    concept_prerequisites {
        bigint concept_id PK,FK
        bigint prerequisite_concept_id PK,FK
    }
    concept_related_concepts {
        bigint concept_id PK,FK
        bigint related_concept_id PK,FK
    }
    concept_learning_objectives {
        bigint id PK
        bigint concept_id FK
        text objective
        int position
    }
    tags {
        bigint id PK
        text name UK
    }
    concept_tags {
        bigint concept_id PK,FK
        bigint tag_id PK,FK
    }
    skill_similarity_mappings {
        bigint id PK
        bigint skill_id FK
        text source
        text target
        numeric scores_purpose
        numeric scores_syntax
        numeric scores_semantics
        numeric scores_behaviour
        numeric scores_memory
        numeric scores_type_system
        numeric scores_runtime
        numeric overall_similarity
        similarity_relationship relationship
        learning_action learning_action
        timestamptz created_at
        timestamptz updated_at
    }
```

### 3.2 Tables

| Table | Key | Foreign keys (on delete) | Unique | Notes |
|---|---|---|---|---|
| `programming_concepts` | `id BIGINT identity` | `parent_id` to self (RESTRICT) | `code`, `(level, slug)` | All columns `NOT NULL` except `parent_id`. Root concepts have `parent_id IS NULL`. `code` holds the `prog.*` string, `name` the title. |
| `concept_prerequisites` | `(concept_id, prerequisite_concept_id)` | both to `programming_concepts` (CASCADE) | the primary key | `CHECK concept_id <> prerequisite_concept_id`. |
| `concept_related_concepts` | `(concept_id, related_concept_id)` | both to `programming_concepts` (CASCADE) | the primary key | Stored in both directions. `CHECK` no self link. |
| `concept_learning_objectives` | `id BIGINT identity` | `concept_id` (CASCADE) | `(concept_id, position)` deferred | `position >= 0`, 0-based. |
| `tags` | `id BIGINT identity` | none | `name` | `name` is lowercase kebab-case, matching all 536 catalogue tags. |
| `concept_tags` | `(concept_id, tag_id)` | `concept_id` (CASCADE), `tag_id` (RESTRICT) | the primary key | Tags cannot be deleted while in use. |
| `skill_similarity_mappings` | `id BIGINT identity` | `skill_id` to `programming_concepts` (CASCADE) | `(skill_id, source, target)` | 7 score columns plus `overall_similarity`, all `NUMERIC(4,3) NOT NULL`, each `CHECK BETWEEN 0 AND 1`. |

### 3.3 Nullability, cascade and referential rules

- Every column is `NOT NULL` except `programming_concepts.parent_id`.
- Hierarchy uses RESTRICT (as `skills.parent_id` does), so a parent cannot be deleted before its children.
- Link tables and mappings use CASCADE from the concept, so deleting a leaf concept leaves no orphans.
- `concept_tags.tag_id` uses RESTRICT so a tag shared by several concepts cannot be removed by accident. No tag delete query is provided. Unused tags are cleaned up by a future maintenance task.
- The only invalid self-reference prevented is direct (`parent_id = id`, prerequisite or related equal to the concept). See AD10 for longer cycles.
- Level ordering between a concept and its prerequisites ("never lower than its prerequisites") is a catalogue validator rule and is not enforced in SQL.

### 3.4 Relationship semantics for mappings

Directional (AD3). `source` is the language construct the learner already knows. `target` is the construct being learned. To answer "what do I know that helps with C++ functions", query by `target`. To answer "what does my Bash knowledge give me", query by `source`.

## 4. Migration implementation plan

Create each pair with `make migrate-create name=<name>` from `apps/server`, then fill in the generated files. Do not edit migrations 1 to 3.

| Version | Name | Creates | Depends on |
|---|---|---|---|
| 000004 | `create_programming_concepts` | enum `concept_level`, `programming_concepts`, 2 indexes, trigger | `set_updated_at()` from 000001 |
| 000005 | `create_concept_relations` | `concept_prerequisites`, `concept_related_concepts`, `concept_learning_objectives`, reverse-lookup indexes | 000004 |
| 000006 | `create_tags` | `tags`, `concept_tags`, index | 000004 |
| 000007 | `create_skill_similarity_mappings` | enums `similarity_relationship`, `learning_action`, `skill_similarity_mappings`, 2 indexes, trigger | 000004 |

000005, 000006 and 000007 depend only on 000004, so the order among them is a convention. Applying in numeric order satisfies every dependency.

Each migration runs inside the single implicit transaction `golang-migrate` uses for a multi-statement Postgres file, so a failure leaves nothing half applied (all statements are transactional DDL).

### 000004

```sql
CREATE TYPE concept_level AS ENUM ('basic', 'intermediate', 'advanced');

CREATE TABLE programming_concepts (
    id          BIGINT        GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT          NOT NULL,
    name        TEXT          NOT NULL,
    slug        TEXT          NOT NULL,
    description TEXT          NOT NULL,
    level       concept_level NOT NULL,
    category    TEXT          NOT NULL,
    parent_id   BIGINT        REFERENCES programming_concepts (id) ON DELETE RESTRICT,
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT programming_concepts_code_format CHECK (code ~ '^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$'),
    CONSTRAINT programming_concepts_slug_format CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT programming_concepts_category_format CHECK (category ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    CONSTRAINT programming_concepts_code_ends_with_slug CHECK (right(code, length(slug) + 1) = '.' || slug),
    CONSTRAINT programming_concepts_name_not_blank CHECK (name ~ '\S'),
    CONSTRAINT programming_concepts_description_not_blank CHECK (description ~ '\S'),
    CONSTRAINT programming_concepts_no_self_parent CHECK (parent_id IS NULL OR parent_id <> id),
    CONSTRAINT programming_concepts_code_key UNIQUE (code),
    CONSTRAINT programming_concepts_level_slug_key UNIQUE (level, slug)
);

CREATE INDEX programming_concepts_parent_id_idx ON programming_concepts (parent_id);
CREATE INDEX programming_concepts_category_level_idx ON programming_concepts (category, level);

CREATE TRIGGER programming_concepts_set_updated_at
    BEFORE UPDATE ON programming_concepts
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

```sql
DROP TABLE IF EXISTS programming_concepts;
DROP TYPE IF EXISTS concept_level;
```

### 000005

```sql
CREATE TABLE concept_prerequisites (
    concept_id              BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    prerequisite_concept_id BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    PRIMARY KEY (concept_id, prerequisite_concept_id),
    CONSTRAINT concept_prerequisites_no_self CHECK (concept_id <> prerequisite_concept_id)
);

CREATE INDEX concept_prerequisites_prerequisite_idx ON concept_prerequisites (prerequisite_concept_id);

CREATE TABLE concept_related_concepts (
    concept_id         BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    related_concept_id BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    PRIMARY KEY (concept_id, related_concept_id),
    CONSTRAINT concept_related_concepts_no_self CHECK (concept_id <> related_concept_id)
);

CREATE INDEX concept_related_concepts_related_idx ON concept_related_concepts (related_concept_id);

CREATE TABLE concept_learning_objectives (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    concept_id BIGINT  NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    objective  TEXT    NOT NULL,
    position   INTEGER NOT NULL,
    CONSTRAINT concept_learning_objectives_objective_not_blank CHECK (objective ~ '\S'),
    CONSTRAINT concept_learning_objectives_position_non_negative CHECK (position >= 0),
    CONSTRAINT concept_learning_objectives_concept_position_key
        UNIQUE (concept_id, position) DEFERRABLE INITIALLY DEFERRED
);
```

```sql
DROP TABLE IF EXISTS concept_learning_objectives;
DROP TABLE IF EXISTS concept_related_concepts;
DROP TABLE IF EXISTS concept_prerequisites;
```

### 000006

```sql
CREATE TABLE tags (
    id   BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    CONSTRAINT tags_name_key UNIQUE (name),
    CONSTRAINT tags_name_format CHECK (name ~ '^[a-z0-9]+(-[a-z0-9]+)*$')
);

CREATE TABLE concept_tags (
    concept_id BIGINT NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    tag_id     BIGINT NOT NULL REFERENCES tags (id) ON DELETE RESTRICT,
    PRIMARY KEY (concept_id, tag_id)
);

CREATE INDEX concept_tags_tag_id_idx ON concept_tags (tag_id);
```

```sql
DROP TABLE IF EXISTS concept_tags;
DROP TABLE IF EXISTS tags;
```

### 000007

```sql
CREATE TYPE similarity_relationship AS ENUM ('equivalent', 'similar', 'partial', 'different', 'none');
CREATE TYPE learning_action AS ENUM ('ignore', 'adapt', 'adapt_and_fill_gaps', 'review', 'new');

CREATE TABLE skill_similarity_mappings (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    skill_id           BIGINT        NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    source             TEXT          NOT NULL,
    target             TEXT          NOT NULL,
    scores_purpose     NUMERIC(4, 3) NOT NULL,
    scores_syntax      NUMERIC(4, 3) NOT NULL,
    scores_semantics   NUMERIC(4, 3) NOT NULL,
    scores_behaviour   NUMERIC(4, 3) NOT NULL,
    scores_memory      NUMERIC(4, 3) NOT NULL,
    scores_type_system NUMERIC(4, 3) NOT NULL,
    scores_runtime     NUMERIC(4, 3) NOT NULL,
    overall_similarity NUMERIC(4, 3) NOT NULL,
    relationship       similarity_relationship NOT NULL,
    learning_action    learning_action         NOT NULL,
    created_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT skill_similarity_mappings_source_format CHECK (source ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    CONSTRAINT skill_similarity_mappings_target_format CHECK (target ~ '^[a-z0-9+#_-]+\.[a-z0-9._-]+$'),
    CONSTRAINT skill_similarity_mappings_source_ne_target CHECK (source <> target),
    CONSTRAINT skill_similarity_mappings_scores_purpose_range CHECK (scores_purpose BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_syntax_range CHECK (scores_syntax BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_semantics_range CHECK (scores_semantics BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_behaviour_range CHECK (scores_behaviour BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_memory_range CHECK (scores_memory BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_type_system_range CHECK (scores_type_system BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_scores_runtime_range CHECK (scores_runtime BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_overall_range CHECK (overall_similarity BETWEEN 0 AND 1),
    CONSTRAINT skill_similarity_mappings_skill_source_target_key UNIQUE (skill_id, source, target)
);

CREATE INDEX skill_similarity_mappings_source_target_idx ON skill_similarity_mappings (source, target);
CREATE INDEX skill_similarity_mappings_target_idx ON skill_similarity_mappings (target);

CREATE TRIGGER skill_similarity_mappings_set_updated_at
    BEFORE UPDATE ON skill_similarity_mappings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

```sql
DROP TABLE IF EXISTS skill_similarity_mappings;
DROP TYPE IF EXISTS learning_action;
DROP TYPE IF EXISTS similarity_relationship;
```

## 5. Rollback strategy

- `make migrate-down` reverts one version. To revert everything added here run it four times (000007, 000006, 000005, 000004). Reverse order is required: the mappings, tags and relation tables reference `programming_concepts`.
- Every down file uses `DROP ... IF EXISTS`, so a partly applied state can be reverted.
- Down drops the tables with their data. Rollback is lossless only for the schema. Take a `pg_dump` of the six tables before reverting in any environment holding imported data.
- Down migrations drop the three new enums after the tables that use them. They never drop `set_updated_at()`, which belongs to 000001.
- After four downs the database equals version 3 (verified in A1).

## 6. Index and constraint strategy

| Access pattern | Served by |
|---|---|
| Concept by numeric ID | primary key |
| Concept by code | `programming_concepts_code_key` |
| Children of a concept | `programming_concepts_parent_id_idx` |
| Concepts by category and level, paginated | `programming_concepts_category_level_idx`, then `ORDER BY id` |
| Concept by level and slug | `programming_concepts_level_slug_key` |
| Prerequisites of a concept | primary key of `concept_prerequisites` (leading `concept_id`) |
| Concepts that depend on X | `concept_prerequisites_prerequisite_idx` |
| Related concepts | primary key of `concept_related_concepts` |
| Objectives in order | `concept_learning_objectives_concept_position_key` (leading `concept_id`, then `position`) |
| Tags of a concept | primary key of `concept_tags` |
| Concepts with a tag | `concept_tags_tag_id_idx`, `tags_name_key` |
| Mappings for a skill | `skill_similarity_mappings_skill_source_target_key` (leading `skill_id`). By code: `programming_concepts_code_key`, then the same key |
| Mappings from a source, or between source and target | `skill_similarity_mappings_source_target_idx` |
| Mappings to a target | `skill_similarity_mappings_target_idx` |
| Filter by relationship or minimum similarity | scans the `skill_id` prefix when `skill_id` is given. With no `skill_id` it scans the table (about 39k rows). No extra index until measured. |

Postgres does not index foreign key columns automatically. Every referencing column that is queried has an index or is the leading column of a key above. `skill_similarity_mappings.skill_id` needs no separate index because the unique key leads with it.

## 7. SQL and sqlc

### 7.1 Files, by kind

| Kind | Path | Written by |
|---|---|---|
| Migrations (handwritten) | `apps/server/migrations/000004_*` to `000007_*` | developer, created with `make migrate-create` |
| Query files (handwritten) | `apps/server/features/concepts/queries/*.sql` | developer |
| sqlc config (handwritten) | `apps/server/sqlc.yaml` | developer |
| Generated Go | `apps/server/features/concepts/db/{db.go,models.go,*.sql.go}` and the regenerated `features/skills/db/models.go` | `make sqlc` only |
| Application Go (handwritten) | `features/concepts/concepts.go`, `repositories/`, `internal/testdb/` and tests | developer |

```text
apps/server/
├── migrations/                      000004 .. 000007 (handwritten)
├── sqlc.yaml                        second sql entry added (handwritten)
└── features/concepts/
    ├── concepts.go                  NewRepository(db.DBTX)
    ├── queries/                     handwritten SQL
    │   ├── programming_concepts.sql
    │   ├── concept_prerequisites.sql
    │   ├── concept_learning_objectives.sql
    │   ├── concept_related_concepts.sql
    │   ├── concept_tags.sql
    │   └── skill_similarity_mappings.sql
    ├── db/                          GENERATED: db.go, models.go, <query file>.sql.go
    ├── repositories/                handwritten wrapper, maps db rows to domain types
    └── internal/testdb/             handwritten test helper
```

This follows the existing feature layout, not the illustrative `internal/db` tree in the brief, because the project already generates into `features/<name>/db`.

### 7.2 sqlc configuration

Full file after the change. The first entry is unchanged. The second entry is new.

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "migrations"
    queries: "features/skills/queries"
    gen:
      go:
        package: "db"
        out: "features/skills/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        overrides:
          - db_type: "timestamptz"
            go_type: "time.Time"
  - engine: "postgresql"
    schema: "migrations"
    queries: "features/concepts/queries"
    gen:
      go:
        package: "db"
        out: "features/concepts/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        overrides:
          - db_type: "timestamptz"
            go_type: "time.Time"
          - db_type: "pg_catalog.numeric"
            go_type: "float64"
          - db_type: "pg_catalog.numeric"
            nullable: true
            go_type:
              type: "float64"
              pointer: true
```

Notes:
- The second entry adds two overrides. Non-null `numeric` becomes `float64`, nullable `numeric` becomes `*float64` (used by the optional `min_overall` filter parameter). Without the second override sqlc emits `pgtype.Numeric` for that parameter.
- Both entries read the whole `migrations` directory. sqlc skips `*.down.sql` files for golang-migrate naming. Because `models.go` is generated from the whole schema, regenerating `features/skills/db/models.go` will add the new tables and enums to it. This is generated output and is committed. `skills.sql.go` does not change. Verified on a scratch copy: `go build ./...` passes with the regenerated skills package.
- The existing override `timestamptz` to `time.Time` stays, so timestamps are `time.Time` as in `skills`.

### 7.3 Query files

Operations covered, mapped to the brief:

| Brief | Query |
|---|---|
| Create, get (by ID, by code), list by category and level, list with pagination, update, delete | `CreateConcept`, `GetConcept`, `GetConceptByCode`, `ListConceptsByCategoryAndLevel`, `ListConcepts`, `UpdateConcept`, `DeleteConcept` |
| Children, hierarchy | `ListChildConcepts`, `GetConceptHierarchy` (recursive CTE) |
| Full concept in one round trip | `GetConceptDetailByCode` |
| Prerequisites add, remove, list | `AddConceptPrerequisite`, `RemoveConceptPrerequisite`, `ListConceptPrerequisites` (plus `ListConceptDependents`, the reverse) |
| Objectives add, update, delete, list ordered | `AddConceptLearningObjective`, `AddConceptLearningObjectives`, `UpdateConceptLearningObjective`, `DeleteConceptLearningObjective`, `DeleteConceptLearningObjectives`, `ListConceptLearningObjectives` |
| Related add, remove, list | `AddRelatedConcept`, `RemoveRelatedConcept`, `ListRelatedConcepts` |
| Tags create or get, associate, remove, list | `UpsertTag`, `AddTagToConcept`, `AddTagsToConceptByName`, `RemoveTagFromConcept`, `ListConceptTags` (plus `ListConceptsByTag`) |
| Mappings | `CreateSimilarityMapping`, `GetSimilarityMapping`, `ListSimilarityMappingsBySkill`, `...BySource`, `...ByTarget`, `...BySkillCode`, `...Between`, `FilterSimilarityMappings`, `UpdateSimilarityMapping`, `DeleteSimilarityMapping` |

Behaviour notes the implementer must keep:
- `UpdateConcept` replaces `name`, `description`, `level`, `category` and `parent_id`. It does not change `id`, `code` or `slug`, because the catalogue says IDs are stable. Parameters use numeric IDs. Callers resolve a code to an ID with `GetConceptByCode`.
- `GetConceptDetailByCode` takes the code and returns the related and prerequisite concepts as codes (joined in), so a caller never handles numeric IDs for the catalogue shape.
- `AddConceptLearningObjectives` writes a whole list starting at position 0. Call `DeleteConceptLearningObjectives` first in the same transaction to replace a list. `AddConceptLearningObjective` appends at `max(position) + 1`.
- `AddRelatedConcept` and `RemoveRelatedConcept` handle both directions, so callers pass the pair once.
- `AddTagsToConceptByName` creates missing tags and links them in one statement. The no-op `DO UPDATE SET name = EXCLUDED.name` in `UpsertTag` exists so `RETURNING` yields the row for an existing tag.
- `FilterSimilarityMappings` treats a NULL parameter as "no filter".
- `GetConceptHierarchy` takes a numeric root ID, stops at `max_depth` and refuses to revisit an ID already on the path. Rows include `code`.
- Deleting a concept that has children returns a foreign key violation (SQLSTATE 23503). The repository maps it to a sentinel error, as `skills` does with `ErrHasChildren`.

#### `programming_concepts.sql`
```sql
-- name: CreateConcept :one
INSERT INTO programming_concepts (code, name, slug, description, level, category, parent_id)
VALUES (@code, @name, @slug, @description, @level, @category, sqlc.narg('parent_id'))
RETURNING *;

-- name: GetConcept :one
SELECT * FROM programming_concepts WHERE id = @id;

-- name: GetConceptByCode :one
SELECT * FROM programming_concepts WHERE code = @code;

-- name: ListConcepts :many
SELECT * FROM programming_concepts
ORDER BY id
LIMIT @page_size OFFSET @page_offset;

-- name: ListConceptsByCategoryAndLevel :many
SELECT * FROM programming_concepts
WHERE category = @category AND level = @level
ORDER BY id
LIMIT @page_size OFFSET @page_offset;

-- name: UpdateConcept :one
UPDATE programming_concepts
SET name        = @name,
    description = @description,
    level       = @level,
    category    = @category,
    parent_id   = sqlc.narg('parent_id')
WHERE id = @id
RETURNING *;

-- name: DeleteConcept :execrows
DELETE FROM programming_concepts WHERE id = @id;

-- name: ListChildConcepts :many
SELECT * FROM programming_concepts
WHERE parent_id = @parent_id::bigint
ORDER BY id;

-- name: GetConceptHierarchy :many
WITH RECURSIVE tree AS (
    SELECT c.id, c.code, c.name, c.parent_id, 0::int AS depth, ARRAY[c.id]::bigint[] AS path
    FROM programming_concepts c
    WHERE c.id = @root_id
    UNION ALL
    SELECT c.id, c.code, c.name, c.parent_id, t.depth + 1, t.path || c.id
    FROM programming_concepts c
    JOIN tree t ON c.parent_id = t.id
    WHERE t.depth < @max_depth::int AND NOT c.id = ANY (t.path)
)
SELECT id, code, name, parent_id, depth, path FROM tree ORDER BY path;

-- name: GetConceptDetailByCode :one
SELECT
    c.id, c.code, c.name, c.slug, c.description, c.level, c.category,
    parent.code AS parent_code,
    COALESCE((SELECT array_agg(pc.code ORDER BY pc.code)
              FROM concept_prerequisites p
              JOIN programming_concepts pc ON pc.id = p.prerequisite_concept_id
              WHERE p.concept_id = c.id), '{}')::text[] AS prerequisites,
    COALESCE((SELECT array_agg(o.objective ORDER BY o.position)
              FROM concept_learning_objectives o WHERE o.concept_id = c.id), '{}')::text[] AS learning_objectives,
    COALESCE((SELECT array_agg(s.code ORDER BY s.code)
              FROM programming_concepts s WHERE s.parent_id = c.id), '{}')::text[] AS sub_concepts,
    COALESCE((SELECT array_agg(rc.code ORDER BY rc.code)
              FROM concept_related_concepts r
              JOIN programming_concepts rc ON rc.id = r.related_concept_id
              WHERE r.concept_id = c.id), '{}')::text[] AS related_concepts,
    COALESCE((SELECT array_agg(t.name ORDER BY t.name)
              FROM concept_tags ct JOIN tags t ON t.id = ct.tag_id WHERE ct.concept_id = c.id), '{}')::text[] AS tags
FROM programming_concepts c
LEFT JOIN programming_concepts parent ON parent.id = c.parent_id
WHERE c.code = @code;
```

#### `concept_prerequisites.sql`
```sql
-- name: AddConceptPrerequisite :exec
INSERT INTO concept_prerequisites (concept_id, prerequisite_concept_id)
VALUES (@concept_id, @prerequisite_concept_id)
ON CONFLICT DO NOTHING;

-- name: RemoveConceptPrerequisite :execrows
DELETE FROM concept_prerequisites
WHERE concept_id = @concept_id AND prerequisite_concept_id = @prerequisite_concept_id;

-- name: ListConceptPrerequisites :many
SELECT c.*
FROM concept_prerequisites p
JOIN programming_concepts c ON c.id = p.prerequisite_concept_id
WHERE p.concept_id = @concept_id
ORDER BY c.id;

-- name: ListConceptDependents :many
SELECT c.*
FROM concept_prerequisites p
JOIN programming_concepts c ON c.id = p.concept_id
WHERE p.prerequisite_concept_id = @prerequisite_concept_id
ORDER BY c.id;
```

#### `concept_learning_objectives.sql`
```sql
-- name: AddConceptLearningObjective :one
INSERT INTO concept_learning_objectives (concept_id, objective, position)
VALUES (
    @concept_id,
    @objective,
    (SELECT COALESCE(MAX(position) + 1, 0) FROM concept_learning_objectives WHERE concept_id = @concept_id)
)
RETURNING *;

-- name: AddConceptLearningObjectives :exec
INSERT INTO concept_learning_objectives (concept_id, objective, position)
SELECT @concept_id::bigint, o.objective, (o.ordinality - 1)::int
FROM unnest(@objectives::text[]) WITH ORDINALITY AS o(objective, ordinality);

-- name: UpdateConceptLearningObjective :one
UPDATE concept_learning_objectives
SET objective = @objective, position = @position
WHERE id = @id
RETURNING *;

-- name: DeleteConceptLearningObjective :execrows
DELETE FROM concept_learning_objectives WHERE id = @id;

-- name: DeleteConceptLearningObjectives :execrows
DELETE FROM concept_learning_objectives WHERE concept_id = @concept_id;

-- name: ListConceptLearningObjectives :many
SELECT * FROM concept_learning_objectives
WHERE concept_id = @concept_id
ORDER BY position;
```

#### `concept_related_concepts.sql`
```sql
-- name: AddRelatedConcept :exec
INSERT INTO concept_related_concepts (concept_id, related_concept_id)
SELECT v.a, v.b
FROM (VALUES (@concept_id::bigint, @related_concept_id::bigint),
             (@related_concept_id::bigint, @concept_id::bigint)) AS v(a, b)
ON CONFLICT DO NOTHING;

-- name: RemoveRelatedConcept :execrows
DELETE FROM concept_related_concepts
WHERE (concept_id = @concept_id AND related_concept_id = @related_concept_id)
   OR (concept_id = @related_concept_id AND related_concept_id = @concept_id);

-- name: ListRelatedConcepts :many
SELECT c.*
FROM concept_related_concepts r
JOIN programming_concepts c ON c.id = r.related_concept_id
WHERE r.concept_id = @concept_id
ORDER BY c.id;
```

#### `concept_tags.sql`
```sql
-- name: UpsertTag :one
INSERT INTO tags (name) VALUES (@name)
ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
RETURNING *;

-- name: AddTagToConcept :exec
INSERT INTO concept_tags (concept_id, tag_id)
VALUES (@concept_id, @tag_id)
ON CONFLICT DO NOTHING;

-- name: AddTagsToConceptByName :exec
WITH upserted AS (
    INSERT INTO tags (name)
    SELECT DISTINCT n FROM unnest(@names::text[]) AS n
    ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
    RETURNING id
)
INSERT INTO concept_tags (concept_id, tag_id)
SELECT @concept_id::bigint, id FROM upserted
ON CONFLICT DO NOTHING;

-- name: RemoveTagFromConcept :execrows
DELETE FROM concept_tags WHERE concept_id = @concept_id AND tag_id = @tag_id;

-- name: ListConceptTags :many
SELECT t.*
FROM concept_tags ct
JOIN tags t ON t.id = ct.tag_id
WHERE ct.concept_id = @concept_id
ORDER BY t.name;

-- name: ListConceptsByTag :many
SELECT c.*
FROM tags t
JOIN concept_tags ct ON ct.tag_id = t.id
JOIN programming_concepts c ON c.id = ct.concept_id
WHERE t.name = @name
ORDER BY c.id;
```

#### `skill_similarity_mappings.sql`
```sql
-- name: CreateSimilarityMapping :one
INSERT INTO skill_similarity_mappings (
    skill_id, source, target,
    scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
    scores_memory, scores_type_system, scores_runtime,
    overall_similarity, relationship, learning_action
) VALUES (
    @skill_id, @source, @target,
    @scores_purpose, @scores_syntax, @scores_semantics, @scores_behaviour,
    @scores_memory, @scores_type_system, @scores_runtime,
    @overall_similarity, @relationship, @learning_action
)
RETURNING *;

-- name: GetSimilarityMapping :one
SELECT * FROM skill_similarity_mappings WHERE id = @id;

-- name: ListSimilarityMappingsBySkill :many
SELECT * FROM skill_similarity_mappings
WHERE skill_id = @skill_id
ORDER BY source, target;

-- name: ListSimilarityMappingsBySkillCode :many
SELECT m.*
FROM programming_concepts c
JOIN skill_similarity_mappings m ON m.skill_id = c.id
WHERE c.code = @code
ORDER BY m.source, m.target;

-- name: ListSimilarityMappingsBySource :many
SELECT * FROM skill_similarity_mappings
WHERE source = @source
ORDER BY skill_id, target;

-- name: ListSimilarityMappingsByTarget :many
SELECT * FROM skill_similarity_mappings
WHERE target = @target
ORDER BY skill_id, source;

-- name: ListSimilarityMappingsBetween :many
SELECT * FROM skill_similarity_mappings
WHERE source = @source AND target = @target
ORDER BY skill_id;

-- name: FilterSimilarityMappings :many
SELECT * FROM skill_similarity_mappings
WHERE (sqlc.narg('skill_id')::bigint IS NULL OR skill_id = sqlc.narg('skill_id'))
  AND (sqlc.narg('relationship')::similarity_relationship IS NULL OR relationship = sqlc.narg('relationship'))
  AND (sqlc.narg('min_overall')::numeric IS NULL OR overall_similarity >= sqlc.narg('min_overall'))
ORDER BY overall_similarity DESC, id
LIMIT @page_size OFFSET @page_offset;

-- name: UpdateSimilarityMapping :one
UPDATE skill_similarity_mappings
SET scores_purpose     = @scores_purpose,
    scores_syntax      = @scores_syntax,
    scores_semantics   = @scores_semantics,
    scores_behaviour   = @scores_behaviour,
    scores_memory      = @scores_memory,
    scores_type_system = @scores_type_system,
    scores_runtime     = @scores_runtime,
    overall_similarity = @overall_similarity,
    relationship       = @relationship,
    learning_action    = @learning_action
WHERE id = @id
RETURNING *;

-- name: DeleteSimilarityMapping :execrows
DELETE FROM skill_similarity_mappings WHERE id = @id;
```

## 8. Expected generated Go code

Produced by running sqlc v1.31.1 on a scratch copy of the project with the migrations and queries above. The implementer regenerates it with `make sqlc`. Do not paste it by hand.

### 8.1 Type mapping

| SQL | Go |
|---|---|
| `TEXT NOT NULL` (`code`, names, slugs, source, target) | `string` |
| `BIGINT` identity and `BIGINT NOT NULL` foreign keys | `int64` |
| `BIGINT` nullable (`parent_id`) | `pgtype.Int8` |
| `TEXT` nullable (`parent_code` in the detail row, from a LEFT JOIN) | `pgtype.Text` |
| `INTEGER` | `int32` |
| `NUMERIC(4,3) NOT NULL` | `float64` |
| optional `numeric` query parameter | `*float64` |
| `TIMESTAMPTZ NOT NULL` | `time.Time` |
| `concept_level`, `similarity_relationship`, `learning_action` | named string types with constants and `Null...` wrappers |
| `text[]` aggregate | `[]string` |

### 8.2 `features/concepts/db/models.go` (new types only)

```go
type ProgrammingConcept struct {
	ID          int64        `json:"id"`
	Code        string       `json:"code"`
	Name        string       `json:"name"`
	Slug        string       `json:"slug"`
	Description string       `json:"description"`
	Level       ConceptLevel `json:"level"`
	Category    string       `json:"category"`
	ParentID    pgtype.Int8  `json:"parent_id"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type ConceptPrerequisite struct {
	ConceptID             int64 `json:"concept_id"`
	PrerequisiteConceptID int64 `json:"prerequisite_concept_id"`
}

type ConceptRelatedConcept struct {
	ConceptID        int64 `json:"concept_id"`
	RelatedConceptID int64 `json:"related_concept_id"`
}

type ConceptLearningObjective struct {
	ID        int64  `json:"id"`
	ConceptID int64  `json:"concept_id"`
	Objective string `json:"objective"`
	Position  int32  `json:"position"`
}

type Tag struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type ConceptTag struct {
	ConceptID int64 `json:"concept_id"`
	TagID     int64 `json:"tag_id"`
}

type SkillSimilarityMapping struct {
	ID                int64                  `json:"id"`
	SkillID           int64                  `json:"skill_id"`
	Source            string                 `json:"source"`
	Target            string                 `json:"target"`
	ScoresPurpose     float64                `json:"scores_purpose"`
	ScoresSyntax      float64                `json:"scores_syntax"`
	ScoresSemantics   float64                `json:"scores_semantics"`
	ScoresBehaviour   float64                `json:"scores_behaviour"`
	ScoresMemory      float64                `json:"scores_memory"`
	ScoresTypeSystem  float64                `json:"scores_type_system"`
	ScoresRuntime     float64                `json:"scores_runtime"`
	OverallSimilarity float64                `json:"overall_similarity"`
	Relationship      SimilarityRelationship `json:"relationship"`
	LearningAction    LearningAction         `json:"learning_action"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
}
```

Enum constants (each type also gets `Scan` and a `Null<Type>` wrapper):

```go
type ConceptLevel string

const (
	ConceptLevelBasic        ConceptLevel = "basic"
	ConceptLevelIntermediate ConceptLevel = "intermediate"
	ConceptLevelAdvanced     ConceptLevel = "advanced"
)

type SimilarityRelationship string

const (
	SimilarityRelationshipEquivalent SimilarityRelationship = "equivalent"
	SimilarityRelationshipSimilar    SimilarityRelationship = "similar"
	SimilarityRelationshipPartial    SimilarityRelationship = "partial"
	SimilarityRelationshipDifferent  SimilarityRelationship = "different"
	SimilarityRelationshipNone       SimilarityRelationship = "none"
)

type LearningAction string

const (
	LearningActionIgnore           LearningAction = "ignore"
	LearningActionAdapt            LearningAction = "adapt"
	LearningActionAdaptAndFillGaps LearningAction = "adapt_and_fill_gaps"
	LearningActionReview           LearningAction = "review"
	LearningActionNew              LearningAction = "new"
)
```

`models.go` also contains `Skill` and `SkillType`, because sqlc generates models for the whole schema.

### 8.3 Query row types

```go
type GetConceptDetailByCodeRow struct {
	ID                 int64        `json:"id"`
	Code               string       `json:"code"`
	Name               string       `json:"name"`
	Slug               string       `json:"slug"`
	Description        string       `json:"description"`
	Level              ConceptLevel `json:"level"`
	Category           string       `json:"category"`
	ParentCode         pgtype.Text  `json:"parent_code"`
	Prerequisites      []string     `json:"prerequisites"`
	LearningObjectives []string     `json:"learning_objectives"`
	SubConcepts        []string     `json:"sub_concepts"`
	RelatedConcepts    []string     `json:"related_concepts"`
	Tags               []string     `json:"tags"`
}
```

```go
type GetConceptHierarchyRow struct {
	ID       int64       `json:"id"`
	Code     string      `json:"code"`
	Name     string      `json:"name"`
	ParentID pgtype.Int8 `json:"parent_id"`
	Depth    int32       `json:"depth"`
	Path     []int64     `json:"path"`
}
```

```go
type FilterSimilarityMappingsParams struct {
	SkillID      pgtype.Int8                `json:"skill_id"`
	Relationship NullSimilarityRelationship `json:"relationship"`
	MinOverall   *float64                   `json:"min_overall"`
	PageOffset   int32                      `json:"page_offset"`
	PageSize     int32                      `json:"page_size"`
}
```

### 8.4 Generated methods on `*Queries`

```go
// concept_learning_objectives.sql.go
AddConceptLearningObjective(ctx context.Context, arg AddConceptLearningObjectiveParams) (ConceptLearningObjective, error)
AddConceptLearningObjectives(ctx context.Context, arg AddConceptLearningObjectivesParams) error
DeleteConceptLearningObjective(ctx context.Context, id int64) (int64, error)
DeleteConceptLearningObjectives(ctx context.Context, conceptID int64) (int64, error)
ListConceptLearningObjectives(ctx context.Context, conceptID int64) ([]ConceptLearningObjective, error)
UpdateConceptLearningObjective(ctx context.Context, arg UpdateConceptLearningObjectiveParams) (ConceptLearningObjective, error)
// concept_prerequisites.sql.go
AddConceptPrerequisite(ctx context.Context, arg AddConceptPrerequisiteParams) error
ListConceptDependents(ctx context.Context, prerequisiteConceptID int64) ([]ProgrammingConcept, error)
ListConceptPrerequisites(ctx context.Context, conceptID int64) ([]ProgrammingConcept, error)
RemoveConceptPrerequisite(ctx context.Context, arg RemoveConceptPrerequisiteParams) (int64, error)
// concept_related_concepts.sql.go
AddRelatedConcept(ctx context.Context, arg AddRelatedConceptParams) error
ListRelatedConcepts(ctx context.Context, conceptID int64) ([]ProgrammingConcept, error)
RemoveRelatedConcept(ctx context.Context, arg RemoveRelatedConceptParams) (int64, error)
// concept_tags.sql.go
AddTagToConcept(ctx context.Context, arg AddTagToConceptParams) error
AddTagsToConceptByName(ctx context.Context, arg AddTagsToConceptByNameParams) error
ListConceptTags(ctx context.Context, conceptID int64) ([]Tag, error)
ListConceptsByTag(ctx context.Context, name string) ([]ProgrammingConcept, error)
RemoveTagFromConcept(ctx context.Context, arg RemoveTagFromConceptParams) (int64, error)
UpsertTag(ctx context.Context, name string) (Tag, error)
// programming_concepts.sql.go
CreateConcept(ctx context.Context, arg CreateConceptParams) (ProgrammingConcept, error)
DeleteConcept(ctx context.Context, id int64) (int64, error)
GetConcept(ctx context.Context, id int64) (ProgrammingConcept, error)
GetConceptByCode(ctx context.Context, code string) (ProgrammingConcept, error)
GetConceptDetailByCode(ctx context.Context, code string) (GetConceptDetailByCodeRow, error)
GetConceptHierarchy(ctx context.Context, arg GetConceptHierarchyParams) ([]GetConceptHierarchyRow, error)
ListChildConcepts(ctx context.Context, parentID int64) ([]ProgrammingConcept, error)
ListConcepts(ctx context.Context, arg ListConceptsParams) ([]ProgrammingConcept, error)
ListConceptsByCategoryAndLevel(ctx context.Context, arg ListConceptsByCategoryAndLevelParams) ([]ProgrammingConcept, error)
UpdateConcept(ctx context.Context, arg UpdateConceptParams) (ProgrammingConcept, error)
// skill_similarity_mappings.sql.go
CreateSimilarityMapping(ctx context.Context, arg CreateSimilarityMappingParams) (SkillSimilarityMapping, error)
DeleteSimilarityMapping(ctx context.Context, id int64) (int64, error)
FilterSimilarityMappings(ctx context.Context, arg FilterSimilarityMappingsParams) ([]SkillSimilarityMapping, error)
GetSimilarityMapping(ctx context.Context, id int64) (SkillSimilarityMapping, error)
ListSimilarityMappingsBetween(ctx context.Context, arg ListSimilarityMappingsBetweenParams) ([]SkillSimilarityMapping, error)
ListSimilarityMappingsBySkill(ctx context.Context, skillID int64) ([]SkillSimilarityMapping, error)
ListSimilarityMappingsBySkillCode(ctx context.Context, code string) ([]SkillSimilarityMapping, error)
ListSimilarityMappingsBySource(ctx context.Context, source string) ([]SkillSimilarityMapping, error)
ListSimilarityMappingsByTarget(ctx context.Context, target string) ([]SkillSimilarityMapping, error)
UpdateSimilarityMapping(ctx context.Context, arg UpdateSimilarityMappingParams) (SkillSimilarityMapping, error)
```

Every file starts with `// Code generated by sqlc. DO NOT EDIT.`. `db.go` defines `DBTX`, `New(DBTX)` and `WithTx`, so a `*pgxpool.Pool`, `pgx.Conn` or `pgx.Tx` all work, as in `features/skills/db`.

## 9. Impact on existing code

Two edits to handwritten files are unavoidable. Both were reproduced on the scratch copy.

1. **`features/skills/internal/testdb/testdb.go`.** It applies every `*.up.sql`, then on reset runs `DROP TABLE IF EXISTS skills; DROP TYPE IF EXISTS skill_type; DROP FUNCTION IF EXISTS set_updated_at();`. After 000004 to 000007 exist, the second and later test runs fail with `cannot drop function set_updated_at() because other objects depend on it`. Fix: extend the reset string to drop, in this order, `skill_similarity_mappings`, `concept_tags`, `tags`, `concept_learning_objectives`, `concept_related_concepts`, `concept_prerequisites`, `programming_concepts`, `skills`, then types `learning_action`, `similarity_relationship`, `concept_level`, `skill_type`, then the function. No other change.
2. **`features/skills/db/models.go`** is regenerated by `make sqlc` and gains the new models. Commit the result. Never edit by hand.

`features/concepts/internal/testdb/testdb.go` is a copy of the skills helper with the same reset string and the package comment adjusted. Duplication is intentional: `internal` packages cannot be shared across features and the dependency rules forbid feature-to-feature imports.

`schema_test.go` in `features/skills` reads migration files by name. Confirm it only reads `000001` to `000003` and still passes.

## 10. Data retrieval and reconstruction

### 10.1 Original JSON shape from normalized tables

`GetConceptDetailByCode` returns the full concept in one round trip using correlated subqueries (one row per concept, so no row multiplication from joining five one-to-many tables). Numeric IDs are translated back to codes inside the query:

```sql
SELECT c.id, c.code, c.name, c.slug, c.description, c.level, c.category,
       parent.code AS parent_code,
       COALESCE((SELECT array_agg(pc.code ORDER BY pc.code)
                 FROM concept_prerequisites p
                 JOIN programming_concepts pc ON pc.id = p.prerequisite_concept_id
                 WHERE p.concept_id = c.id), '{}')::text[] AS prerequisites,
       COALESCE((SELECT array_agg(o.objective ORDER BY o.position)
                 FROM concept_learning_objectives o WHERE o.concept_id = c.id), '{}')::text[] AS learning_objectives,
       ...
FROM programming_concepts c
LEFT JOIN programming_concepts parent ON parent.id = c.parent_id
WHERE c.code = $1;
```

(The full query is in `programming_concepts.sql` above.)

Rules the repository applies when mapping `GetConceptDetailByCodeRow` to the domain struct:
- `id` in the JSON is `code`. `parent_id` in the JSON is `parent_code`, and `Valid == false` becomes JSON `null`. The numeric `id` is kept in an unexported-from-JSON field (`json:"-"`) for follow-up queries.
- The five arrays are never `nil`. COALESCE guarantees empty arrays, so JSON output is `[]`, matching `"sub_concepts": []` in the brief.
- `learning_objectives` keep `position` order. The other arrays are sorted by ID or name. The catalogue does not give meaning to their file order.
- `sub_concepts` come from `parent_id`, so they always agree with the hierarchy. A `sub_concepts` entry is the child's code.

Domain type in `features/concepts/repositories` (handwritten, JSON tags match `data/programming/README.md`):

```go
type Concept struct {
	PK                 int64    `json:"-"`  // programming_concepts.id, never serialised
	ID                 string   `json:"id"` // programming_concepts.code
	Name               string   `json:"name"`
	Slug               string   `json:"slug"`
	Description        string   `json:"description"`
	Level              string   `json:"level"`
	Category           string   `json:"category"`
	ParentID           *string  `json:"parent_id"` // parent's code
	Prerequisites      []string `json:"prerequisites"`
	LearningObjectives []string `json:"learning_objectives"`
	SubConcepts        []string `json:"sub_concepts"`
	RelatedConcepts    []string `json:"related_concepts"`
	Tags               []string `json:"tags"`
}
```

Repository interface (small, `context.Context` first, wrapped errors, sentinel errors matched with `errors.Is`):

```go
type ConceptsRepository interface {
	GetConcept(ctx context.Context, code string) (Concept, error)          // ErrNotFound
	GetHierarchy(ctx context.Context, rootCode string, maxDepth int) ([]HierarchyNode, error)
	ListChildren(ctx context.Context, parentCode string) ([]ConceptSummary, error)
	ListSimilarity(ctx context.Context, f SimilarityFilter) ([]SimilarityMapping, error)
	ReplaceConcept(ctx context.Context, c Concept) error                   // one transaction
}
```

`ReplaceConcept` is the write path an importer will use. It runs in one `pgx.Tx`. Because IDs are generated, it resolves every code to a numeric ID with `GetConceptByCode` first. Rows must therefore be written in two passes: insert all concept rows parent-first (a parent must exist before its child), then add prerequisites and related links once every concept exists. Per concept it deletes and re-adds objectives, prerequisites and tags, and adds related links. It exists so the integration tests can build fixtures through the same code a future importer uses. If the implementer judges this too much for this task, drop it and have tests insert with the generated queries. Keep `GetConcept`, `GetHierarchy`, `ListChildren` and `ListSimilarity`.

### 10.2 Hierarchy

Children: `SELECT * FROM programming_concepts WHERE parent_id = $1 ORDER BY id` (`ListChildConcepts`, numeric parent ID).

Whole subtree, depth-first with a depth and a path:

```sql
WITH RECURSIVE tree AS (
    SELECT c.id, c.code, c.name, c.parent_id, 0::int AS depth, ARRAY[c.id]::bigint[] AS path
    FROM programming_concepts c WHERE c.id = $1
    UNION ALL
    SELECT c.id, c.code, c.name, c.parent_id, t.depth + 1, t.path || c.id
    FROM programming_concepts c JOIN tree t ON c.parent_id = t.id
    WHERE t.depth < $2 AND NOT c.id = ANY (t.path)
)
SELECT id, code, name, parent_id, depth, path FROM tree ORDER BY path;
```

### 10.3 Cross-language mappings with individual score columns

```sql
SELECT skill_id, source, target,
       scores_purpose, scores_syntax, scores_semantics, scores_behaviour,
       scores_memory, scores_type_system, scores_runtime,
       overall_similarity, relationship, learning_action
FROM skill_similarity_mappings
WHERE skill_id = (SELECT id FROM programming_concepts WHERE code = 'prog.fundamentals.functions')
  AND source = 'bash.functions'
ORDER BY overall_similarity DESC;
```

The generated `SkillSimilarityMapping` struct has one `float64` field per score (`ScoresPurpose` ... `ScoresRuntime`). The repository's `SimilarityMapping` domain type groups them into a `Scores` struct with JSON keys `purpose`, `syntax`, `semantics`, `behaviour`, `memory`, `type_system`, `runtime`, so API output has the original shape while storage stays columnar.

Examples of the lookups the schema supports:

| Need | Query |
|---|---|
| All mappings for a skill | `ListSimilarityMappingsBySkill` (numeric ID), `ListSimilarityMappingsBySkillCode` (code, joined in one query) |
| Everything mapped from a source | `ListSimilarityMappingsBySource` |
| Everything mapped to a target | `ListSimilarityMappingsByTarget` |
| A source to a target across skills | `ListSimilarityMappingsBetween` |
| Close matches only | `FilterSimilarityMappings` with `relationship = 'equivalent'` and `min_overall = 0.9` |

## 11. Commands

Run from `apps/server`.

| Step | Command |
|---|---|
| Start Postgres | `make db-up` |
| Create migration files | `make migrate-create name=create_programming_concepts` (repeat per migration) |
| Apply migrations | `make migrate-up` |
| Revert one | `make migrate-down` |
| Generate Go code | `make sqlc` |
| Validate queries against the schema without a database | `sqlc compile` |
| Check generated code is current | `make sqlc && git diff --exit-code -- features/*/db` |
| Compile | `go build ./...` |
| Format and vet | `make lint` |
| Tests (needs `DATABASE_URL` or `TEST_DATABASE_URL`) | `make test` |
| Catalogue unchanged | `make validate-catalogue path=data/programming` |

Point `TEST_DATABASE_URL` at a scratch database. The test helpers drop tables on reset, and they fall back to `DATABASE_URL` (the dev database) when `TEST_DATABASE_URL` is unset. Do not run tests against a database holding data you need.

`sqlc compile` parses every query against the migration schema, so it catches unknown columns and type errors before any database exists. The integration tests then validate runtime behaviour.

## 12. Testing requirements

All DB tests use `internal/testdb.New(t)` and skip without a database URL. Fixtures live under `testdata/`. Tests share one database and must not use `t.Parallel`.

| Test | Covers |
|---|---|
| `TestMigrationsUpDownUp` | Applies ups, then downs 7 to 4 in reverse, asserts only the `skills` objects remain (query `information_schema` and `pg_type`), then applies ups again. |
| `TestConceptConstraints` | Self parent, malformed `code`, `code`/slug mismatch, duplicate `code`, unknown parent, blank name, duplicate `(level, slug)`. Asserts the constraint name from `*pgconn.PgError`. |
| `TestConceptDeleteBehaviour` | RESTRICT with children. CASCADE of links, objectives, tags and mappings for a leaf. |
| `TestConceptCRUD` | Create, get by ID and by code, update (`id`, `code` and slug unchanged, `updated_at` advances), list with pagination, list by category and level, delete. Null and non-null `parent_id` round trip. |
| `TestDuplicateRelationships` | Query-level idempotence and raw-insert unique violations for prerequisites, related, tags, mappings. |
| `TestRelatedConceptsSymmetric` | Both-direction add and remove. |
| `TestObjectiveOrdering` | Order by position, append, replace, swap in a transaction (deferred unique). |
| `TestTagQueries` | Upsert returns the same ID for the same name. `AddTagsToConceptByName` with duplicates in the input. Remove. List by concept and by tag. A tag in use cannot be deleted by raw `DELETE` (RESTRICT). |
| `TestConceptHierarchy` | Children list, subtree order and depth, `max_depth` cut-off. |
| `TestGetConceptDetail` | All five arrays populated, and empty (not nil) when absent. Output JSON equals the original catalogue shape for the fixture, including codes in `prerequisites`, `related_concepts`, `sub_concepts` and `parent_id`, and no numeric IDs. |
| `TestSimilarityMappingQueries` | Create, the four lookups, filter by relationship and minimum, update, delete, uniqueness, `source = target` rejected, all seven scores read back. |
| `TestScoreRangeProp` (`*_prop_test.go`, rapid) | Values in [0,1] (3 decimals) are stored and read back equal. Values outside are rejected, for each of the eight score columns. |
| `TestObjectiveOrderProp` (rapid) | For any list of objectives written with `AddConceptLearningObjectives`, `ListConceptLearningObjectives` returns the same order. |
| `TestCatalogueLoadsIntoSchema` | Reads `data/programming` with the existing `catalogue` package and `comparison.json` files, inserts through the generated queries, and asserts counts (391, 515, 588, 785, 536, 38,853). Skipped when the directory is missing. |
| Generated code check | `go build ./...` and `make sqlc && git diff --exit-code` in the CI steps above. |

Do not commit `testdata/rapid/*.fail` files.

## 13. Risks

| Risk | Mitigation |
|---|---|
| Skills test helper breaks after the new migrations (reproduced). | Section 9, edit 1. Run `make test` twice in a row to confirm cleanup works. |
| `make sqlc` changes `features/skills/db/models.go` (generated). Reviewers may think skills was edited. | State it in the commit message. The diff is additive. |
| A reviewer expects `skill_id` to point at `skills`. Both keys are `BIGINT`, so a wrong ID would still type-check. | AD2 explains it. The foreign key to `programming_concepts` rejects any ID that is not a concept. |
| Numeric IDs are generated per database, so they differ between environments (`GENERATED ALWAYS` also stops an importer from choosing them). Hard-coded IDs or exported numeric IDs would break. | Use `code` in the API, data files, fixtures and logs. Resolve to the numeric ID inside the repository. Tests must not assume specific numeric values. |
| An importer must insert parents before children and links after all concepts exist. | Two-pass load described in design 10.1. `TestCatalogueLoadsIntoSchema` exercises it. |
| 16,332 `target: null` entries are dropped (AD4). A UI that wants to list "no equivalent" must treat a missing row as `none` / `new`. | Document in the repository `ListSimilarity` comment. |
| `comparison-operators` has `comparison.json` but no `concept.json`. An importer inserting its mappings violates the `skill_id` foreign key. | The importer must skip with a warning or the catalogue must be fixed first. Not changed here. |
| Enum values are fixed. A new `relationship` value needs `ALTER TYPE ... ADD VALUE`, which cannot be rolled back in a down migration. | Accepted (AD7). A new value needs its own migration with a documented manual rollback. |
| Longer cycles in `parent_id` or prerequisites are possible through raw SQL (AD10). | Validator in `catalogue` plus the visited-path guard in the hierarchy query. |
| Tests drop tables in whichever database the URL names, and fall back to `DATABASE_URL`. | Use `TEST_DATABASE_URL` with a scratch database. |
| `NUMERIC(4,3)` converted to `float64` can show binary rounding (0.9 may read as 0.9000000000000001 after arithmetic). | Values are read, not computed. Tests compare with a tolerance of 0.0005. |
| Large reads (`ListSimilarityMappingsBySource` can return hundreds of rows). | Acceptable for 39k rows. Use `FilterSimilarityMappings` (paginated) from any API endpoint. |

## 14. Verification already done

On a scratch copy in `/tmp`, with the repository untouched:
- The migrations in section 4 applied, reverted to version 0, applied, reverted four times (leaving only `skills` and `schema_migrations`) and applied again with `migrate` against Postgres.
- `sqlc generate`, `sqlc compile` and `sqlc diff` succeeded, and `go build ./...` passed with the generated code.
- The whole catalogue, loaded parent-first with codes resolved to numeric IDs (391 concepts, 515 prerequisites, 588 related links, 785 objectives, 536 tags, 1,024 tag links, 38,853 mappings) loaded with no constraint violation.
- `GetConceptDetailByCode`, `GetConceptByCode`, `GetConceptHierarchy`, `ListChildConcepts`, `FilterSimilarityMappings`, `ListSimilarityMappingsBySkillCode`, `ListSimilarityMappingsBetween` and `AddRelatedConcept` returned correct results. A bad parent, a `code`/slug mismatch and a score of 1.2 were rejected with the expected constraint errors. The load script resolves codes to numeric IDs with sub-selects, parents first.
- The skills integration tests fail on a second run once the new migrations exist, which motivates section 9.
