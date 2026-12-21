# frozen_string_literal: true

# 本物の Discord には繋がず、テスト側の偽サーバーに同じ形で送る。
require 'json'
require 'net/http'

Bot = Object.new
def Bot.send_message(channel_id, content)
  uri = URI("#{ENV.fetch('DISCORD_API_BASE')}/channels/#{channel_id}/messages")
  Net::HTTP.post(uri, { content: }.to_json, 'Content-Type' => 'application/json').value
end
