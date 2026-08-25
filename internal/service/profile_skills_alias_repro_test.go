package service

import (
	"context"
	"testing"
	"time"

	"go03-volunteer-activity/internal/auth"
	"go03-volunteer-activity/internal/model"
	"go03-volunteer-activity/internal/store"
)

func TestProfileUpdateDoesNotRetainCallerSkillsSlice(t *testing.T) {
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)
	st := store.NewMemoryStore(nil, nil)
	hasher := auth.NewPasswordHasher()
	svc := NewServices(st, hasher, auth.NewSessionManager(time.Hour), fakeClock{t: now}, 3)
	actor := mustUser(t, st, hasher, "skills-vol", "pass123", model.RoleVolunteer)
	ctx := context.Background()
	req := model.UpdateProfileRequest{DisplayName: "技能志愿者", Age: 20, Skills: []string{"急救"}}
	if _, err := svc.User.UpdateProfile(ctx, actor, req); err != nil {
		t.Fatal(err)
	}

	// HTTP 解码得到的请求切片在服务返回后属于调用方；修改它不应反向污染已持久化资料。
	req.Skills[0] = "恶意篡改"
	got, err := svc.User.Get(ctx, actor.ID)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("request_skill=%q persisted_skill=%q", req.Skills[0], got.Skills[0])
	if len(got.Skills) != 1 || got.Skills[0] != "急救" {
		t.Fatalf("persisted skills changed through caller slice: %v; want [急救]", got.Skills)
	}
}
