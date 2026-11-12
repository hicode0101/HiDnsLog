package services

import "testing"

// TestMaskDsn DSN 脱敏：密码段替换为 ****，无密码形态原样返回
func TestMaskDsn(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"root:123456@tcp(127.0.0.1:3306)/hidns?charset=utf8mb4", "root:****@tcp(127.0.0.1:3306)/hidns?charset=utf8mb4"},
		{"postgres://user:pass@127.0.0.1:5432/hidns?sslmode=disable", "postgres:****@127.0.0.1:5432/hidns?sslmode=disable"},
		{"data/hidns.db", "data/hidns.db"},
		{"no-password@tcp(127.0.0.1:3306)/hidns", "no-password@tcp(127.0.0.1:3306)/hidns"},
		{"user:pass-no-host", "user:pass-no-host"},
	}
	for _, c := range cases {
		if got := maskDsn(c.in); got != c.want {
			t.Fatalf("maskDsn(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestNormalizedDbType 类型归一化：空值/未知值/大小写混写统一回 sqlite，双写 postgresql 等价 postgres
func TestNormalizedDbType(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", DbTypeSQLite},
		{"sqlite", DbTypeSQLite},
		{"MySQL", DbTypeMySQL},
		{" mysql ", DbTypeMySQL},
		{"postgres", DbTypePostgres},
		{"PostgreSQL", DbTypePostgres},
		{"oracle", DbTypeSQLite},
	}
	for _, c := range cases {
		ConfigS.DbType = c.in
		if got := DbS.NormalizedDbType(); got != c.want {
			t.Fatalf("NormalizedDbType(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
