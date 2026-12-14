package redditbot

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/events"
	"github.com/disgoorg/disgo/rest"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var typeChoices = []discord.ApplicationCommandOptionChoiceString{
	{
		Name:  "New",
		Value: "new",
	},
	// This does not seem to work like it should
	// {
	// 	Name:  "Hot",
	// 	Value: "hot",
	// },
	// {
	// 	Name:  "Top",
	// 	Value: "top",
	// },
	// {
	// 	Name:  "Rising",
	// 	Value: "rising",
	// },
}

var formatTypeChoices = []discord.ApplicationCommandOptionChoiceString{
	{
		Name:  FormatTypeComponents.Name(),
		Value: string(FormatTypeComponents),
	},
	{
		Name:  FormatTypeEmbed.Name(),
		Value: string(FormatTypeEmbed),
	},
	{
		Name:  FormatTypeText.Name(),
		Value: string(FormatTypeText),
	},
	{
		Name:  FormatTypeLink.Name(),
		Value: string(FormatTypeLink),
	},
	{
		Name:  FormatTypeLinkWithTitle.Name(),
		Value: string(FormatTypeLinkWithTitle),
	},
}

var Commands = []discord.ApplicationCommandCreate{
	discord.SlashCommandCreate{
		Name:        "reddit",
		Description: "manage your subscribed subreddits",
		Options: []discord.ApplicationCommandOption{
			discord.ApplicationCommandOptionSubCommand{
				Name:        "add",
				Description: "add a subreddit to your subscriptions",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionString{
						Name:        "subreddit",
						Description: "the subreddit to add",
						Required:    true,
					},
					discord.ApplicationCommandOptionString{
						Name:        "type",
						Description: "the type of posts to send",
						Required:    false,
						Choices:     typeChoices,
					},
					discord.ApplicationCommandOptionString{
						Name:        "format-type",
						Description: "how to format the subreddit posts",
						Required:    false,
						Choices:     formatTypeChoices,
					},
					discord.ApplicationCommandOptionRole{
						Name:        "role",
						Description: "the role to ping when a post is sent",
						Required:    false,
					},
					discord.ApplicationCommandOptionString{
						Name:        "proxy",
						Description: "the proxy to use for the post links such as: https://rxddit.com or https://vxreddit.com",
						Required:    false,
					},
					discord.ApplicationCommandOptionBool{
						Name:        "link-button",
						Description: "whether to include a link button in the post (default: true)",
						Required:    false,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "update",
				Description: "update a subreddit in your subscriptions",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionString{
						Name:        "subreddit",
						Description: "the subreddit to update",
						Required:    true,
					},
					discord.ApplicationCommandOptionString{
						Name:        "type",
						Description: "the type of posts to send",
						Required:    false,
						Choices:     typeChoices,
					},
					discord.ApplicationCommandOptionString{
						Name:        "format-type",
						Description: "how to format the subreddit posts",
						Required:    false,
						Choices:     formatTypeChoices,
					},
					discord.ApplicationCommandOptionRole{
						Name:        "role",
						Description: "the role to ping when a post is sent",
						Required:    false,
					},
					discord.ApplicationCommandOptionString{
						Name:        "proxy",
						Description: "the proxy to use for the post links such as: https://rxddit.com",
						Required:    false,
					},
					discord.ApplicationCommandOptionBool{
						Name:        "link-button",
						Description: "whether to include a link button in the post (default: true)",
						Required:    false,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "remove",
				Description: "remove a subreddit from your subscriptions",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionString{
						Name:        "subreddit",
						Description: "the subreddit to remove",
						Required:    true,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "test",
				Description: "send a test post for a subscribed subreddit immediately",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionString{
						Name:        "subreddit",
						Description: "the subreddit to test, or a post path/link like r/gaming/comments/1sjd8hb",
						Required:    true,
					},
					discord.ApplicationCommandOptionString{
						Name:        "type",
						Description: "the type of posts to send",
						Required:    false,
						Choices:     typeChoices,
					},
					discord.ApplicationCommandOptionString{
						Name:        "format-type",
						Description: "how to format the subreddit posts",
						Required:    false,
						Choices:     formatTypeChoices,
					},
					discord.ApplicationCommandOptionRole{
						Name:        "role",
						Description: "the role to ping when a post is sent",
						Required:    false,
					},
					discord.ApplicationCommandOptionString{
						Name:        "proxy",
						Description: "the proxy to use for the post links such as: https://rxddit.com or https://vxreddit.com",
						Required:    false,
					},
					discord.ApplicationCommandOptionBool{
						Name:        "link-button",
						Description: "whether to include a link button in the post (default: true)",
						Required:    false,
					},
				},
			},
			discord.ApplicationCommandOptionSubCommand{
				Name:        "list",
				Description: "list your subscribed subreddits",
				Options: []discord.ApplicationCommandOption{
					discord.ApplicationCommandOptionChannel{
						Name:        "channel",
						Description: "the channel to list the subreddits for",
						Required:    false,
					},
				},
			},
		},
		DefaultMemberPermissions: omit.NewPtr(discord.PermissionManageGuild),
	},
	discord.SlashCommandCreate{
		Name:        "info",
		Description: "get info about me",
	},
}

func (b *Bot) OnApplicationCommand(event *events.ApplicationCommandInteractionCreate) {
	data := event.SlashCommandInteractionData()
	switch data.CommandName() {
	case "reddit":
		switch *data.SubCommandName {
		case "add":
			b.OnSubredditAdd(data, event)
		case "update":
			b.OnSubredditUpdate(data, event)
		case "remove":
			b.OnSubredditRemove(data, event)
		case "test":
			b.OnSubredditTest(data, event)
		case "list":
			b.OnSubredditList(data, event)
		}
	case "info":
		b.OnInfo(event)
	}
}

func (b *Bot) OnSubredditAdd(data discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) {
	subreddit := data.String("subreddit")
	postType, ok := data.OptString("type")
	if !ok {
		postType = "new"
	}
	formatType, ok := data.OptString("format-type")
	if !ok {
		formatType = "components"
	}
	roleID := data.Snowflake("role")
	proxy := data.String("proxy")
	linkButton, ok := data.OptBool("link-button")
	if !ok {
		linkButton = true
	}

	ok, err := b.db.HasSubscriptionByGuildSubreddit(*event.GuildID(), subreddit)
	if err != nil {
		_ = event.CreateMessage(errorMessage("Failed to check if you are already subscribed to this subreddit: " + err.Error()))
		return
	}
	if ok {
		_ = event.CreateMessage(errorMessage(fmt.Sprintf("You are already subscribed to `r/%s`", subreddit)))
		return
	}

	if err = b.reddit.CheckSubreddit(subreddit); err != nil {
		_ = event.CreateMessage(errorMessage("Invalid subreddit: " + err.Error()))
		return
	}

	if b.cfg.Server.Enabled {
		state := b.randomString(16)
		url := b.discordConfig.AuthCodeURL(state)

		b.states[state] = SetupState{
			Subreddit:   subreddit,
			PostType:    postType,
			FormatType:  FormatType(formatType),
			RoleID:      roleID,
			RedditProxy: proxy,
			LinkButton:  linkButton,
			Interaction: event.ApplicationCommandInteraction,
		}
		_ = event.CreateMessage(discord.NewMessageCreateV2(
			discord.NewContainer(
				discord.NewTextDisplay(fmt.Sprintf("Click the button to add a webhook for %s", formatSubreddit(subreddit, true))),
				discord.NewActionRow(
					discord.NewLinkButton("Add Webhook", url),
				),
			).WithAccentColor(redditColor),
		).WithEphemeral(true))
		return
	}

	webhook, err := b.Client.Rest.CreateWebhook(event.Channel().ID(), discord.WebhookCreate{
		Name:   subreddit,
		Avatar: discord.NewIconRaw(discord.IconTypePNG, b.redditIcon),
	})
	if err != nil {
		_ = event.CreateMessage(errorMessage(fmt.Sprintf("failed to create webhook: %s", err)))
		return
	}

	if _, err = b.Client.Rest.CreateWebhookMessage(webhook.ID(), webhook.Token, webhookInfoMessage(fmt.Sprintf("Added subscription for %s", formatSubreddit(subreddit, true))), rest.CreateWebhookMessageParams{
		Wait: true,
	}); err != nil {
		_ = event.CreateMessage(errorMessage("Failed to send test message to webhook: " + err.Error()))
		return
	}

	if err = b.AddSubscription(Subscription{
		Subreddit:    subreddit,
		Type:         postType,
		FormatType:   FormatType(formatType),
		GuildID:      *event.GuildID(),
		ChannelID:    event.Channel().ID(),
		WebhookID:    webhook.ID(),
		WebhookToken: webhook.Token,
		LinkButton:   linkButton,
	}); err != nil {
		_ = event.CreateMessage(errorMessage("Failed to save subscription to the database: " + err.Error()))
		return
	}

	_ = event.CreateMessage(infoMessage(false, fmt.Sprintf("Subscribed to %s", formatSubreddit(subreddit, true))))
}

func (b *Bot) OnSubredditUpdate(data discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) {
	subreddit := data.String("subreddit")
	postType := data.String("type")
	formatType := FormatType(data.String("format-type"))
	roleID := data.Snowflake("role")
	proxy := data.String("proxy")
	linkButton, linkButtonOk := data.OptBool("link-button")

	sub, err := b.db.GetSubscriptionsByGuildSubreddit(*event.GuildID(), subreddit)
	if errors.Is(err, ErrSubscriptionNotFound) {
		_ = event.CreateMessage(errorMessage(fmt.Sprintf("You are not subscribed to r/%s", subreddit)))
		return
	}
	if err != nil {
		_ = event.CreateMessage(errorMessage("Failed to get subscription from the database: " + err.Error()))
		return
	}

	if postType == "" {
		postType = sub.Type
	}
	if formatType == "" {
		formatType = sub.FormatType
	}
	if roleID == 0 {
		roleID = sub.RoleID
	}
	if proxy == "" {
		proxy = sub.RedditProxy
	}
	if !linkButtonOk {
		linkButton = sub.LinkButton
	}

	if err = b.db.UpdateSubscription(sub.WebhookID, postType, formatType, roleID, proxy, linkButton); err != nil {
		_ = event.CreateMessage(errorMessage("Failed to update subscription: " + err.Error()))
		return
	}

	_ = event.CreateMessage(infoMessage(true, fmt.Sprintf("Updated subscription for %s", formatSubreddit(subreddit, true))))
}

func (b *Bot) OnSubredditRemove(data discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) {
	subreddit := data.String("subreddit")

	if err := b.RemoveSubscriptionByGuildSubreddit(*event.GuildID(), subreddit, fmt.Sprintf("Removed subreddit %s by %s", subreddit, event.User().Tag())); err != nil {
		_ = event.CreateMessage(errorMessage(fmt.Sprintf("Something went wrong: %s", err)))
		return
	}

	_ = event.CreateMessage(infoMessage(true, fmt.Sprintf("Removed subscription for %s", formatSubreddit(subreddit, true))))
}

func (b *Bot) OnSubredditTest(data discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) {
	target := data.String("subreddit")
	subreddit, postID, err := ParseSubredditOrPostTarget(target)
	if err != nil {
		_ = event.CreateMessage(errorMessage("Invalid subreddit target: " + err.Error()))
		return
	}

	// /reddit test intentionally ignores saved subscriptions.
	// It always starts with add-like defaults and applies explicit overrides.
	sub := &Subscription{
		Subreddit:  subreddit,
		Type:       "new",
		FormatType: FormatTypeComponents,
		GuildID:    *event.GuildID(),
		LinkButton: true,
	}

	if postType, ok := data.OptString("type"); ok {
		sub.Type = postType
	}
	if formatType, ok := data.OptString("format-type"); ok {
		sub.FormatType = FormatType(formatType)
	}
	if roleID := data.Snowflake("role"); roleID != 0 {
		sub.RoleID = roleID
	}
	if proxy, ok := data.OptString("proxy"); ok {
		sub.RedditProxy = proxy
	}
	if linkButton, ok := data.OptBool("link-button"); ok {
		sub.LinkButton = linkButton
	}

	var post *RedditPost
	if postID != "" {
		post, err = b.reddit.GetPostByID(postID)
	} else {
		post, err = b.reddit.GetLatestPost(sub.Subreddit, sub.Type)
	}
	if err != nil {
		_ = event.CreateMessage(errorMessage("Failed to fetch latest post from Reddit: " + err.Error()))
		return
	}
	if post == nil {
		message := fmt.Sprintf("No recent posts found for %s", formatSubreddit(sub.Subreddit, true))
		if postID != "" {
			message = fmt.Sprintf("Post not found: `%s`", postID)
		}
		_ = event.CreateMessage(errorMessage(message))
		return
	}

	preview, err := b.buildPostMessageCreate(*sub, *post)
	if err != nil {
		_ = event.CreateMessage(errorMessage("Failed to format test post: " + err.Error()))
		return
	}

	if err = event.CreateMessage(discord.MessageCreate{
		Content:         preview.Content,
		Embeds:          preview.Embeds,
		Components:      preview.Components,
		AllowedMentions: preview.AllowedMentions,
		Flags:           preview.Flags,
	}); err != nil {
		slog.Error("Failed to send test message", slog.Any("err", err))
	}
}

func (b *Bot) OnSubredditList(data discord.SlashCommandInteractionData, event *events.ApplicationCommandInteractionCreate) {
	var (
		subs []Subscription
		err  error
	)

	if channel, ok := data.OptChannel("channel"); ok {
		subs, err = b.db.GetSubscriptionsByChannel(channel.ID)
	} else {
		subs, err = b.db.GetSubscriptionsByGuild(*event.GuildID())
	}
	if err != nil {
		_ = event.CreateMessage(errorMessage(fmt.Sprintf("Something went wrong: %s", err)))
		return
	}

	if len(subs) == 0 {
		_ = event.CreateMessage(infoMessage(true, "You don't have any subscriptions"))
		return
	}

	lines := make([]string, 0, len(subs))
	for _, sub := range subs {
		role := "`none`"
		if sub.RoleID != 0 {
			role = discord.RoleMention(sub.RoleID)
		}
		proxy := "`none`"
		if sub.RedditProxy != "" {
			proxy = fmt.Sprintf("`%s`", sub.RedditProxy)
		}
		linkButton := "enabled"
		if !sub.LinkButton {
			linkButton = "disabled"
		}
		lines = append(lines, fmt.Sprintf("**%s** in %s\n-# type: `%s` · format: `%s` · role: %s · proxy: %s · link button: `%s`",
			formatSubreddit(sub.Subreddit, true),
			discord.ChannelMention(sub.ChannelID),
			cases.Title(language.Und).String(sub.Type),
			sub.FormatType.Name(),
			role,
			proxy,
			linkButton,
		))
	}

	header := fmt.Sprintf("## Subscriptions (%d)", len(subs))
	body := cutString(strings.Join(lines, "\n"), maxTextDisplayLength-len([]rune(header))-1)

	_ = event.CreateMessage(discord.NewMessageCreateV2(
		discord.NewContainer(
			discord.NewTextDisplay(header),
			discord.NewSmallSeparator(),
			discord.NewTextDisplay(body),
		).WithAccentColor(redditColor),
	).WithEphemeral(true).WithAllowedMentions(&discord.AllowedMentions{}))
}

func (b *Bot) OnInfo(event *events.ApplicationCommandInteractionCreate) {
	_ = event.CreateMessage(infoMessage(true,
		"## Reddit Bot\nI send new reddit posts to your Discord channels.",
		"- `/reddit add <subreddit>` add a subreddit\n"+
			"- `/reddit update <subreddit>` change how a subreddit is posted\n"+
			"- `/reddit remove <subreddit>` remove a subreddit\n"+
			"- `/reddit test <subreddit>` preview a post\n"+
			"- `/reddit list` list your subreddits",
		"-# Need help? Check out [GitHub](https://github.com/topi314/Reddit-Discord-Bot)",
	))
}

func (b *Bot) OnDiscordCallback(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	state := query.Get("state")
	code := query.Get("code")

	setupState, ok := b.states[state]
	if !ok {
		http.Error(w, "invalid state", http.StatusBadRequest)
		return
	}
	defer delete(b.states, state)
	token, err := b.discordConfig.Exchange(r.Context(), code)
	if err != nil {
		_, _ = b.Client.Rest.UpdateInteractionResponse(setupState.Interaction.ApplicationID(), setupState.Interaction.Token(), errorUpdate("Error while exchanging code: "+err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	webhookRaw := token.Extra("webhook")
	if webhookRaw == nil {
		err = errors.New("no webhook found in token response")
		_, _ = b.Client.Rest.UpdateInteractionResponse(setupState.Interaction.ApplicationID(), setupState.Interaction.Token(), errorUpdate("Failed to get webhook: "+err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	wh := webhookRaw.(map[string]any)
	webhookID := snowflake.MustParse(wh["id"].(string))
	webhookToken := wh["token"].(string)

	if err = b.AddSubscription(Subscription{
		Subreddit:    setupState.Subreddit,
		Type:         setupState.PostType,
		FormatType:   setupState.FormatType,
		GuildID:      *setupState.Interaction.GuildID(),
		ChannelID:    setupState.Interaction.Channel().ID(),
		WebhookID:    webhookID,
		WebhookToken: webhookToken,
		RoleID:       setupState.RoleID,
		RedditProxy:  setupState.RedditProxy,
		LinkButton:   setupState.LinkButton,
	}); err != nil {
		_, _ = b.Client.Rest.UpdateInteractionResponse(setupState.Interaction.ApplicationID(), setupState.Interaction.Token(), errorUpdate("Failed to save subscription to the database: "+err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if _, err = b.Client.Rest.CreateWebhookMessage(webhookID, webhookToken, webhookInfoMessage(fmt.Sprintf("Added subscription for %s", formatSubreddit(setupState.Subreddit, true))), rest.CreateWebhookMessageParams{
		Wait: true,
	}); err != nil {
		_, _ = b.Client.Rest.UpdateInteractionResponse(setupState.Interaction.ApplicationID(), setupState.Interaction.Token(), errorUpdate("Failed to send test message to webhook: "+err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	delete(b.states, state)
	_, _ = b.Client.Rest.UpdateInteractionResponse(setupState.Interaction.ApplicationID(), setupState.Interaction.Token(), infoUpdate(fmt.Sprintf("Subscribed to %s", formatSubreddit(setupState.Subreddit, true))))
	_, _ = w.Write([]byte("success, you can close this window now"))
}

func formatSubreddit(subreddit string, suppressEmbed bool) string {
	if suppressEmbed {
		return fmt.Sprintf("[`r/%s`](<https://reddit.com/r/%s>)", subreddit, subreddit)
	}
	return fmt.Sprintf("[`r/%s`](https://reddit.com/r/%s)", subreddit, subreddit)
}
