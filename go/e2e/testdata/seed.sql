-- 移行前からあるデータの代わり。パスワードは Ruby の bcrypt（Devise と同じ形式）で作ったダミー。
-- created_at は Rails と同じく UTC で入れる。
SET search_path = public;

INSERT INTO users (name, encrypted_password, created_at, updated_at) VALUES
  ('既存ユーザー', '$2a$12$PBEQ6CyIOGgwpp.y31GFY.rNxgowK4cKSvNO3WGfDjIra7pdsiOjm', '2024-03-01', '2024-03-01');

INSERT INTO tags (name, created_at, updated_at, user_id) VALUES
  ('既存タグ偶数', '2024-03-01', '2024-03-01', 1),
  ('既存タグ奇数', '2024-03-02', '2024-03-02', 1);

-- 1 時間ごとに 30 件。30 件目は 2024-03-31 15:30 UTC（日本時間では 4 月 1 日）
INSERT INTO bookmarks (url, title, description, created_at, updated_at, user_id)
SELECT 'https://example.com/' || i, '既存ブックマーク ' || i, '既存の説明 ' || i, t, t, 1
FROM generate_series(1, 30) i, LATERAL (SELECT timestamp '2024-03-31 15:30' - (30 - i) * interval '1 hour' AS t) x;

INSERT INTO bookmarks_tags SELECT id, CASE WHEN id % 2 = 0 THEN 1 ELSE 2 END FROM bookmarks;

INSERT INTO comments (body, bookmark_id, created_at, updated_at, user_id) VALUES
  ('既存のコメント', 30, '2024-04-01', '2024-04-01', 1);
UPDATE bookmarks SET comments_count = 1 WHERE id = 30;
