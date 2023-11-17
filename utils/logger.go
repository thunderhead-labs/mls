package utils

import (
	"fmt"
	"runtime"

	log "github.com/sirupsen/logrus"

	tg "github.com/go-telegram-bot-api/telegram-bot-api"
	"github.com/slack-go/slack"
)

type LoggerConfig struct {
	TelegramToken string `json:"telegram_token"`
	ChatId        int64  `json:"telegram_chat"`
	SlackToken    string `json:"slack_token"`
	SlackChannel  string `json:"slack_channel"`
}

type Logger struct {
	Config       *LoggerConfig
	TelegramBot  *tg.BotAPI
	TelegramChat *tg.Chat
	SlackClient  *slack.Client
	Log          *log.Logger
}

// CreateLogger creates a logger with the given config
func NewLogger(config *LoggerConfig) *Logger {
	logger := &Logger{
		Config: config,
		Log:    log.New(),
	}

	if config.TelegramToken != "" {
		telegramClient, _ := tg.NewBotAPI(config.TelegramToken)

		chat, _ := telegramClient.GetChat(tg.ChatConfig{
			ChatID: config.ChatId,
		})

		logger.TelegramBot = telegramClient
		logger.TelegramChat = &chat
	}

	if config.SlackToken != "" {
		slackClient := slack.New(config.SlackToken)
		logger.SlackClient = slackClient
	}

	return logger
}

// Log the given message, and send it to the telegram and slack channels
func (l *Logger) Send(v ...interface{}) {
	l.Log.Info(v...)
	msg := fmt.Sprint(v...)

	if l.TelegramBot != nil {
		message := tg.NewMessage(l.TelegramChat.ID, msg)
		_, err := l.TelegramBot.Send(message)
		if err != nil {
			l.Log.Error(err)
		}
	}

	if l.SlackClient != nil {
		_, _, err := l.SlackClient.PostMessage(l.Config.SlackChannel, slack.MsgOptionText(msg, false))
		if err != nil {
			l.Log.Error(err)
		}
	}
}

func (l *Logger) Info(v ...interface{}) {
	l.Log.Info(v...)
}

func (l *Logger) Debug(v ...interface{}) {
	l.Log.Debug(v...)
}

func (l *Logger) Error(v ...interface{}) {
	l.Log.Error(v...)
}

func (l *Logger) Fatal(v ...interface{}) {
	// Get the caller info (file and line number)
	_, file, line, ok := runtime.Caller(1)
	if !ok {
		file = "???"
		line = 0
	}

	// Include the caller info in the log message
	msg := fmt.Sprintf("Fatal error at %s:%d: %s", file, line, fmt.Sprint(v...))

	// Send the modified message
	l.Send(msg)
	l.Log.Fatal(v...)
}
