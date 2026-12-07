package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gogf/gf/v2/container/gmap"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gsession"
)

const sessionTable = "system_runtime_session"

type DatabaseSession struct{}

var _ gsession.Storage = DatabaseSession{}

func (DatabaseSession) New(context.Context, time.Duration) (string, error) {
	return "", nil
}

func (s DatabaseSession) Get(ctx context.Context, sessionID, key string) (any, error) {
	data, err := s.Data(ctx, sessionID)
	return data[key], err
}

func (s DatabaseSession) GetSize(ctx context.Context, sessionID string) (int, error) {
	data, err := s.Data(ctx, sessionID)
	return len(data), err
}

func (DatabaseSession) Data(ctx context.Context, sessionID string) (map[string]any, error) {
	value, err := g.DB().Model(sessionTable).Ctx(ctx).Master().Where("session_id", sessionID).
		WhereGT("expires_at", time.Now().UnixMilli()).Value("session_data")
	if err != nil || value.IsNil() {
		return nil, err
	}
	var data map[string]any
	err = json.Unmarshal(value.Bytes(), &data)
	return data, err
}

func (s DatabaseSession) Set(ctx context.Context, sessionID, key string, value any, ttl time.Duration) error {
	return s.SetMap(ctx, sessionID, map[string]any{key: value}, ttl)
}

func (s DatabaseSession) SetMap(ctx context.Context, sessionID string, values map[string]any, ttl time.Duration) error {
	data, err := s.Data(ctx, sessionID)
	if err != nil {
		return err
	}
	if data == nil {
		data = make(map[string]any)
	}
	for key, value := range values {
		data[key] = value
	}
	return s.SetSession(ctx, sessionID, gmap.NewStrAnyMapFrom(data), ttl)
}

func (s DatabaseSession) Remove(ctx context.Context, sessionID, key string) error {
	data, err := s.Data(ctx, sessionID)
	if err != nil || data == nil {
		return err
	}
	delete(data, key)
	body, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = g.DB().Model(sessionTable).Ctx(ctx).Where("session_id", sessionID).
		WhereGT("expires_at", time.Now().UnixMilli()).Update(g.Map{"session_data": string(body)})
	return err
}

func (DatabaseSession) RemoveAll(ctx context.Context, sessionID string) error {
	_, err := g.DB().Model(sessionTable).Ctx(ctx).Where("session_id", sessionID).Delete()
	return err
}

func (s DatabaseSession) GetSession(ctx context.Context, sessionID string, ttl time.Duration) (*gmap.StrAnyMap, error) {
	data, err := s.Data(ctx, sessionID)
	if err != nil || data == nil {
		return nil, err
	}
	return gmap.NewStrAnyMapFrom(data, true), nil
}

func (DatabaseSession) SetSession(ctx context.Context, sessionID string, data *gmap.StrAnyMap, ttl time.Duration) error {
	body, err := json.Marshal(data.Map())
	if err != nil {
		return err
	}
	_, err = g.DB().Model(sessionTable).Ctx(ctx).Data(g.Map{
		"session_id": sessionID, "session_data": string(body), "expires_at": time.Now().Add(ttl).UnixMilli(),
	}).OnConflict("session_id").Save()
	return err
}

func (DatabaseSession) UpdateTTL(ctx context.Context, sessionID string, ttl time.Duration) error {
	now := time.Now()
	_, err := g.DB().Model(sessionTable).Ctx(ctx).Where("session_id", sessionID).
		WhereGT("expires_at", now.UnixMilli()).Update(g.Map{"expires_at": now.Add(ttl).UnixMilli()})
	return err
}
