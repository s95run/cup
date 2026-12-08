# frozen_string_literal: true

# Mirror of the avatar helpers in upstream ApplicationHelper.
# Keep user_image_url next to user_image_path in the real file.
module ApplicationHelper
  def user_image_path(user)
    user&.image&.attached? ? user.image.variant(:web) : '/images/person.jpg'
  end

  def user_image_url(user)
    path = user_image_path(user)
    path.is_a?(String) ? "#{request.base_url}#{path}" : url_for(path)
  end
end
