CREATE TABLE IF NOT EXISTS users (
    id              SERIAL PRIMARY KEY,
    openid          VARCHAR(128) UNIQUE NOT NULL,
    unionid         VARCHAR(128),
    nickname        VARCHAR(64),
    avatar_url      VARCHAR(512),
    phone           VARCHAR(20),
    role            VARCHAR(20) NOT NULL DEFAULT 'member',
    role_color      VARCHAR(20) NOT NULL DEFAULT '#2196F3',
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at   TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_openid ON users(openid);
CREATE INDEX IF NOT EXISTS idx_users_phone ON users(phone);

CREATE TABLE IF NOT EXISTS notices (
    id              SERIAL PRIMARY KEY,
    title           VARCHAR(200) NOT NULL,
    content         TEXT NOT NULL,
    cover_image     VARCHAR(512),
    author_id       INTEGER REFERENCES users(id),
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    view_count      INTEGER NOT NULL DEFAULT 0,
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at    TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_notices_status ON notices(status);
CREATE INDEX IF NOT EXISTS idx_notices_created ON notices(created_at DESC);

CREATE TABLE IF NOT EXISTS community_posts (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER REFERENCES users(id) NOT NULL,
    content         TEXT NOT NULL,
    images          JSONB,
    likes_count     INTEGER NOT NULL DEFAULT 0,
    comments_count  INTEGER NOT NULL DEFAULT 0,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_posts_user ON community_posts(user_id);
CREATE INDEX IF NOT EXISTS idx_posts_created ON community_posts(created_at DESC);

CREATE TABLE IF NOT EXISTS post_likes (
    id              SERIAL PRIMARY KEY,
    post_id         INTEGER REFERENCES community_posts(id) ON DELETE CASCADE,
    user_id         INTEGER REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(post_id, user_id)
);

CREATE TABLE IF NOT EXISTS post_comments (
    id              SERIAL PRIMARY KEY,
    post_id         INTEGER REFERENCES community_posts(id) ON DELETE CASCADE,
    user_id         INTEGER REFERENCES users(id) NOT NULL,
    parent_id       INTEGER REFERENCES post_comments(id),
    content         TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_comments_post ON post_comments(post_id);

CREATE TABLE IF NOT EXISTS chain_activities (
    id              SERIAL PRIMARY KEY,
    title           VARCHAR(200) NOT NULL,
    type            VARCHAR(50),
    description     TEXT,
    max_count       INTEGER NOT NULL DEFAULT 10,
    current_count   INTEGER NOT NULL DEFAULT 0,
    creator_id      INTEGER REFERENCES users(id),
    end_time        TIMESTAMPTZ,
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_chain_status ON chain_activities(status);

CREATE TABLE IF NOT EXISTS chain_participants (
    id              SERIAL PRIMARY KEY,
    activity_id     INTEGER REFERENCES chain_activities(id) ON DELETE CASCADE,
    user_id         INTEGER REFERENCES users(id),
    name            VARCHAR(64) NOT NULL,
    count           INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(activity_id, user_id)
);

CREATE TABLE IF NOT EXISTS market_items (
    id              SERIAL PRIMARY KEY,
    user_id         INTEGER REFERENCES users(id) NOT NULL,
    title           VARCHAR(200) NOT NULL,
    price           NUMERIC(10,2),
    currency        VARCHAR(8) NOT NULL DEFAULT 'CAD',
    category        VARCHAR(50),
    description     TEXT,
    images          JSONB,
    location        VARCHAR(200),
    contact_phone   VARCHAR(20),
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    view_count      INTEGER NOT NULL DEFAULT 0,
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_market_category ON market_items(category);
CREATE INDEX IF NOT EXISTS idx_market_status ON market_items(status);

CREATE TABLE IF NOT EXISTS market_favorites (
    id              SERIAL PRIMARY KEY,
    item_id         INTEGER REFERENCES market_items(id) ON DELETE CASCADE,
    user_id         INTEGER REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(item_id, user_id)
);

CREATE TABLE IF NOT EXISTS service_providers (
    id              SERIAL PRIMARY KEY,
    name            VARCHAR(100) NOT NULL,
    category        VARCHAR(50) NOT NULL,
    phone           VARCHAR(20),
    address         VARCHAR(200),
    description     TEXT,
    rating          DECIMAL(2,1) NOT NULL DEFAULT 0,
    service_time    VARCHAR(100),
    status          VARCHAR(20) NOT NULL DEFAULT 'active',
    version         INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_providers_category ON service_providers(category);

CREATE TABLE IF NOT EXISTS roles (
    id              SERIAL PRIMARY KEY,
    name            VARCHAR(50) UNIQUE NOT NULL,
    display_name    VARCHAR(50),
    description     TEXT,
    permissions     JSONB,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO roles (name, display_name, description, permissions)
VALUES
('admin', '管理员', '系统管理员，拥有全部权限', '["all"]'),
('president', '会长', '拥有全部权限', '["all"]'),
('committee', '理事', '可发布公告、管理会员', '["publish_notice", "manage_member", "review_content"]'),
('member', '普通会员', '可浏览、参与讨论', '["browse", "discuss"]')
ON CONFLICT (name) DO NOTHING;
