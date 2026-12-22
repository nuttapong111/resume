CREATE TABLE images (
    id           uuid PRIMARY KEY,
    content_type text        NOT NULL,
    data         bytea       NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE projects (
    id             uuid PRIMARY KEY,
    slug           text        NOT NULL UNIQUE,
    section        text        NOT NULL CHECK (section IN ('company', 'personal')),
    status         text        NOT NULL CHECK (status IN ('draft', 'published')),
    position       integer     NOT NULL,
    title          text        NOT NULL,
    summary        text        NOT NULL DEFAULT '',
    organization   text        NOT NULL DEFAULT '',
    period         text        NOT NULL DEFAULT '',
    role           text        NOT NULL DEFAULT '',
    overview       text        NOT NULL DEFAULT '',
    highlights     jsonb       NOT NULL DEFAULT '[]',
    tags           text[]      NOT NULL DEFAULT '{}',
    client_name    text        NOT NULL DEFAULT '',
    hide_client    boolean     NOT NULL DEFAULT true,
    website_url    text        NOT NULL DEFAULT '',
    github_url     text        NOT NULL DEFAULT '',
    cover_image_id uuid        REFERENCES images (id),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX projects_section_position ON projects (section, position);
CREATE INDEX projects_cover_image ON projects (cover_image_id);

-- One row at most: this site has a single owner.
CREATE TABLE admin (
    only_row      boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    email         text        NOT NULL,
    password_hash text        NOT NULL,
    updated_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token_hash text PRIMARY KEY,
    expires_at timestamptz NOT NULL
);
