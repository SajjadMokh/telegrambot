package bot

import (
	"database/sql"
	"log"
	"strings"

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

var commentStates = make(map[int64]*CommentState)

// ============================================================
// Handle Comment Callback
// ============================================================

func HandleCommentCallback(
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
	// Start Comment Directly
	// ========================================================

	if strings.HasPrefix(data, "comment_start_") {

		teacherID, err := parseID(
			data,
			"comment_start_",
		)

		if err != nil {
			log.Println(
				"Invalid teacher ID:",
				err,
			)
			return
		}

		// ====================================================
		// Create Comment State
		// ====================================================

		commentStates[userID] = &CommentState{
			TeacherID: teacherID,
			Step:      1,
		}

		// ====================================================
		// Remove Old Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Ask Comment Text
		// ====================================================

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

		teacherID, err := parseID(
			data,
			"comment_yes_",
		)

		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		// ====================================================
		// Remove Question Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Create Comment State
		// ====================================================

		commentStates[userID] = &CommentState{
			TeacherID: teacherID,
			Step:      1,
		}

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

		teacherID, err := parseID(
			data,
			"comment_no_",
		)

		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		// فقط برای اینکه Callback مربوط به
		// یک استاد معتبر باشد.
		_ = teacherID

		// ====================================================
		// Remove Question Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Clear State
		// ====================================================

		delete(
			commentStates,
			userID,
		)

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

		teacherID, err := parseID(
			data,
			"comment_anonymous_",
		)

		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		state, exists := commentStates[userID]

		if !exists {
			log.Println(
				"Comment state not found for user:",
				userID,
			)
			return
		}

		// ====================================================
		// Validate Teacher
		// ====================================================

		if state.TeacherID != teacherID {
			log.Println(
				"Teacher ID mismatch in anonymous comment",
			)
			return
		}

		// ====================================================
		// Validate State
		// ====================================================

		if state.Step != 2 || state.Text == "" {
			log.Println(
				"Comment text is not ready",
			)
			return
		}

		// ====================================================
		// Remove Identity Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Set Anonymous
		// ====================================================

		state.IsAnonymous = true

		// ====================================================
		// Save Comment
		// ====================================================

		err = saveComment(
			bot,
			chatID,
			userID,
			state,
			db,
			callback.From.UserName,
		)

		if err != nil {
			log.Println(
				"Save anonymous comment error:",
				err,
			)
		}

		return
	}

	// ========================================================
	// Public Comment
	// ========================================================

	if strings.HasPrefix(data, "comment_public_") {

		teacherID, err := parseID(
			data,
			"comment_public_",
		)

		if err != nil {
			log.Println("Invalid teacher ID:", err)
			return
		}

		state, exists := commentStates[userID]

		if !exists {
			log.Println(
				"Comment state not found for user:",
				userID,
			)
			return
		}

		// ====================================================
		// Validate Teacher
		// ====================================================

		if state.TeacherID != teacherID {
			log.Println(
				"Teacher ID mismatch in public comment",
			)
			return
		}

		// ====================================================
		// Validate State
		// ====================================================

		if state.Step != 2 || state.Text == "" {
			log.Println(
				"Comment text is not ready",
			)
			return
		}

		// ====================================================
		// Remove Identity Keyboard
		// ====================================================

		removeInlineKeyboard(
			bot,
			chatID,
			callback.Message.MessageID,
		)

		// ====================================================
		// Set Public
		// ====================================================

		state.IsAnonymous = false

		// ====================================================
		// Save Comment
		// ====================================================

		err = saveComment(
			bot,
			chatID,
			userID,
			state,
			db,
			callback.From.UserName,
		)

		if err != nil {
			log.Println(
				"Save public comment error:",
				err,
			)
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

	state, exists := commentStates[userID]

	if !exists {
		return false
	}

	// ========================================================
	// Step 1: Get Comment Text
	// ========================================================

	if state.Step != 1 {
		return false
	}

	text := strings.TrimSpace(
		message.Text,
	)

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

	msg.ReplyMarkup = commentIdentityKeyboard(
		state.TeacherID,
	)

	if _, err := bot.Send(msg); err != nil {

		log.Println(
			"Send comment identity keyboard error:",
			err,
		)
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

	// ========================================================
	// Get / Create User
	// ========================================================

	ratingService := service.NewRatingService(db)

	dbUserID, err := ratingService.GetOrCreateUser(
		telegramUserID,
		username,
	)

	if err != nil {

		log.Println(
			"Get or create user error:",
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

		log.Println(
			"Add comment error:",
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

	delete(
		commentStates,
		telegramUserID,
	)

	return nil
}

// ============================================================
// Comment Question Keyboard
// ============================================================

// ============================================================
// Comment Identity Keyboard
// ============================================================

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
		log.Println(
			"Remove inline keyboard error:",
			err,
		)
	}
}

// ============================================================
// Show Teacher Comments
// ============================================================

// ============================================================
// Show Teacher Comments
// ============================================================


func HandleShowComments(
	bot *tgbotapi.BotAPI,
	callback *tgbotapi.CallbackQuery,
	db *sql.DB,
) {

	if callback == nil || callback.Message == nil {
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

			// محدود کردن طول هر نظر برای جلوگیری از
			// عبور پیام تلگرام از محدودیت طول مجاز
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

	msg := tgbotapi.NewMessage(
		chatID,
		text.String(),
	)

	msg.ReplyMarkup = keyboard

	if _, err := bot.Send(msg); err != nil {
		log.Println("Send comments page error:", err)
	}
}
