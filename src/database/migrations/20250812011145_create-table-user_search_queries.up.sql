CREATE TABLE IF NOT EXISTS user_search_queries_1 (
    id              UUID            PRIMARY KEY DEFAULT uuid_generate_v4(),
    name VARCHAR(255) NOT NULL DEFAULT 'search name',
    keyword VARCHAR(255) NOT NULL DEFAULT 'berita',
    languages VARCHAR(255) NOT NULL DEFAULT 'indonesia',
    categories VARCHAR(255) NOT NULL DEFAULT 'hiburan',
    publish_locations VARCHAR(255) NOT NULL DEFAULT '',
    media_ids TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    user_id UUID NOT NULL,
    type_attributes VARCHAR(255) NOT NULL DEFAULT 'search',

    CONSTRAINT fk_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
