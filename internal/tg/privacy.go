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
	{"p2p_calls", &tg.InputPrivacyKeyPhoneP2P{}},
	{"added_by_phone", &tg.InputPrivacyKeyAddedByPhone{}},
	{"bio", &tg.InputPrivacyKeyAbout{}},
	{"birthday", &tg.InputPrivacyKeyBirthday{}},
	{"saved_music", &tg.InputPrivacyKeySavedMusic{}},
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
		users := make(map[int64]model.PrivacyUser, len(raw.Users))
		for _, rawUser := range raw.Users {
			if user, ok := rawUser.(*tg.User); ok {
				title := ""
				if peer := peerFromUser(user); peer != nil {
					title = peer.DisplayName()
				}
				users[user.ID] = model.PrivacyUser{
					ID:         user.ID,
					AccessHash: user.AccessHash,
					Title:      title,
				}
			}
		}
		allow, disallow := privacyExceptions(raw.Rules, users)
		out = append(out, model.PrivacySetting{
			Key:      key.key,
			Value:    privacyValue(raw.Rules),
			Allow:    allow,
			Disallow: disallow,
		})
	}
	return out, nil
}

func (c *Client) SetPrivacy(key, value string, allow, disallow []model.PrivacyUser) error {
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
	rules := []tg.InputPrivacyRuleClass{rule}
	if len(allow) > 0 {
		rules = append(rules, &tg.InputPrivacyValueAllowUsers{Users: privacyInputUsers(allow)})
	}
	if len(disallow) > 0 {
		rules = append(rules, &tg.InputPrivacyValueDisallowUsers{Users: privacyInputUsers(disallow)})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	_, err := c.api.AccountSetPrivacy(ctx, &tg.AccountSetPrivacyRequest{
		Key:   input,
		Rules: rules,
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

func privacyExceptions(rules []tg.PrivacyRuleClass, users map[int64]model.PrivacyUser) (allow, disallow []model.PrivacyUser) {
	for _, raw := range rules {
		switch rule := raw.(type) {
		case *tg.PrivacyValueAllowUsers:
			for _, id := range rule.Users {
				if user, ok := users[id]; ok {
					allow = append(allow, user)
				} else {
					allow = append(allow, model.PrivacyUser{ID: id})
				}
			}
		case *tg.PrivacyValueDisallowUsers:
			for _, id := range rule.Users {
				if user, ok := users[id]; ok {
					disallow = append(disallow, user)
				} else {
					disallow = append(disallow, model.PrivacyUser{ID: id})
				}
			}
		}
	}
	return allow, disallow
}

func privacyInputUsers(users []model.PrivacyUser) []tg.InputUserClass {
	out := make([]tg.InputUserClass, 0, len(users))
	for _, user := range users {
		if user.ID == 0 || user.AccessHash == 0 {
			continue
		}
		out = append(out, &tg.InputUser{UserID: user.ID, AccessHash: user.AccessHash})
	}
	return out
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
