package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"unicode"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	token := os.Getenv("TG_BOT_TOKEN")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	opts := []bot.Option{
		bot.WithDefaultHandler(handler),
		bot.WithDebug(),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		panic(err)
	}

	b.RegisterHandlerMatchFunc(isEglish, englishSearchHandler)
	b.RegisterHandlerMatchFunc(isJapanese, japaneseSearchHandler)
	b.Start(ctx)
}

func englishSearchHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "this is english message",
	})
	if err != nil {
		log.Printf("Error sending english search result message: %v\n", err)
	}
}

func japaneseSearchHandler(ctx context.Context, b *bot.Bot, update *models.Update) {
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "this is japanese message",
	})
	if err != nil {
		log.Printf("Error sending japanese search result message: %v\n", err)
	}
}

func isEglish(update *models.Update) bool {
	if isMessagePresent(update) {
		return false
	}
	for _, runeValue := range update.Message.Text {
		if !unicode.IsOneOf(getLatinRangeTables(), runeValue) {
			return false
		}
	}
	return true
}

func isJapanese(update *models.Update) bool {
	if !isMessagePresent(update) {
		return false
	}
	for _, runeValue := range update.Message.Text {
		if !unicode.IsOneOf(getJapaneseRangeTables(), runeValue) {
			return false
		}
	}
	return true
}

func isMessagePresent(update *models.Update) bool {
	if update.Message == nil {
		return false
	}
	message := strings.TrimSpace(update.Message.Text)
	if len(message) == 0 {
		return false
	}
	return true
}

func getJapaneseRangeTables() []*unicode.RangeTable {
	return []*unicode.RangeTable{unicode.Katakana, unicode.Hiragana, unicode.Ideographic, unicode.Hyphen, unicode.Diacritic, unicode.White_Space}
}

func getLatinRangeTables() []*unicode.RangeTable {
	return []*unicode.RangeTable{unicode.Latin, unicode.White_Space}
}

func handler(ctx context.Context, b *bot.Bot, update *models.Update) {
	if update.Message == nil {
		data, err := json.MarshalIndent(update, "", "  ")
		if err != nil {
			log.Println(err)
			return
		}
		fmt.Printf("No new text message detected: %v\n", string(data))
		return
	}
	_, err := b.SendMessage(ctx, &bot.SendMessageParams{
		ChatID: update.Message.Chat.ID,
		Text:   "Idk what you want from me",
	})
	if err != nil {
		log.Printf("Error sending message: %v\n", err)
	}
}
