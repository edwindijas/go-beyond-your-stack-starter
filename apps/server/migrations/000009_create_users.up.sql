CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name        VARCHAR(100) NOT NULL,
    last_name         VARCHAR(100) NOT NULL,
    username          VARCHAR(100),
    email             VARCHAR(255) NOT NULL,
    password_hash     TEXT NOT NULL,
    is_active         BOOLEAN NOT NULL DEFAULT true,
    email_verified_at TIMESTAMPTZ,
    last_login_at     TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_first_name_not_blank    CHECK (first_name ~ '\S'),
    CONSTRAINT users_last_name_not_blank     CHECK (last_name ~ '\S'),
    CONSTRAINT users_email_not_blank         CHECK (email ~ '\S'),
    CONSTRAINT users_password_hash_not_blank CHECK (password_hash ~ '\S'),
    CONSTRAINT users_username_not_blank      CHECK (username IS NULL OR username ~ '\S')
);

CREATE UNIQUE INDEX users_email_lower_uidx    ON users (lower(email));
CREATE UNIQUE INDEX users_username_lower_uidx ON users (lower(username)) WHERE username IS NOT NULL;

CREATE TRIGGER users_set_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
