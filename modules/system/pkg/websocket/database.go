package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"devinggo/modules/system/pkg/websocket/glob"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/satori/go.uuid"
)

const (
	wsNodes   = "system_runtime_ws_node"
	wsSockets = "system_runtime_ws_socket"
	wsMembers = "system_runtime_ws_member"
	wsEvents  = "system_runtime_ws_event"
	wsLease   = 30 * time.Second
)

func wsTable(ctx context.Context, table string) *gdb.Model {
	return g.DB().Model(table).Ctx(ctx).Master()
}

func activeNodes(ctx context.Context) *gdb.Model {
	return wsTable(ctx, wsNodes).WhereGT("expires_at", time.Now().UnixMilli())
}

func activeSockets(ctx context.Context) *gdb.Model {
	return wsTable(ctx, wsSockets).
		WhereIn("node_id", activeNodes(ctx).Fields("node_id")).
		WhereGT("heartbeat_at", time.Now().Unix()-heartbeatExpirationTime)
}

func activeMembers(ctx context.Context) *gdb.Model {
	return wsTable(ctx, wsMembers).WhereIn("socket_id", activeSockets(ctx).Fields("socket_id"))
}

func wsString(model *gdb.Model, field string) string {
	value, err := model.Value(field)
	if err != nil {
		slog.Error("read WebSocket state", "field", field, "error", err)
	}
	return value.String()
}

func wsStrings(model *gdb.Model, field string) []string {
	values, err := model.Fields(field).Distinct().Array()
	if err != nil {
		slog.Error("list WebSocket state", "field", field, "error", err)
	}
	return gconv.Strings(values)
}

func socketValue(ctx context.Context, socketID, field string) string {
	return wsString(activeSockets(ctx).Where("socket_id", socketID), field)
}

func updateSocket(ctx context.Context, socketID, field string, value any) error {
	_, err := wsTable(ctx, wsSockets).Where("socket_id", socketID).Update(g.Map{field: value})
	return err
}

func insertSocket(ctx context.Context, socketID, node, app string) error {
	_, err := wsTable(ctx, wsSockets).Data(g.Map{
		"socket_id": socketID, "node_id": node, "app_id": app, "user_id": "",
		"heartbeat_at": time.Now().Unix(), "disconnect_until": 0,
	}).Insert()
	return err
}

func deleteSocket(ctx context.Context, socketID string) error {
	_, err := wsTable(ctx, wsSockets).Where("socket_id", socketID).Delete()
	return err
}

func setDatabaseMember(ctx context.Context, socketID, channel, memberID string, memberInfo map[string]any) error {
	body, err := json.Marshal(memberInfo)
	if err != nil {
		return err
	}
	query := wsTable(ctx, wsMembers).Data(g.Map{
		"socket_id": socketID, "channel_name": channel, "member_id": memberID, "member_data": string(body),
	})
	if memberID == "" {
		_, err = query.InsertIgnore()
	} else {
		_, err = query.OnConflict("socket_id", "channel_name").Save()
	}
	return err
}

func databasePresence(ctx context.Context, app, channel string) (map[string]map[string]any, error) {
	query := activeMembers(ctx).Where("channel_name", channel).Where("member_id <> ?", "")
	if app != "" {
		query = query.WhereIn("socket_id", activeSockets(ctx).Where("app_id", app).Fields("socket_id"))
	}
	rows, err := query.Fields("member_id", "member_data").OrderAsc("socket_id").All()
	if err != nil {
		return nil, err
	}
	members := make(map[string]map[string]any, len(rows))
	for _, row := range rows {
		var data map[string]any
		if err := json.Unmarshal(row["member_data"].Bytes(), &data); err != nil {
			return nil, err
		}
		members[row["member_id"].String()] = data
	}
	return members, nil
}

func cleanDatabaseSockets(ctx context.Context) error {
	now := time.Now()
	expired, err := wsTable(ctx, wsNodes).WhereLTE("expires_at", now.UnixMilli()).Fields("node_id").Array()
	if err != nil {
		return err
	}
	for _, node := range expired {
		if err := removeExpiredDatabaseNode(ctx, node.String(), now.UnixMilli()); err != nil {
			return err
		}
	}
	if _, err := wsTable(ctx, wsSockets).WhereLTE("heartbeat_at", now.Unix()-heartbeatExpirationTime).Delete(); err != nil {
		return err
	}
	_, err = wsTable(ctx, wsEvents).WhereLTE("expires_at", now.UnixMilli()).Delete()
	return err
}

type disconnectedMember struct {
	AppID       string
	ChannelName string
	MemberID    string
}

func removeExpiredDatabaseNode(ctx context.Context, node string, cutoff int64) error {
	var members []disconnectedMember
	var removed int64
	err := g.DB().Transaction(ctx, func(_ context.Context, tx gdb.TX) error {
		// Acquire the node row before reading its members. SQLite takes its write lock here.
		lease := tx.Model(wsNodes).Where("node_id", node).WhereLTE("expires_at", cutoff)
		if _, err := lease.Clone().Update(g.Map{"expires_at": gdb.Raw("expires_at")}); err != nil {
			return err
		}
		if err := tx.Model(wsMembers+" m").
			InnerJoin(wsSockets+" s", "s.socket_id = m.socket_id").
			Where("s.node_id", node).Where("m.member_id <> ?", "").
			Fields("s.app_id", "m.channel_name", "m.member_id").Distinct().Scan(&members); err != nil {
			return err
		}
		result, err := lease.Delete()
		if err != nil {
			return err
		}
		removed, err = result.RowsAffected()
		return err
	})
	if err != nil || removed == 0 {
		return err
	}
	for _, member := range members {
		members, err := databasePresence(ctx, member.AppID, member.ChannelName)
		if err != nil {
			glob.WithWsLog().Warning(ctx, "read presence after node expiry:", err)
			continue
		}
		if _, present := members[member.MemberID]; !present {
			BroadcastMemberRemoved(ctx, member.AppID, member.ChannelName, member.MemberID)
		}
	}
	return nil
}

func registerDatabaseNode(ctx context.Context, configuredName string) (string, error) {
	name := uuid.NewV4().String()
	if configuredName != "" {
		runes := []rune(configuredName)
		name = string(runes[:min(len(runes), 48)]) + "-" + name
	}
	_, err := wsTable(ctx, wsNodes).Data(g.Map{"node_id": name, "expires_at": time.Now().Add(wsLease).UnixMilli()}).Insert()
	return name, err
}

func listenDatabaseEvents(ctx context.Context, node string, dispatch func(context.Context, string)) {
	poll := time.NewTicker(200 * time.Millisecond)
	defer poll.Stop()
	renew := time.NewTicker(wsLease / 3)
	defer renew.Stop()
	cleanup := time.NewTicker(10 * time.Second)
	defer cleanup.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-renew.C:
			result, err := wsTable(ctx, wsNodes).Where("node_id", node).Update(g.Map{"expires_at": time.Now().Add(wsLease).UnixMilli()})
			if err == nil {
				var updated int64
				updated, err = result.RowsAffected()
				if err == nil && updated == 0 {
					_, err = wsTable(ctx, wsNodes).Data(g.Map{"node_id": node, "expires_at": time.Now().Add(wsLease).UnixMilli()}).Insert()
					// Sockets removed with the expired lease reconnect and publish fresh membership.
					for _, client := range clientManager.GetClients() {
						_ = client.Socket.Close()
					}
				}
			}
			if err != nil {
				slog.ErrorContext(ctx, "renew WebSocket node", "error", err)
			}
		case <-cleanup.C:
			if err := cleanDatabaseSockets(ctx); err != nil {
				slog.ErrorContext(ctx, "clean WebSocket state", "error", err)
			}
		case <-poll.C:
			if err := drainDatabaseEvents(ctx, node, dispatch); err != nil {
				slog.ErrorContext(ctx, "poll WebSocket events", "error", err)
			}
		}
	}
}

func drainDatabaseEvents(ctx context.Context, node string, dispatch func(context.Context, string)) error {
	events, err := wsTable(ctx, wsEvents).Where("node_id", node).WhereGT("expires_at", time.Now().UnixMilli()).
		OrderAsc("queued_at").OrderAsc("event_id").Limit(100).All()
	if err != nil {
		return err
	}
	for _, event := range events {
		dispatch(ctx, event["payload"].String())
		if _, err := wsTable(ctx, wsEvents).Where("event_id", event["event_id"]).Where("node_id", node).Delete(); err != nil {
			return err
		}
	}
	return nil
}

func publishDatabaseEvent(ctx context.Context, nodes *gdb.Model, message any) error {
	body, err := json.Marshal(message)
	if err != nil {
		return err
	}
	destinations, err := nodes.Fields("node_id").Distinct().Array()
	if err != nil {
		return err
	}
	now := time.Now()
	for _, destination := range destinations {
		node := destination.String()
		// INSERT SELECT rechecks the lease at write time and avoids inserting into a deleted mailbox.
		_, err := g.DB().Exec(ctx, "INSERT INTO "+wsEvents+" (event_id,node_id,payload,queued_at,expires_at) SELECT ?,node_id,?,?,? FROM "+wsNodes+" WHERE node_id=? AND expires_at>?",
			uuid.NewV4().String(), string(body), now.UnixMilli(), now.Add(time.Minute).UnixMilli(), node, now.UnixMilli())
		if err != nil {
			return fmt.Errorf("publish WebSocket event to %s: %w", node, err)
		}
	}
	return nil
}
