CREATE TABLE IF NOT EXISTS user_search_results_1 (
    id              UUID            PRIMARY KEY DEFAULT uuid_generate_v4(),
    search_query_id UUID NOT NULL,
    news_id INTERGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_search_query FOREIGN KEY (search_query_id) REFERENCES user_search_queries_1(id) ON DELETE CASCADE,

)