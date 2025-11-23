CREATE TABLE IF NOT EXISTS users (
     user_id   VARCHAR(100) PRIMARY KEY,
     username  TEXT NOT NULL,
     team_name TEXT NOT NULL,
     is_active BOOLEAN NOT NULL DEFAULT TRUE,
     CONSTRAINT fk_users_team
         FOREIGN KEY (team_name) REFERENCES teams(team_name)
             ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_users_team_name ON users(team_name);