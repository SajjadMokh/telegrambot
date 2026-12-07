
package bot

import (
	"database/sql"
	"log"
	"strconv"
	"strings"

	"BOT/middleware"
	"BOT/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// ============================================================
// Handle Rating Callback
// ============================================================

func HandleRatingCallback(
	bot *tgbotapi.BotAPI,
	callback *tgbotapi.CallbackQuery,
	db *sql.DB,
) {
	if callback == nil || callback.Message == nil {
		return
	}

	userID := callback.From.ID
	chatID := callback.Message.Chat.ID
	data := callback.Data

	// ========================================================
	// Start Rating
	// ========================================================

	if strings.HasPrefix(data, "rate_") {
		teacherID, err := parseID(
			data,
			"rate_",
		)

		if err != nil {
			log.Printf(
				"[RATING ERROR] Invalid teacher ID | TelegramID: %d | Error: %v",
				userID,
				err,
			)
			return
		}

		msg := tgbotapi.NewMessage(
			chatID,
			"⭐ امتیازت به این استاد رو از ۱ تا ۱۰ انتخاب کن:",
		)

		msg.ReplyMarkup = ratingKeyboard(
			teacherID,
		)

		if _, err := bot.Send(msg); err != nil {
			log.Printf(
				"[RATING ERROR] Failed to send rating keyboard | TelegramID: %d | TeacherID: %d | Error: %v",
				userID,
				teacherID,
				err,
			)
		}

		return
	}

	// ========================================================
	// Rating Selected
	// ========================================================

	if strings.HasPrefix(data, "rating_") {

		// ====================================================
		// Rating Rate Limit
		// ====================================================

		allowed, retryAfter := botRateLimiter.Allow(
			userID,
			middleware.ActionSubmitRating,
		)

		if !allowed {
			sendRateLimitMessage(
				bot,
				chatID,
				retryAfter,
			)
			return
		}

		parts := strings.Split(
			data,
			"_",
		)

		if len(parts) != 3 {
			log.Printf(
				"[RATING ERROR] Invalid rating callback | TelegramID: %d | Data: %s",
				userID,
				data,
			)
			return
		}

		// ====================================================
		// Teacher ID
		// ====================================================

		teacherID, err := strconv.ParseInt(
			parts[1],
			10,
			64,
		)

		if err != nil {
			log.Printf(
				"[RATING ERROR] Invalid teacher ID | TelegramID: %d | Error: %v",
				userID,
				err,
			)
			return
		}

		// ====================================================
		// Rating
		// ====================================================

		rating, err := strconv.Atoi(
			parts[2],
		)

		if err != nil {
			log.Printf(
				"[RATING ERROR] Invalid rating | TelegramID: %d | TeacherID: %d | Error: %v",
				userID,
				teacherID,
				err,
			)
			return
		}

		if rating < 1 || rating > 10 {
			log.Printf(
				"[RATING ERROR] Rating out of range | TelegramID: %d | TeacherID: %d | Rating: %d",
				userID,
				teacherID,
				rating,
			)
			return
		}

		// ====================================================
		// Telegram Username
		// ====================================================

		username := callback.From.UserName

		// ====================================================
		// Rating Service
		// ====================================================

		ratingService := service.NewRatingService(
			db,
		)

		// ====================================================
		// Get / Create User
		// ====================================================

		dbUserID, err := ratingService.GetOrCreateUser(
			userID,
			username,
		)

		if err != nil {
			log.Printf(
				"[RATING ERROR] GetOrCreateUser failed | TelegramID: %d | Username: @%s | Error: %v",
				userID,
				username,
				err,
			)

			sendMessage(
				bot,
				chatID,
				"❌ خطایی در شناسایی کاربر اتفاق افتاد.",
			)

			return
		}

		// ====================================================
		// Save Rating
		// ====================================================

		err = ratingService.SaveRating(
			dbUserID,
			teacherID,
			rating,
		)

		if err != nil {
			log.Printf(
				"[RATING ERROR] SaveRating failed | TelegramID: %d | Username: @%s | TeacherID: %d | Rating: %d | Error: %v",
				userID,
				username,
				teacherID,
				rating,
				err,
			)

			sendMessage(
				bot,
				chatID,
				"❌ هنگام ثبت امتیاز مشکلی پیش اومد.",
			)

			return
		}

		// ====================================================
		// Get Teacher Name for Logging
		// ====================================================

		var teacherName string

		err = db.QueryRow(
			"SELECT first_name || ' ' || last_name FROM teachers WHERE id = $1",
			teacherID,
		).Scan(&teacherName)

		if err != nil {
			teacherName = "Unknown"

			log.Printf(
				"[RATING WARNING] Could not fetch teacher name | TeacherID: %d | Error: %v",
				teacherID,
				err,
			)
		}

		// ====================================================
		// Log Successful Rating
		// ====================================================

		log.Printf(
			"[RATING SUBMITTED] TelegramID: %d | Username: @%s | TeacherID: %d | Teacher: %s | Rating: %d/10",
			userID,
			username,
			teacherID,
			teacherName,
			rating,
		)

		// ====================================================
		// Remove Old Rating Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Rating Success
		// ====================================================

		sendMessage(
			bot,
			chatID,
			"✅ امتیاز شما با موفقیت ثبت شد.\n\n"+
				"⭐ امتیاز: "+
				strconv.Itoa(rating)+
				" از ۱۰",
		)
	}
}

// ============================================================
// Rating Keyboard
// ============================================================
