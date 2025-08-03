# 🔛 Pingobot

Pingobot pings a list of machines on a schedule and sends a Discord DM when a machine is unreachable.

## Why?

I made this because I installed a circuit for my refrigerator and there was an issue with the GFCI outlet that would
cause my refrigerator to lose power sometimes. I thought about making an electronic device that would plug into the
outlet and sound an alarm when the power went out. Then I realized that the fridge is on the Wi-Fi network and that
pinging it would tell me if it's on or not.  There are surely other uses for other people, so here it is.

## Running Pingobot

You'll need to specify the bot's token (see below) as well as your numeric Discord user ID. To find the user ID,
open the Discord app and go to User Settings, Advanced (under App Settings), and turn on Developer Mode. After that,
you can right-click on any profile picture to get the user's ID. More info on this process can be found here:
https://support.discord.com/hc/en-us/articles/206346498-Where-can-I-find-my-User-Server-Message-ID

## Installation

Download the appropriate binary from the Releases page and put it in your PATH. Pingobot has only been tested on Linux.

You'll need to run the following command to allow the program to send/receive raw ICMP packets (pinging):

```bash
  sudo setcap cap_net_raw=+ep /PATH/TO/PINGO
```

Or, if you have Go installed, clone this repo and run `make build`

## Config File

The default config file name is `config.toml` and should look like this:

```toml
[discord]
token = "DISCORD_BOT_TOKEN"
userid = "NUMERIC_DISCORD_USERID"

[ping]
attempts = 3  # how many packets to send
threshold = 2 # how many packets can fail before an alert is triggered
interval = 1  # seconds between attempts
timeout = 5   # timeout in seconds, regardless of number of attempts

[hosts.fridge]
name = "refrigerator"
ip = "192.168.4.127"

[hosts.dishwasher]
name = "dishwasher"
ip = "192.168.4.75"
```

## Creating a Discord Application

Go here and create an application: https://discord.com/developers/applications (Make a note of the Application ID.)

Go to the application's Bot page and copy the Token. Also, check the permissions the bot will need and copy the
permissions integer that gets generated at the bottom of the page.

## Inviting the Bot to your Server

Go to the following URL, substituting the capitalized bits with the info from above:

```
https://discord.com/api/oauth2/authorize?client_id=APPLICATION_ID&permissions=PERMISSION_INTEGER&scope=bot
```

Choose the server you want to add the bot to.

## Sample Output

When the `--silent` option isn't used, the log output will look like this:

```
$ bin/pingobot -c secret.toml
2025/08/02 00:00:16 Loaded config file secret.toml
2025/08/02 00:00:16 Created cron job for refrigerator (192.168.4.127) with interval 1
2025/08/02 00:00:16 Created cron job for dishwasher (12.168.4.75) with interval 1
2025/08/02 00:00:16 Started cron scheduler
2025/08/02 00:01:20 Pinging dishwasher (12.168.4.75)
2025/08/02 00:01:20 Pinging refrigerator (192.168.4.127)
2025/08/02 00:01:22 PASS: 3 of 3 replies received from refrigerator (192.168.4.127)
2025/08/02 00:01:28 FAIL: 100.00% of packets were lost when trying to reach dishwasher (12.168.4.75)
```
