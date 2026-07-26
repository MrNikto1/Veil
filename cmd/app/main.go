package main

import (
	"context"
	"veil/config"

	// "veil/internal/repository"
	"veil/internal/repository/postgres"
	"veil/internal/service"
	"veil/pkg/log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/jackc/pgx/v4/pgxpool"
	"go.uber.org/zap"
)

func main() {

	// Загружаем конфигурацию
	cnfg := config.Load()

	// Инициализируем логгер
	log := log.New(cnfg.App.LogLevel)

	defer log.Sync()

	// Инициализируем пул соединений с базой данных
	pool, err := pgxpool.Connect(context.Background(),
		"postgres://veil:password@localhost:5432/veil")
	if err != nil {
		log.Fatal("Ошибка подключения базы данных", zap.Error(err))
	}
	defer pool.Close()

	// Инициализируем репозиторий пользователей
	// 
	userRepo := postgres.NewUserRepository(pool)
	userSvc := service.NewUserService(userRepo)

	// Инициализируем бота
	bot, err := tgbotapi.NewBotAPI(cnfg.Telegram.Token)
	if err != nil {
		log.Fatal("Ошибка создания бота", zap.Error(err))
	}
	log.Info("Бот авторизован", zap.String("username", bot.Self.UserName))

	updates := bot.GetUpdatesChan(tgbotapi.UpdateConfig{
		Timeout: 60,
	})

	// Обрабатываем обновления от бота
	for update := range updates {
		if update.Message != nil {
			log.Info("Получено сообщение", zap.String("text", update.Message.Text), zap.Int64("chat_id", update.Message.Chat.ID))
		}

		switch update.Message.Text {
		case "/start":
			handleStart(bot, update.Message, userSvc, log)
		case "/help":
			handleHelp(bot, update.Message, log)
		// case "/update":
		//     handleUpdate(bot, update.Message, userSvc, log)
		// case "/pay":
		//     handlePay(bot, update.Message, userSvc, log)
		//
		default:
			bot.Send(tgbotapi.NewMessage(update.Message.Chat.ID, "Используйте /help для получения помоши или /start для начала работы"))
		}
	}
}

func handleStart(bot *tgbotapi.BotAPI, message *tgbotapi.Message, userSvc *service.UserService, log *zap.Logger) {
	user, err := userSvc.GetByTelegramID(context.Background(), message.From.ID)

	
	if err != nil {
		log.Error("Ошибка получения пользователя", zap.Error(err))
		bot.Send(tgbotapi.NewMessage(message.Chat.ID, "Произошла ошибка при получении данных пользователя."))
		return
	}

	msg := tgbotapi.NewMessage(message.Chat.ID,
		`Добро пожаловать в Veil!
        Вы зарегистрированы как пользователь с ID: `+user.ID.String()+`
        Вы можете использовать следующие команды:
        /start - Начать работу с ботом
        /help - Получить справку по командам`)
	bot.Send(msg)
}

func handleHelp(bot *tgbotapi.BotAPI, message *tgbotapi.Message, log *zap.Logger) {
	msg := tgbotapi.NewMessage(message.Chat.ID,
		`Справка по командам:
        /start - Начать работу с ботом
        /help - Получить справку по командам`)
	bot.Send(msg)
}
