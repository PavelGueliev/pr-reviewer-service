CREATE TABLE IF NOT EXISTS pull_requests (
     pull_request_id   VARCHAR(100) PRIMARY KEY,
     pull_request_name TEXT NOT NULL,
     author_id         VARCHAR(100) NOT NULL,
     status            VARCHAR(10) NOT NULL CHECK (status IN ('OPEN', 'MERGED')),
     created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     merged_at         TIMESTAMPTZ,
     CONSTRAINT fk_pr_author
         FOREIGN KEY (author_id) REFERENCES users(user_id)
             ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS idx_pr_author_id ON pull_requests(author_id);
CREATE INDEX IF NOT EXISTS idx_pr_status    ON pull_requests(status);