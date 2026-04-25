CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT UNIQUE NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS trains (
    train_number TEXT PRIMARY KEY,
    train_name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS reviews (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    train_number TEXT NOT NULL,
    user_id INTEGER,
    ticket_type TEXT NOT NULL, -- 'RESERVED', 'UNRESERVED'
    source_station TEXT NOT NULL,
    destination_station TEXT NOT NULL,
    date_of_journey DATE NOT NULL,
    cleanliness INTEGER CHECK(cleanliness >= 1 AND cleanliness <= 5),
    punctuality INTEGER CHECK(punctuality >= 1 AND punctuality <= 5),
    food_quality INTEGER CHECK(food_quality >= 1 AND food_quality <= 5),
    crowd_density INTEGER CHECK(crowd_density >= 1 AND crowd_density <= 5),
    text_review TEXT,
    pnr_hash TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (train_number) REFERENCES trains(train_number),
    FOREIGN KEY (user_id) REFERENCES users(id)
);
