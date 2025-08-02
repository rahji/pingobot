package main

import (
	"fmt"
	"log"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/alecthomas/kong"
	"github.com/bwmarrin/discordgo"
	"github.com/go-co-op/gocron/v2"
	ping "github.com/prometheus-community/pro-bing"
)

type CLIFlags struct {
	ConfigFile string `short:"c" default:"config.toml" name:"config" help:"Configuration file"`
	Silent     bool   `short:"s" default:"false" name:"silent" help:"Hide normal log output"`
}

type Config struct {
	Discord discordOptions
	Ping    pingOptions
	Hosts   map[string]host
}
type discordOptions struct {
	Token  string
	UserID string
}
type pingOptions struct {
	Attempts  int
	Threshold int
	Interval  int
	Timeout   int
}
type host struct {
	Name     string
	IP       string
	Interval int
}

var cli CLIFlags
var config Config

func main() {
	kong.Parse(&cli)

	// load the toml config file
	_, err := toml.DecodeFile(cli.ConfigFile, &config)
	if err != nil {
		log.Fatal(err)
	}
	if !cli.Silent {
		log.Println("Loaded config file", cli.ConfigFile)
	}

	// set up the scheduler
	s, _ := gocron.NewScheduler()
	defer func() { _ = s.Shutdown() }()

	// create a function that wraps pingHost, so it can handle errors
	pingHostWithErrorHandling := func(ip, name string) {
		if err := pingHost(ip, name); err != nil {
			log.Fatalf("Ping failed for %s (%s): %v", name, ip, err)
		}
	}

	for _, h := range config.Hosts {
		_, err := s.NewJob(
			gocron.DurationJob(
				time.Minute*time.Duration(h.Interval),
			),
			gocron.NewTask(
				pingHostWithErrorHandling,
				h.IP,
				h.Name,
			),
		)
		if err != nil {
			log.Fatal(err)
		}
		if !cli.Silent {
			log.Printf("Created cron job for %s (%s) with interval %d", h.Name, h.IP, h.Interval)
		}
	}

	s.Start()
	if !cli.Silent {
		log.Println("Started cron scheduler")
	}

	select {}

	// err = s.Shutdown()
	// if err != nil {
	// 	log.Fatal(err)
	// }
}

// pingHost tries to ping a host
// and calls sendDM to send a discord dm if it can't
func pingHost(ip string, name string) error {
	if !cli.Silent {
		log.Printf("Pinging %s (%s)", name, ip)
	}
	pinger, err := ping.NewPinger(ip)
	if err != nil {
		return fmt.Errorf("failed to ping %s: %w", ip, err)
	}
	pinger.SetPrivileged(true)
	pinger.Count = config.Ping.Attempts
	pinger.Timeout = time.Second * time.Duration(config.Ping.Timeout)
	pinger.Interval = time.Second * time.Duration(config.Ping.Interval)
	pinger.Run()                 // blocks until finished
	stats := pinger.Statistics() // get send/receive/rtt stats
	if stats.PacketsSent-stats.PacketsRecv > config.Ping.Threshold {
		msg := fmt.Sprintf("%.2f%% of packets were lost when trying to reach %s (%s)",
			stats.PacketLoss,
			name,
			ip,
		)
		if !cli.Silent {
			log.Println("FAIL:", msg)
		}
		err = sendDM("Uh oh, " + msg)
		if err != nil {
			return fmt.Errorf("failed to send DM: %w", err)
		}
		return nil
	}
	if !cli.Silent {
		log.Printf("PASS: %d of %d replies received from %s (%s)",
			stats.PacketsRecv,
			stats.PacketsSent,
			name,
			ip,
		)
	}
	return nil
}

// sendDM sends a direct message via discord
// it uses the token and userid from the cli struct
func sendDM(msg string) error {
	// create a new discord session using the provided bot token.
	dg, err := discordgo.New("Bot " + config.Discord.Token)
	if err != nil {
		return err
	}

	// create a private channel with cli.User
	channel, err := dg.UserChannelCreate(config.Discord.UserID)
	if err != nil {
		return err
	}

	_, err = dg.ChannelMessageSend(channel.ID, msg)
	if err != nil {
		return err
	}

	dg.Close()
	return nil
}
