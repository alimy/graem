package tg

import (
	"context"
	"net/url"
	"strings"
	"time"

	"github.com/gotd/td/tg"

	"github.com/alimy/graem/internal/model"
)

func businessSlug(link string) string {
	link = strings.TrimSpace(link)
	if link == "" {
		return ""
	}
	if u, err := url.Parse(link); err == nil {
		if slug := strings.TrimSpace(u.Query().Get("slug")); slug != "" {
			return slug
		}
		path := strings.Trim(u.Path, "/")
		if i := strings.LastIndexByte(path, '/'); i >= 0 {
			path = path[i+1:]
		}
		if path != "" {
			return path
		}
	}
	if i := strings.LastIndexByte(link, '/'); i >= 0 {
		return link[i+1:]
	}
	return link
}

func businessLinkFromTG(link tg.BusinessChatLink) model.BusinessLink {
	entry := model.BusinessLink{
		Link:    link.Link,
		Slug:    businessSlug(link.Link),
		Message: link.Message,
		Views:   link.Views,
	}
	if title, ok := link.GetTitle(); ok {
		entry.Title = title
	}
	return entry
}

func (c *Client) LoadBusinessLinks() ([]model.BusinessLink, error) {
	if !c.ready.Load() {
		return nil, errString("telegram client is not ready")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	res, err := c.api.AccountGetBusinessChatLinks(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.BusinessLink, 0, len(res.Links))
	for _, link := range res.Links {
		out = append(out, businessLinkFromTG(link))
	}
	return out, nil
}

func (c *Client) CreateBusinessLink(message, title string) (model.BusinessLink, error) {
	if !c.ready.Load() {
		return model.BusinessLink{}, errString("telegram client is not ready")
	}
	message = strings.TrimSpace(message)
	if message == "" {
		return model.BusinessLink{}, errString("message is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	input := tg.InputBusinessChatLink{Message: message}
	if strings.TrimSpace(title) != "" {
		input.SetTitle(strings.TrimSpace(title))
	}
	res, err := c.api.AccountCreateBusinessChatLink(ctx, input)
	if err != nil {
		return model.BusinessLink{}, err
	}
	if res == nil {
		return model.BusinessLink{}, errString("business link was not created")
	}
	return businessLinkFromTG(*res), nil
}

func (c *Client) DeleteBusinessLink(link string) error {
	if !c.ready.Load() {
		return errString("telegram client is not ready")
	}
	slug := businessSlug(link)
	if slug == "" {
		return errString("business link is empty")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	_, err := c.api.AccountDeleteBusinessChatLink(ctx, slug)
	return err
}
