package tg

import (
	"context"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

type privacyKey struct {
	key   string
	input tg.InputPrivacyKeyClass
}

var privacyKeys = []privacyKey{
	{"last_seen", &tg.InputPrivacyKeyStatusTimestamp{}},
	{"profile_photo", &tg.InputPrivacyKeyProfilePhoto{}},
	{"calls", &tg.InputPrivacyKeyPhoneCall{}},
	{"phone_number", &tg.InputPrivacyKeyPhoneNumber{}},
	{"groups", &tg.InputPrivacyKeyChatInvite{}},
	{"voice_messages", &tg.InputPrivacyKeyVoiceMessages{}},
	{"forwards", &tg.InputPrivacyKeyForwards{}},
}

func (c *Client) LoadPrivacy() ([]model.PrivacySetting, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out := make([]model.PrivacySetting, 0, len(privacyKeys))
	for _, key := range privacyKeys {
		raw, err := c.api.AccountGetPrivacy(ctx, key.input)
		if err != nil {
			return nil, err
		}
		out = append(out, model.PrivacySetting{
			Key:   key.key,
			Value: privacyValue(raw.Rules),
		})
	}
	return out, nil
}

func (c *Client) SetPrivacy(key, value string) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	input := privacyKeyInput(key)
	if input == nil {
		return errString("unknown privacy key")
	}
	rule := privacyRuleInput(value)
	if rule == nil {
		return errString("unknown privacy value")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.AccountSetPrivacy(ctx, &tg.AccountSetPrivacyRequest{
		Key:   input,
		Rules: []tg.InputPrivacyRuleClass{rule},
	})
	return err
}

func privacyKeyInput(key string) tg.InputPrivacyKeyClass {
	for _, item := range privacyKeys {
		if item.key == key {
			return item.input
		}
	}
	return nil
}

func privacyValue(rules []tg.PrivacyRuleClass) string {
	for _, raw := range rules {
		switch raw.(type) {
		case *tg.PrivacyValueAllowAll:
			return "everybody"
		case *tg.PrivacyValueAllowContacts:
			return "contacts"
		case *tg.PrivacyValueDisallowAll:
			return "nobody"
		}
	}
	return "custom"
}

func privacyRuleInput(value string) tg.InputPrivacyRuleClass {
	switch value {
	case "everybody":
		return &tg.InputPrivacyValueAllowAll{}
	case "contacts":
		return &tg.InputPrivacyValueAllowContacts{}
	case "nobody":
		return &tg.InputPrivacyValueDisallowAll{}
	default:
		return nil
	}
}
