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
	sess ,err := discordgo.New("Bot YOUR_BOT_TOKEN")
	bkk, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		bkk = time.FixedZone("Asia/Bangkok", 7*3600)
	}
    
    c := cron.New(cron.WithLocation(bkk))

    type DailyMsg struct {
        Title string
        Desc  string
        Color int
    }

	if err != nil {
		log.Fatal("Error creating Discord session: ", err)
	}

    messages := map[time.Weekday]DailyMsg{
		time.Monday:    {"Monday 💛", "📖ITDS271 Computer and Communication Security\n 🚪Room: IT325\n ⏱️Duration: 9:00 - 11:00 \n 🧑‍🏫Instructor: Aj. Assadarat / Aj. Dolvara / Aj. Ittipon", 0xFFFF00},
		time.Tuesday:   {"Tuesday 🩷", "📖ITDS283 Mobile Application Development\n 🚪Room: IT304\n ⏱️Duration: 9:00 - 11:00 \n 🧑‍🏫Instructor: Aj. Siripen / Aj. Suradet \n\n 📖ITDS283 Mobile Application Development (Lab)\n 🚪Room: Lab105\n ⏱️Duration: 11:00 - 13:00 \n 🧑‍🏫Instructor: Aj. Siripen / Aj. Suradet \n\n 📖ITDS272 Computer and Communication Security (Lab)\n 🚪Room: Lab105\n ⏱️Duration: 14:00 - 16:00 \n 🧑‍🏫Instructor: Aj. Sudsanguan / Aj. Korakoch", 0xFFC0CB},
		time.Wednesday: {"Wednesday 💚", "📖ITDS201 Industry Problems and Experience 2\n 🚪Room: IT204\n ⏱️Duration: 9:00 - 10:00 & 11.00 - 11.30 (Makeup) \n 🧑‍🏫Instructor: Aj. Thitinan / Aj. Tipajin", 0x00FF00},
		time.Thursday:  {"Thursday 🧡", "📖ITDS251 Fundamentals of Machine Learning\n 🚪Room: IT311\n ⏱️Duration: 9:00 - 11:00 \n 🧑‍🏫Instructor: Aj. Sirawich / Aj. Tipajin \n\n 📖ITDS252 Machine Learning Lab (Lab)\n 🚪Room: Lab105\n ⏱️Duration: 11:00 - 13:00 \n 🧑‍🏫Instructor: Aj. Sirawich / Aj. Tipajin", 0xFFA500},
		time.Friday:    {"Friday 💙", "📖ITDS281 Introduction to Internet of Things\n 🚪Room: Lab212\n ⏱️Duration: 9:00 - 11:00 \n 🧑‍🏫Instructor: Aj. Thitinan \n\n 📖ITDS282 Internet of Things Lab (Lab)\n 🚪Room: Lab212\n ⏱️Duration: 11:00 - 13:00 \n 🧑‍🏫Instructor: Aj. Thitinan", 0x00BFFF},
	}

	_, err = c.AddFunc("0 7 * * 1-5", func() {
    channelID := "YOUR_CHANNEL_ID"
    now := time.Now().In(bkk)
    today := time.Now().Weekday()

    msg, ok := messages[today]
		if !ok {
			fmt.Println("No class today or weekend.")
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

    _, err := sess.ChannelMessageSendEmbed(channelID, embed)
		if err != nil {
			fmt.Println("Error sending message:", err)
			return
		}
		fmt.Printf("Sent %s notification at %s\n", today.String(), now.Format("15:04:05"))
})
    if err != nil {
		log.Fatal("Error adding cron func:", err)
	}

    c.Start()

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
    c.Stop()
}