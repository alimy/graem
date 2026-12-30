package tg

import (
	"context"
	"time"

	"github.com/alimy/graem/internal/model"
	"github.com/gotd/td/tg"
)

func (c *Client) PressBotButton(peer *model.Peer, msgID int, data []byte) (string, string, error) {
	if !c.ready.Load() || peer == nil || msgID <= 0 {
		return "", "", errString("button is unavailable")
	}
	input, err := inputPeer(peer)
	if err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	req := &tg.MessagesGetBotCallbackAnswerRequest{
		Peer:  input,
		MsgID: msgID,
	}
	if len(data) > 0 {
		req.SetData(data)
	}
	res, err := c.api.MessagesGetBotCallbackAnswer(ctx, req)
	if err != nil {
		return "", "", err
	}
	if res == nil {
		return "", "", nil
	}
	message, _ := res.GetMessage()
	url, _ := res.GetURL()
	return message, url, nil
}
