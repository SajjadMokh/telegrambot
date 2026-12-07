
package bot

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"BOT/service"
)

func HandleTopTeachersByMessage(
	bot *tgbotapi.BotAPI,
	chatID int64,
	db *sql.DB,
) {

	topService := service.NewTopTeacherService(db)

	teachers, err := topService.GetTopTeachers()

	if err != nil {

		log.Printf(
			"[TOP TEACHERS ERROR] Failed to get top teachers | ChatID: %d | Error: %v",
			chatID,
			err,
		)

		sendMessage(
			bot,
			chatID,
			"❌ دریافت بهترین اساتید با مشکل مواجه شد.",
		)

		return
	}

	if len(teachers) == 0 {

		log.Printf(
			"[TOP TEACHERS EMPTY] No teachers available for ranking | ChatID: %d",
			chatID,
		)

		sendMessage(
			bot,
			chatID,
			"هنوز اطلاعات کافی برای رتبه‌بندی وجود ندارد.",
		)

		return
	}

	text := "🏆 رتبه‌بندی بهترین اساتید\n\n"

	for i, teacher := range teachers {

		text +=
			"🏅 رتبه " +
				strconv.Itoa(i+1) +
				"\n"

		text +=
			"👨‍🏫 " +
				teacher.FirstName +
				" " +
				teacher.LastName +
				"\n"

		text +=
			"🏫 " +
				teacher.DepartmentName +
				"\n"

		text +=
			"⭐ امتیاز نهایی: " +
				fmt.Sprintf(
					"%.2f",
					teacher.FinalScore,
				) +
				"\n"

		text +=
			"👥 تعداد رأی: " +
				strconv.Itoa(
					teacher.RatingCount,
				) +
				"\n\n────────────\n\n"

	}

	text +=
		"ℹ️ نحوه محاسبه رتبه‌بندی:\n\n" +
			"🏆 رتبه‌بندی بر اساس امتیاز تعدیل‌شده است.\n\n" +
			"این امتیاز فقط میانگین ساده نیست؛\n" +
			"تعداد رأی‌ها هم در رتبه‌بندی تاثیر دارد.\n\n" +
			"به همین دلیل استادی با ۵۰ رأی و امتیاز ۸\n" +
			"می‌تواند بالاتر از استادی با یک رأی و امتیاز ۱۰ قرار بگیرد."

	sendMessage(
		bot,
		chatID,
		text,
	)

	log.Printf(
		"[TOP TEACHERS SENT] ChatID: %d | TeachersCount: %d",
		chatID,
		len(teachers),
	)
}
