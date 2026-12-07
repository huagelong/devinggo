// Package websocket
// @Link  https://github.com/huagelong/devinggo
// @Copyright  Copyright (c) 2024 devinggo
// @Author  Kai <hpuwang@gmail.com>
// @License  https://github.com/huagelong/devinggo/blob/main/LICENSE

package websocket

import (
	"context"

	"devinggo/modules/system/pkg/redispubsub"
	"devinggo/modules/system/pkg/utils"
	"devinggo/modules/system/pkg/websocket/glob"

	"github.com/gogf/gf/v2/encoding/gjson"
)

type sPubSub struct {
	PubSub *redispubsub.PubSub
}

func NewPubSub() *sPubSub {
	pubsub := redispubsub.New(redispubsub.WithRedisGroup("websocket"), redispubsub.WithLoggerName("ws"))
	//defer pubsub.Close()
	return &sPubSub{PubSub: pubsub}
}

func (s *sPubSub) SubscribeMessage(ctx context.Context, serverName string) (err error) {
	err = s.PubSub.Subscribe(ctx, serverName)
	if err != nil {
		return
	}
	utils.SafeGo(ctx, func(ctx context.Context) {
		func() {
			for {
				select {
				case msg := <-s.PubSub.Messages():
					if msg == nil {
						return
					}
					dispatchWebSocketEvent(ctx, msg.Payload)
				case <-ctx.Done():
					return
				case <-s.PubSub.Unsubscribe():
					glob.WithWsLog().Debug(ctx, "SubscribeMessage unsubscribe")
					return
				}
			}
		}()
	})
	return
}

func (s *sPubSub) PublishMessage(ctx context.Context, serverName string, msg string) error {
	return s.PubSub.Publish(ctx, serverName, msg)
}

func dispatchWebSocketEvent(ctx context.Context, payload string) {
	j := gjson.New(payload)
	var err error
	switch {
	case j.Contains("topic"):
		var event TopicWResponse
		if err = j.Scan(&event); err == nil && event.PusherResponse != nil {
			SendToChannelWithExclude(event.AppID, event.Topic, event.PusherResponse, event.ExcludeSocketID)
		}
	case j.Contains("broadcast"):
		var event BroadcastWResponse
		if err = j.Scan(&event); err == nil && event.PusherResponse != nil {
			SendToAll(event.PusherResponse)
		}
	case j.Contains("socketId") && j.Contains("pusherResponse"):
		var event ClientIdWResponse
		if err = j.Scan(&event); err == nil && event.PusherResponse != nil {
			SendToSocketID(event.SocketID, event.PusherResponse)
		}
	case j.Contains("socketId"):
		var event TopicTerminateConnection
		if err = j.Scan(&event); err == nil && event.SocketID != "" {
			TerminateLocalClient(event.SocketID)
		}
	}
	if err != nil {
		glob.WithWsLog().Warning(ctx, "decode WebSocket event:", err)
	}
}
