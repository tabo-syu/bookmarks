# テスト対象の Rails。gem は本番用イメージのものを使い、コードは手元のものに差し替える。
# 先にリポジトリのルートで docker compose build app を実行しておくこと。
FROM bookmarks-rails-app
USER root
COPY . .
COPY --from=e2e discord.rb config/initializers/discord.rb
COPY --from=e2e credentials.yml /tmp/credentials.yml
RUN bundle check && rm -f config/credentials.yml.enc config/master.key \
  && EDITOR="cp /tmp/credentials.yml" bin/rails credentials:edit > /dev/null \
  && mkdir -p tmp/sockets tmp/pids
