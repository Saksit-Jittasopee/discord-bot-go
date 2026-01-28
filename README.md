
<div align="center">

# 🤖 NotStack | Class-Reminder-Bot

[![Go](https://img.shields.io/badge/Go-blue?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)

**A discord bot that remind class every weekday (Monday-Friday) at 7 AM**

</div>

---

## ✨ Features

- 🤖 **Discord Bot** - Discord Bot that remind class every weekday at 7 AM

---

## 🛠️ Tech Stack

| Category       | Technologies                |
| -------------- | --------------------------- |
| **Application**  | Discord       |
| **Language**   | Go                  |

---

## 🚀 Getting Started

### Installation

**Add bot to your server**

   ```bash
   https://bit.ly/class-discord-bot
   ```

### Modification

1. **Pull GitHub into your device and install Go**

    Guide If you haven't install yet:
   https://golang.org/dl/
   
2. **You can edit the crontab to fit your schedule**

   ```bash
   c.AddFunc("0 7 * * 1-5", func(){
   ```

3. **Set up your own environment variables**

    Add your own Bot Token:

   ```env
   sess ,err := discordgo.New("Bot YOUR_BOT_TOKEN")
   ```

   Add your own channelID:

   ```env
   channelID := "YOUR_CHANNEL_ID"
   ```

4. **Run the development server**

   ```bash
   go run .
   ```

5. **Open Discord and see how your chat goes** 🎉

---

## 📁 Project Structure

```
go-discord-bot/
├── images/           
│   ├── friday.png
│   ├── monday.png
│   ├── thursday.png
│   ├── tuesday.png
│   ├── wednesday.png
├── go.mod                     
└── go.sum  
└── LICENSE
└── main.go  
└── README.md           
```

---

## 🖼️ Output

### Monday
<img src="images/monday.png"></img>

### Tuesday
<img src="images/tuesday.png"></img>

### Wednesday
<img src="images/wednesday.png"></img>

### Thursday
<img src="images/thursday.png"></img>

### Friday
<img src="images/friday.png"></img>

---

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

---

## 🤝 Connect With Me

<div align="center">

[![LinkedIn](https://img.shields.io/badge/LinkedIn-0077B5?style=for-the-badge&logo=linkedin&logoColor=white)](https://www.linkedin.com/in/saksit-jittasopee-743981382/)
[![GitHub](https://img.shields.io/badge/GitHub-white?style=for-the-badge&logo=github&logoColor=black)](https://github.com/Saksit-Jittasopee)
[![Instagram](https://img.shields.io/badge/Instagram-E4405F?style=for-the-badge&logo=instagram&logoColor=white)](https://www.instagram.com/saksitjittasopee/)
[![X](https://img.shields.io/badge/X-black?style=for-the-badge&logo=x&logoColor=white)](https://x.com/theshockedxd)

**⭐ Star this repo if you like it!**

</div>

---

<div align="center">

Made by **Saksit Jittasopee**

_2nd Year DST Student @ Mahidol University_

</div>
