package store

import (
	"context"
	"testing"

	"go03-volunteer-activity/internal/model"
)

// TestUpdateUserSkillsAreDetachedFromCaller 验证 UpdateUser 在写入边界深拷贝 Skills，
// 断开调用方切片与存储层持久化状态之间的底层数组共享。
//
// 回归场景：UpdateProfile 此前直接 actor.Skills = req.Skills 后调用 UpdateUser，
// 存储层 m.users[u.ID] = u 只复制了 User 结构体值，Skills 切片头仍指向 req.Skills
// 的底层数组。接口返回成功后调用方继续修改原请求里的技能数组，会直接改写已持久化的
// 状态，等于绕过更新接口污染数据库。本测试在存储边界复现这一共享并断言修复后二者隔离。
func TestUpdateUserSkillsAreDetachedFromCaller(t *testing.T) {
	st := NewMemoryStore(nil, nil)
	ctx := context.Background()

	u, err := st.CreateUser(ctx, model.User{
		Username:    "alice",
		DisplayName: "Alice",
		Role:        model.RoleVolunteer,
		Status:      model.UserActive,
		Skills:      []string{"环保", "沟通"},
	})
	if err != nil {
		t.Fatal(err)
	}

	// 调用方持有请求中的技能切片（模拟 UpdateProfile 的 req.Skills）。
	reqSkills := []string{"环保", "沟通", "急救"}
	u.Skills = reqSkills
	if _, err := st.UpdateUser(ctx, u); err != nil {
		t.Fatal(err)
	}

	// 接口返回成功后，调用方继续复用并修改原请求里的技能数组。
	reqSkills[0] = "被篡改"
	reqSkills = append(reqSkills, "新增项")

	// 重新读取持久化状态：保存时的快照不应随调用方的后续修改而变化。
	stored, err := st.GetUserByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"环保", "沟通", "急救"}
	if len(stored.Skills) != len(want) {
		t.Fatalf("stored skills=%v; want %v (caller mutation leaked into store)", stored.Skills, want)
	}
	for i := range want {
		if stored.Skills[i] != want[i] {
			t.Fatalf("stored skills=%v; want %v (caller mutation leaked into store)", stored.Skills, want)
		}
	}
}

// TestCreateUserSkillsAreDetachedFromCaller 验证 CreateUser 同样在写入边界深拷贝 Skills，
// 与 UpdateUser 的边界处理保持一致，避免创建路径残留同样的切片共享隐患。
func TestCreateUserSkillsAreDetachedFromCaller(t *testing.T) {
	st := NewMemoryStore(nil, nil)
	ctx := context.Background()

	reqSkills := []string{"环保", "沟通"}
	u, err := st.CreateUser(ctx, model.User{
		Username:    "bob",
		DisplayName: "Bob",
		Role:        model.RoleVolunteer,
		Status:      model.UserActive,
		Skills:      reqSkills,
	})
	if err != nil {
		t.Fatal(err)
	}

	// 调用方在创建后继续修改原切片。
	reqSkills[0] = "被篡改"
	reqSkills = append(reqSkills, "新增项")

	// 返回值与存储层都不应受影响。
	if u.Skills[0] != "环保" {
		t.Fatalf("returned skills=%v; want first element 环保", u.Skills)
	}
	stored, err := st.GetUserByID(ctx, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"环保", "沟通"}
	if len(stored.Skills) != len(want) {
		t.Fatalf("stored skills=%v; want %v (caller mutation leaked into store)", stored.Skills, want)
	}
	for i := range want {
		if stored.Skills[i] != want[i] {
			t.Fatalf("stored skills=%v; want %v (caller mutation leaked into store)", stored.Skills, want)
		}
	}
}
