
package bot

import (
	"database/sql"
	"log"
	"strconv"
	"strings"
	"sync"
	"time"

	"BOT/middleware"
	"BOT/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// ============================================================
// Comment State
// ============================================================

type CommentState struct {
	TeacherID   int64
	Text        string
	IsAnonymous bool
	Step        int
}

var (
	commentStates   = make(map[int64]*CommentState)
	commentStatesMu sync.Mutex
)

// Shared Rate Limiter
var botRateLimiter = middleware.NewRateLimiter()

// ============================================================
// Comment State Helpers
// ============================================================

func setCommentState(userID int64, state *CommentState) {
	commentStatesMu.Lock()
	defer commentStatesMu.Unlock()

	commentStates[userID] = state
}

func getCommentState(userID int64) (*CommentState, bool) {
	commentStatesMu.Lock()
	defer commentStatesMu.Unlock()

	state, exists := commentStates[userID]
	if !exists {
		return nil, false
	}

	stateCopy := *state
	return &stateCopy, true
}

func updateCommentState(userID int64, text string, step int) bool {
	commentStatesMu.Lock()
	defer commentStatesMu.Unlock()

	state, exists := commentStates[userID]
	if !exists {
		return false
	}

	state.Text = text
	state.Step = step

	return true
}

func updateCommentAnonymous(userID int64, isAnonymous bool) bool {
	commentStatesMu.Lock()
	defer commentStatesMu.Unlock()

	state, exists := commentStates[userID]
	if !exists {
		return false
	}

	state.IsAnonymous = isAnonymous

	return true
}

func deleteCommentState(userID int64) {
	commentStatesMu.Lock()
	defer commentStatesMu.Unlock()

	delete(commentStates, userID)
}

// ============================================================
// Handle Comment Callback
// ============================================================

func HandleCommentCallback(
	bot *tgbotapi.BotAPI,
	callback *tgbotapi.CallbackQuery,
	db *sql.DB,
) {
	if callback == nil || callback.Message == nil || callback.From == nil {
		return
	}

	userID := callback.From.ID
	chatID := callback.Message.Chat.ID
	data := callback.Data

	// ========================================================
	// Start Comment Directly
	// ========================================================

	if strings.HasPrefix(data, "comment_start_") {

		teacherID, err := parseID(data, "comment_start_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		setCommentState(userID, &CommentState{
			TeacherID: teacherID,
			Step:      1,
		})

		removeInlineKeyboard(bot, chatID, callback.Message.MessageID)

		sendMessage(
			bot,
			chatID,
			"✍️ حالا نظرت درباره این استاد رو بنویس:",
		)

		return
	}

	// ========================================================
	// Comment Yes
	// ========================================================

	if strings.HasPrefix(data, "comment_yes_") {

		teacherID, err := parseID(data, "comment_yes_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		removeInlineKeyboard(bot, chatID, callback.Message.MessageID)

		setCommentState(userID, &CommentState{
			TeacherID: teacherID,
			Step:      1,
		})

		sendMessage(
			bot,
			chatID,
			"✍️ حالا نظرت درباره این استاد رو بنویس:",
		)

		return
	}

	// ========================================================
	// Comment No
	// ========================================================

	if strings.HasPrefix(data, "comment_no_") {

		teacherID, err := parseID(data, "comment_no_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		_ = teacherID

		removeInlineKeyboard(bot, chatID, callback.Message.MessageID)

		deleteCommentState(userID)

		sendMessage(
			bot,
			chatID,
			"👍 باشه، فقط امتیازت ثبت شد.",
		)

		return
	}

	// ========================================================
	// Anonymous Comment
	// ========================================================

	if strings.HasPrefix(data, "comment_anonymous_") {

		teacherID, err := parseID(data, "comment_anonymous_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		state, exists := getCommentState(userID)
		if !exists {
			log.Println("Comment state not found for user:", userID)
			return
		}

		if state.TeacherID != teacherID {
			log.Println("Teacher ID mismatch in anonymous comment")
			return
		}

		if state.Step != 2 || state.Text == "" {
			log.Println("Comment text is not ready")
			return
		}

		if !updateCommentAnonymous(userID, true) {
			return
		}

		state.IsAnonymous = true

		err = saveComment(
			bot,
			chatID,
			userID,
			state,
			db,
			callback.From.UserName,
		)

		if err != nil {
			log.Println("Save anonymous comment error:", err)
		}

		if err == nil {
			removeInlineKeyboard(bot, chatID, callback.Message.MessageID)
		}

		return
	}

	// ========================================================
	// Public Comment
	// ========================================================

	if strings.HasPrefix(data, "comment_public_") {

		teacherID, err := parseID(data, "comment_public_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		state, exists := getCommentState(userID)
		if !exists {
			log.Println("Comment state not found for user:", userID)
			return
		}

		if state.TeacherID != teacherID {
			log.Println("Teacher ID mismatch in public comment")
			return
		}

		if state.Step != 2 || state.Text == "" {
			log.Println("Comment text is not ready")
			return
		}

		if !updateCommentAnonymous(userID, false) {
			return
		}

		state.IsAnonymous = false

		err = saveComment(
			bot,
			chatID,
			userID,
			state,
			db,
			callback.From.UserName,
		)

		if err != nil {
			log.Println("Save public comment error:", err)
		}

		if err == nil {
			removeInlineKeyboard(bot, chatID, callback.Message.MessageID)
		}

		return
	}
}

// ============================================================
// Handle Comment Message
// ============================================================

func HandleCommentMessage(
	bot *tgbotapi.BotAPI,
	message *tgbotapi.Message,
	db *sql.DB,
) bool {

	if message == nil || message.From == nil {
		return false
	}

	userID := message.From.ID

	state, exists := getCommentState(userID)
	if !exists {
		return false
	}

	if state.Step != 1 {
		return false
	}

	// ========================================================
	// Step 1: Get Comment Text
	// ========================================================

	text := strings.TrimSpace(message.Text)

	if text == "" {
		sendMessage(
			bot,
			message.Chat.ID,
			"❌ متن نظر نمی‌تونه خالی باشه.",
		)

		return true
	}

	// ========================================================
	// Save Text
	// ========================================================

	if !updateCommentState(userID, text, 2) {
		return false
	}

	state.Text = text
	state.Step = 2

	// ========================================================
	// Ask Comment Identity
	// ========================================================

	msg := tgbotapi.NewMessage(
		message.Chat.ID,
		"💬 متن نظرت دریافت شد.\n\n"+
			"حالا انتخاب کن نظرت با چه حالتی ثبت بشه:",
	)

	msg.ReplyMarkup = commentIdentityKeyboard(state.TeacherID)

	if _, err := bot.Send(msg); err != nil {
		log.Println("Send comment identity keyboard error:", err)
	}

	return true
}

// ============================================================
// Save Comment
// ============================================================

func saveComment(
	bot *tgbotapi.BotAPI,
	chatID int64,
	telegramUserID int64,
	state *CommentState,
	db *sql.DB,
	username string,
) error {

	if state == nil {
		return nil
	}

	// ========================================================
	// Rate Limit
	// ========================================================

	allowed, retryAfter := botRateLimiter.Allow(
		telegramUserID,
		middleware.ActionSubmitComment,
	)

	if !allowed {
		sendRateLimitMessage(bot, chatID, retryAfter)
		return nil
	}

	// ========================================================
	// Get / Create User
	// ========================================================

	ratingService := service.NewRatingService(db)

	dbUserID, err := ratingService.GetOrCreateUser(
		telegramUserID,
		username,
	)

	if err != nil {
		log.Printf(
			"[COMMENT ERROR] GetOrCreateUser failed | TelegramID: %d | Error: %v",
			telegramUserID,
			err,
		)

		sendMessage(
			bot,
			chatID,
			"❌ خطایی هنگام شناسایی کاربر اتفاق افتاد.",
		)

		return err
	}

	// ========================================================
	// Save Comment
	// ========================================================

	commentService := service.NewCommentService(db)

	err = commentService.AddComment(
		state.TeacherID,
		dbUserID,
		state.Text,
		state.IsAnonymous,
	)

	if err != nil {
		log.Printf(
			"[COMMENT ERROR] AddComment failed | TelegramID: %d | TeacherID: %d | Error: %v",
			telegramUserID,
			state.TeacherID,
			err,
		)

		sendMessage(
			bot,
			chatID,
			"❌ هنگام ثبت نظر مشکلی پیش اومد.",
		)

		return err
	}

	// ========================================================
	// Log Successful Comment
	// ========================================================

	var teacherName string

	err = db.QueryRow(
		"SELECT first_name || ' ' || last_name FROM teachers WHERE id = $1",
		state.TeacherID,
	).Scan(&teacherName)

	if err != nil {
		teacherName = "Unknown"
		log.Printf(
			"[COMMENT WARNING] Could not fetch teacher name | TeacherID: %d | Error: %v",
			state.TeacherID,
			err,
		)
	}

	identity := "PUBLIC"
	if state.IsAnonymous {
		identity = "ANONYMOUS"
	}

	log.Printf(
		"[COMMENT CREATED] TelegramID: %d | Username: @%s | TeacherID: %d | Teacher: %s | Identity: %s | Text: %q",
		telegramUserID,
		username,
		state.TeacherID,
		teacherName,
		identity,
		state.Text,
	)

	// ========================================================
	// Success
	// ========================================================

	sendMessage(
		bot,
		chatID,
		"✅ نظرت با موفقیت ثبت شد.\n\n"+
			"ممنون که تجربه‌ات رو به اشتراک گذاشتی ❤️",
	)

	// ========================================================
	// Clear State
	// ========================================================

	deleteCommentState(telegramUserID)

	return nil
}

// ============================================================
// Remove Inline Keyboard
// ============================================================

func removeInlineKeyboard(
	bot *tgbotapi.BotAPI,
	chatID int64,
	messageID int,
) {

	edit := tgbotapi.NewEditMessageReplyMarkup(
		chatID,
		messageID,
		tgbotapi.InlineKeyboardMarkup{},
	)

	if _, err := bot.Send(edit); err != nil {
		log.Println("Remove inline keyboard error:", err)
	}
}

// ============================================================
// Show Teacher Comments
// ============================================================

func HandleShowComments(
	bot *tgbotapi.BotAPI,
	callback *tgbotapi.CallbackQuery,
	db *sql.DB,
) {

	if callback == nil || callback.Message == nil || callback.From == nil {
		return
	}

	// ========================================================
	// Rate Limit
	// ========================================================

	allowed, retryAfter := botRateLimiter.Allow(
		callback.From.ID,
		middleware.ActionViewComments,
	)

	if !allowed {
		sendRateLimitMessage(
			bot,
			callback.Message.Chat.ID,
			retryAfter,
		)
		return
	}

	chatID := callback.Message.Chat.ID
	data := callback.Data

	var teacherID int64
	page := 1
	isPageAction := false

	// ========================================================
	// Parse Callback Data
	// ========================================================

	if strings.HasPrefix(data, "comments_page_") {

		parts := strings.Split(data, "_")

		if len(parts) != 4 {
			return
		}

		var err error

		teacherID, err = strconv.ParseInt(parts[2], 10, 64)
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		page, err = strconv.Atoi(parts[3])
		if err != nil || page < 1 {
			return
		}

		isPageAction = true

	} else {

		var err error

		teacherID, err = parseID(data, "comments_")
		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}
	}

	// ========================================================
	// Get Comment Count
	// ========================================================

	commentService := service.NewCommentService(db)

	totalComments, err := commentService.CountTeacherComments(teacherID)
	if err != nil {
		log.Println("Count comments error:", err)
		sendMessage(bot, chatID, "❌ دریافت تعداد نظرات با خطا مواجه شد.")
		return
	}

	const pageSize = 10

	totalPages := (totalComments + pageSize - 1) / pageSize

	if totalPages == 0 {
		totalPages = 1
	}

	if page > totalPages {
		page = totalPages
	}

	offset := (page - 1) * pageSize

	// ========================================================
	// Get Current Page Comments
	// ========================================================

	comments, err := commentService.GetTeacherComments(
		teacherID,
		pageSize,
		offset,
	)

	if err != nil {
		log.Println("Get teacher comments error:", err)
		sendMessage(bot, chatID, "❌ دریافت نظرات با خطا مواجه شد.")
		return
	}

	// ========================================================
	// Build Message
	// ========================================================

	var text strings.Builder

	text.WriteString("💬 نظرات درباره این استاد\n\n")

	if len(comments) == 0 {

		text.WriteString("هنوز نظری برای این استاد ثبت نشده.")

	} else {

		for i, comment := range comments {

			text.WriteString("━━━━━━━━━━━━━━\n")

			if comment.IsAnonymous {
				text.WriteString("👤 ناشناس\n\n")
			} else {

				username := strings.TrimSpace(comment.Username)

				if username != "" {
					text.WriteString("👤 @" + username + "\n\n")
				} else {
					text.WriteString("👤 کاربر تلگرام\n\n")
				}
			}

			commentText := []rune(comment.Text)

			if len(commentText) > 300 {
				commentText = commentText[:300]
				comment.Text = string(commentText) + "..."
			}

			text.WriteString("📝 " + comment.Text + "\n")

			if i < len(comments)-1 {
				text.WriteString("\n")
			}
		}

		text.WriteString("\n━━━━━━━━━━━━━━")
	}

	text.WriteString(
		"\n\n📄 صفحه " +
			strconv.Itoa(page) +
			" از " +
			strconv.Itoa(totalPages),
	)

	// ========================================================
	// Pagination Keyboard
	// ========================================================

	var rows [][]tgbotapi.InlineKeyboardButton
	var buttons []tgbotapi.InlineKeyboardButton

	if page > 1 {
		buttons = append(
			buttons,
			tgbotapi.NewInlineKeyboardButtonData(
				"⬅️ قبلی",
				"comments_page_"+strconv.FormatInt(teacherID, 10)+"_"+strconv.Itoa(page-1),
			),
		)
	}

	if page < totalPages {
		buttons = append(
			buttons,
			tgbotapi.NewInlineKeyboardButtonData(
				"بعدی ➡️",
				"comments_page_"+strconv.FormatInt(teacherID, 10)+"_"+strconv.Itoa(page+1),
			),
		)
	}

	if len(buttons) > 0 {
		rows = append(rows, buttons)
	}

	keyboard := tgbotapi.NewInlineKeyboardMarkup(rows...)

	// ========================================================
	// Edit Existing Page Or Send First Page
	// ========================================================

	if isPageAction {

		edit := tgbotapi.NewEditMessageText(
			chatID,
			callback.Message.MessageID,
			text.String(),
		)

		edit.ReplyMarkup = &keyboard

		if _, err := bot.Send(edit); err != nil {
			log.Println("Edit comments page error:", err)
		}

		return
	}

	msg := tgbotapi.NewMessage(chatID, text.String())
	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Println("Send comments page error:", err)
	}
}

// ============================================================
// Rate Limit Message
// ============================================================

func sendRateLimitMessage(
	bot *tgbotapi.BotAPI,
	chatID int64,
	retryAfter time.Duration,
) {
	seconds := int(
		(retryAfter + time.Second - 1) / time.Second,
	)

	sendMessage(
		bot,
		chatID,
		"⏳ تعداد درخواست‌هات بیش از حد مجازه.\n"+
			"لطفاً "+strconv.Itoa(seconds)+" ثانیه دیگه دوباره تلاش کن.",
	)
}
