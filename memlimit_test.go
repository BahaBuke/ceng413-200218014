package main

import (
	"errors"
	"testing"
)

func TestMemoryLimit(t *testing.T) {
	files := func(m map[string]string) func(string) ([]byte, error) {
		return func(p string) ([]byte, error) {
			if v, ok := m[p]; ok {
				return []byte(v), nil
			}
			return nil, errors.New("missing")
		}
	}
	noEnv := func(string) string { return "" }
	cases := []struct {
		name  string
		env   func(string) string
		files map[string]string
		want  int64
		ok    bool
	}{
		{"cgroup v2", noEnv, map[string]string{"/sys/fs/cgroup/memory.max": "367001600\n"}, 367001600 / 100 * 80, true},
		{"cgroup v1", noEnv, map[string]string{"/sys/fs/cgroup/memory/memory.limit_in_bytes": "1048576000"}, 838860800, true},
		{"no limit", noEnv, map[string]string{"/sys/fs/cgroup/memory.max": "max\n"}, 0, false},
		{"v1 unlimited", noEnv, map[string]string{"/sys/fs/cgroup/memory/memory.limit_in_bytes": "9223372036854771712"}, 0, false},
		{"no cgroup", noEnv, nil, 0, false},
		{"GOMEMLIMIT wins", func(k string) string {
			if k == "GOMEMLIMIT" {
				return "200MiB"
			}
			return ""
		}, map[string]string{"/sys/fs/cgroup/memory.max": "367001600"}, 0, false},
	}
	for _, c := range cases {
		got, ok := memoryLimit(c.env, files(c.files))
		if got != c.want || ok != c.ok {
			t.Fatalf("%s: got %d %t, want %d %t", c.name, got, ok, c.want, c.ok)
		}
	}
	applyMemoryLimit()
}
