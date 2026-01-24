package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/robfig/cron/v3"
)

func main() {
	sess ,err := discordgo.New("BOT_TOKEN")
	c := cron.New(cron.WithLocation(time.FixedZone("Asia/Bangkok", 7*3600)))

	if err != nil {
		log.Fatal(err)
	}

	c.AddFunc("0 7 * * 1-5", func() {
    channelID := "YOUR_CHANNEL_ID"
    
    today := time.Now().Weekday()

    type DailyMsg struct {
        Title string
        Desc  string
        Color int
    }

    messages := map[time.Weekday]DailyMsg{
        time.Monday:    {"Monday 💛", "ITDS271 Computer and Communication Security, Room: IT325, Duration: 9:00 - 11:00", 0xFFFF00},
        time.Tuesday:   {"Tuesday ✨", "ITDS283 Mobile Application Development, Room: IT304, Duration: 9:00 - 11:00 / ITDS283 Mobile Application Development (Lab), Room: Lab105, Duration: 11:00 - 13:00 / ITDS272 Computer and Communication Security (Lab), Room: Lab105, Duration: 14:00 - 16:00", 0xFFC0CB},
        time.Wednesday: {"Wednesday 💚", "ITDS201 Industry Problems and Experience 2, Room: IT204, Duration: 9:00 - 10:00 & 11.00 - 11.30", 0x00FF00},
        time.Thursday:  {"Thursday 🧡", "ITDS251 Fundamentals of Machine Learning, Room: IT311, Duration: 9:00 - 11:00 / ITDS252 Machine Learning Lab (Lab), Room: Lab105, Duration: 11:00 - 13:00", 0xFFA500},
        time.Friday:    {"Friday 💙", "ITDS281 Introduction to Internet of Things, Room: Lab212, Duration: 9:00 - 11:00 / ITDS282 Internet of Things Lab (Lab), Room: Lab212, Duration: 11:00 - 13:00", 0x00BFFF},
    }

    msg, ok := messages[today]
    if !ok {
        return
    }

    embed := &discordgo.MessageEmbed{
        Title:       msg.Title,
        Description: msg.Desc,
        Color:       msg.Color,
        Timestamp:   time.Now().Format(time.RFC3339),
        Footer: &discordgo.MessageEmbedFooter{
            Text: "Daily Class Reminder Bot",
        },
    }

    sess.ChannelMessageSendEmbed(channelID, embed)
    fmt.Printf("Sent %s notification!\n", today.String())
})

	sess.Identify.Intents = discordgo.IntentsAllWithoutPrivileged

	err = sess.Open()
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	fmt.Println("The bot is online...")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
}