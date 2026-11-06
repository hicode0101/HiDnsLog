package services

import (
	"testing"
	"time"

	gocache "github.com/hicode0101/go-cache"
)

// TestLoginFailLockout 登录失败锁定策略单元测试：
// 10 次失败触发 1 小时锁定；锁定过期后首次失败重置计数重新累计；成功登录清空
func TestLoginFailLockout(t *testing.T) {
	cache := &CacheService{}
	cache.Init()

	const user = "tester"

	//连续失败 9 次：未锁定，剩余 1 次机会
	for i := 1; i <= LoginMaxFail-1; i++ {
		cache.RecordLoginFail(user, "1.2.3.4")
		if locked, _ := cache.CheckLoginLocked(user); locked {
			t.Fatalf("locked too early at fail %d", i)
		}
	}
	if left := cache.RemainingLoginAttempts(user); left != 1 {
		t.Fatalf("remaining = %d, want 1", left)
	}

	//第 10 次失败：立即锁定约 1 小时
	cache.RecordLoginFail(user, "1.2.3.4")
	locked, leftMs := cache.CheckLoginLocked(user)
	if !locked {
		t.Fatal("not locked after reaching max failures")
	}
	if leftMs < (59*time.Minute).Milliseconds() || leftMs > time.Hour.Milliseconds() {
		t.Fatalf("lock window = %d ms, want ~1h", leftMs)
	}

	//锁定过期（手工拨回 LockedUntil 模拟等待 1 小时）后首次失败：
	//计数应重置后重新累计，而不是残留满额计数导致一次失败就再锁
	entry, _ := cache.LoginFail.Get(user)
	entry.LockedUntil = time.Now().Add(-time.Minute)
	cache.LoginFail.Set(user, entry, gocache.WithTTL(time.Hour))
	cache.RecordLoginFail(user, "1.2.3.4")
	if locked, _ := cache.CheckLoginLocked(user); locked {
		t.Fatal("re-locked immediately after lock expiry")
	}
	if left := cache.RemainingLoginAttempts(user); left != LoginMaxFail-1 {
		t.Fatalf("after expiry reset remaining = %d, want %d", left, LoginMaxFail-1)
	}

	//清空（对应登录成功路径）后恢复满额可尝试次数
	cache.ClearLoginFail(user)
	if left := cache.RemainingLoginAttempts(user); left != LoginMaxFail {
		t.Fatalf("after clear remaining = %d, want %d", left, LoginMaxFail)
	}
}
