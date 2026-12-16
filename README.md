# Reddit-Discord-Bot

[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=ko-fi&logoColor=white)](https://ko-fi.com/topi3141)

Simple webhook based bot delivering Reddit posts into your Discord Server

<img src=".github/embed-preview.png" alt="embed reddit post">
<img src=".github/text-preview.png" alt="text reddit post">

The bot does not require any permissions and can't do anything in your Discord. With that it's safe to use!

<details>
<summary>Table of Contents</summary>

- [Public Bot](#public-bot)
- [Usage](#usage)
    - [Test Subreddit](#test-subreddit)
	- [Add Subreddit](#add-subreddit)
	- [Remove Subreddit](#remove-subreddit)
	- [List Subreddits](#list-subreddits)
- [Self-hosted](#self-hosted)
	- [Binary](#binary)
	- [Docker-Compose](#docker-compose)
- [Help](#help)
- [License](#license)
- [Contributing](#contributing)
- [Contact](#contact)

</details>

## Public Bot

Invite the bot [here](https://discord.com/oauth2/authorize?client_id=846396249241288796&scope=applications.commands)

## Usage

### Test Subreddit

To test a subreddit and format type run

```bash
/reddit test <subreddit-name> (new) (components/embed/text/link/link_with_title) (role) (proxy)
```

### Add Subreddit

To add a new subreddit run

```bash
/reddit add <subreddit-name> (new) (components/embed/text/link/link_with_title) (role) (proxy)
```

and click the returned link

select the server & channel in the discord popup & hit okay that's all!

### Update Subreddit

To update a subreddit run

```bash
/reddit update <subreddit-name> (new) (components/embed/text/link/link_with_title) (role) (proxy)
```

### Remove Subreddit

To remove a subreddit subscriptions run

```bash
/reddit remove <subreddit-name>
```

and remove the bot under `Server Settings > Integrations` or just delete the webhook under `Channel Settings > Integrations > Webhooks`

### List Subreddits

To list all subreddit subscriptions run

```bash
/reddit list (channel)
```

## Self-hosted

Reddit-Discord-Bot is now super easy to self-host. You can either use the docker image or build a binary yourself.

Before you can run the bot you need to create a config file. You can find an example [here](/config.example.yml)

You also need a discord bot token, which you can get from [here](https://discord.com/developers/applications).

Lastly you need to create a Reddit app which can be done [here](https://www.reddit.com/prefs/apps/).

The bot requires a database, which can either be `SQLite` or `PostgreSQL`. Just select the one you want to use in the config file.

### Binary

Prerequisites:

- [Go](https://golang.org/doc/install)
- [Git](https://git-scm.com/downloads)
- [PostgreSQL](https://www.postgresql.org/download/) (optional)

```bash
$ git clone git@github.com:topi314/Reddit-Discord-Bot.git
$ cd Reddit-Discord-Bot
$ go build -o reddit-discord-bot github.com/topi314/reddit-discord-bot/v2
```

You can now run the bot with

```bash
$ ./reddit-discord-bot -config config.yml
```

### Docker-Compose

Docker-Compose is the easiest way to run the bot and is also the way I recommend.

#### Prerequisites

- [Docker](https://docs.docker.com/get-docker/)
- [Docker-Compose](https://docs.docker.com/compose/install/)
- [PostgreSQL](https://www.postgresql.org/download/) (optional)

#### Setup

Create a `docker-compose.yml` file and paste the following into it

```yaml
services:
  reddit-bot:
    image: ghcr.io/topi314/reddit-discord-bot:v2
    container_name: reddit-bot
    restart: unless-stopped
    volumes:
      - ./config.yml:/var/lib/reddit-discord-bot/config.yml
      - ./database.db:/var/lib/reddit-discord-bot/database.db
```

#### Configuration

Create a `config.yml` file and paste [this](/config.example.yml) into it.

Fill in the required fields, and you are good to go!

Also create a `database.db` file if you want to use SQLite.

#### Running

You can now run the bot with

```bash
$ docker compose up -d
```

#### Updating

To update the bot just run

```bash
$ docker compose pull
$ docker compose up -d
```

#### Stopping

To stop the bot run

```bash
$ docker compose down
```

# Help

If you encounter any problems feel free to open an issue or reach out to me(`topi314`) via discord [here](https://discord.gg/RKM92xXu4Y)

# License

Reddit-Discord-Bot is licensed under the [Apache License 2.0](LICENSE).

# Contributing

Contributions are always welcome! Just open a pull request or discussion and I will take a look at it.

## Contact

- [Discord](https://discord.gg/sD3ABd5)
- [Twitter](https://twitter.com/topi3141)
- [Email](mailto:hi@topi.wtf)
- [Matrix](https://matrix.to/#/@topi:topi.wtf)
