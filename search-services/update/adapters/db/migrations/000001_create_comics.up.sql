CREATE TABLE IF NOT EXISTS comics (
    id INTEGER PRIMARY KEY,
    url TEXT NOT NULL,
    title TEXT NOT NULL DEFAULT '',
    safe_title TEXT NOT NULL DEFAULT '',
    transcript TEXT NOT NULL DEFAULT '',
    alt TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS words (
    word TEXT NOT NULL,
    comic_id INTEGER NOT NULL REFERENCES comics(id) ON DELETE CASCADE,
    PRIMARY KEY (word, comic_id)
);

CREATE INDEX IF NOT EXISTS idx_words_comic_id ON words(comic_id);

CREATE INDEX IF NOT EXISTS idx_words_word ON words(word);