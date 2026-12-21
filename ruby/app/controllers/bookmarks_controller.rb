require 'nokogiri'

class BookmarksController < ApplicationController
  before_action :authenticate_user!, except: %i[index show]

  # Read
  def index
    @bookmarks = Bookmark.order(created_at: :desc).preload(%i[tags comments]).page(params[:page])
  end

  def show
    @bookmark = Bookmark.preload(comments: :user).find(params[:id])
  end

  # Create
  def new
    @bookmark = Bookmark.new
    @bookmark.comments.build
  end

  def create
    @bookmark = current_user.bookmarks.new(bookmark_params)
    @bookmark.comments.each { |comment| comment.user = current_user }
    @bookmark.comments = @bookmark.comments.filter { |comment| !comment.body.empty? }

    begin
      # 投稿者が URL を自由に決められるので、LAN やコンテナ内のアドレスには接続させない
      response = SsrfFilter.get(@bookmark.url)
      response.value # 2xx 以外は例外になる

      doc = Nokogiri::HTML(response.body, nil, 'UTF-8')
      title = doc.title
      desc = doc.css('//meta[name$="description"]/@content').to_s

      @bookmark.title = title
      @bookmark.description = desc.empty? ? title : desc
    rescue StandardError => e
      @bookmark.errors.add(:url, '無効なURL')
      render :new, status: :unprocessable_entity and return
    end

    if @bookmark.save
      message = "新しいブックマークが登録されました！\n#{@bookmark.url}"

      message << "\nコメント : " if @bookmark.comments.size > 0
      @bookmark.comments.each do |comment|
        message << "#{comment.body}\n"
      end

      Bot.send_message(
        Rails.application.credentials.discord.channel_id,
        message
      )

      redirect_to @bookmark
    else
      render :new, status: :unprocessable_entity
    end
  end

  # Update
  def edit
    @bookmark = current_user.bookmarks.find(params[:id])
  end

  def update
    @bookmark = current_user.bookmarks.find(params[:id])

    if @bookmark.update(bookmark_params)
      redirect_to @bookmark
    else
      render :edit, status: :unprocessable_entity
    end
  end

  # Delete
  def destroy
    @bookmark = current_user.bookmarks.find(params[:id])
    @bookmark.destroy

    redirect_to root_path, status: :see_other
  end

  private

  def bookmark_params
    params.require(:bookmark).permit(:url, tag_ids: [], comments_attributes: [:body])
  end
end
