
-- Users
CREATE TABLE  IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    gender TEXT NOT NULL,
    verified INTEGER DEFAULT 1,
    birthday TEXT,
    created_at TEXT,
    avatar_url TEXT DEFAULT '',
    bio TEXT DEFAULT ''
);

-- Anonymous user
INSERT OR IGNORE INTO users (id, name, username, email, password, gender)
VALUES (1, 'Anonymous', 'anonymous', 'anonymous@example.com', '', '');

-- Categories
CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

-- Posts
CREATE TABLE IF NOT EXISTS posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL DEFAULT 1,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    image_url TEXT DEFAULT '',
    likes INTEGER DEFAULT 0,
    dislikes INTEGER DEFAULT 0,
    created_at TEXT DEFAULT (strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours')),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET DEFAULT
);

-- Post <-> Category
CREATE TABLE IF NOT EXISTS post_categories (
    post_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

-- Comments
CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    post_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL DEFAULT 1,
    content TEXT NOT NULL,
    likes INTEGER DEFAULT 0,
    dislikes INTEGER DEFAULT 0,
    created_at TEXT DEFAULT (strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours')),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET DEFAULT
);

-- Votes
CREATE TABLE IF NOT EXISTS votes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    post_id INTEGER DEFAULT 0,
    comment_id INTEGER DEFAULT 0,
    value INTEGER NOT NULL, -- 1 for like, -1 for dislike
    created_at TEXT DEFAULT (strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours')),
    UNIQUE(user_id, post_id, comment_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE
);

-- Notifications
CREATE TABLE IF NOT EXISTS notifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    receiver_id INTEGER NOT NULL,
    sender_name TEXT NOT NULL,
    title TEXT NOT NULL,
    message TEXT NOT NULL,
    post_link TEXT NOT NULL,
    created_at TEXT DEFAULT (strftime('%d-%m-%Y %H:%M:%S', 'now', '+3 hours')),
    is_read BOOLEAN DEFAULT 0,
    FOREIGN KEY (receiver_id) REFERENCES users(id)
);

-- Sessions
CREATE TABLE IF NOT EXISTS sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    current_page TEXT DEFAULT '/home',
    last_page TEXT DEFAULT '/home',
    started_at TIMESTAMP NOT NULL,  
    expires_at TIMESTAMP NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

INSERT OR IGNORE INTO categories (name)
VALUES ('General'), ('Cyberpunk'), ('Action'), ('Shooter'), ('Adventure'), ('RPG'), ('Sport'), ('Other');