package redditbot

import (
	"github.com/disgoorg/disgo/discord"
)

const (
	errorColor = 0xed4245

	// maxTextDisplayLength is the total amount of text a components v2 message can hold.
	maxTextDisplayLength = 4000
)

// textContainer builds a components v2 container with one text display per text, using the given accent color.
func textContainer(color int, texts ...string) discord.ContainerComponent {
	components := make([]discord.ContainerSubComponent, 0, len(texts))
	for _, text := range texts {
		components = append(components, discord.NewTextDisplay(text))
	}
	return discord.NewContainer(components...).WithAccentColor(color)
}

// infoMessage returns a components v2 message with the given texts in a reddit colored container.
func infoMessage(ephemeral bool, texts ...string) discord.MessageCreate {
	return discord.NewMessageCreateV2(textContainer(redditColor, texts...)).
		WithEphemeral(ephemeral).
		WithAllowedMentions(&discord.AllowedMentions{})
}

// errorMessage returns an ephemeral components v2 message with the given texts in a red container.
func errorMessage(texts ...string) discord.MessageCreate {
	return discord.NewMessageCreateV2(textContainer(errorColor, texts...)).
		WithEphemeral(true).
		WithAllowedMentions(&discord.AllowedMentions{})
}

// infoUpdate replaces the components of an existing components v2 message with a reddit colored container.
func infoUpdate(texts ...string) discord.MessageUpdate {
	return discord.MessageUpdate{
		Components:      &[]discord.LayoutComponent{textContainer(redditColor, texts...)},
		AllowedMentions: &discord.AllowedMentions{},
	}
}

// errorUpdate replaces the components of an existing components v2 message with a red container.
func errorUpdate(texts ...string) discord.MessageUpdate {
	return discord.MessageUpdate{
		Components:      &[]discord.LayoutComponent{textContainer(errorColor, texts...)},
		AllowedMentions: &discord.AllowedMentions{},
	}
}

// webhookInfoMessage returns a components v2 webhook message with the given texts in a reddit colored container.
func webhookInfoMessage(texts ...string) discord.WebhookMessageCreate {
	return discord.NewWebhookMessageCreateV2(textContainer(redditColor, texts...)).
		WithAllowedMentions(&discord.AllowedMentions{})
}
