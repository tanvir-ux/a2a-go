// Copyright 2026 The A2A Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package a2asrv

import (
	"context"
	"errors"
	"testing"

	"github.com/a2aproject/a2a-go/v2/a2a"
	"github.com/a2aproject/a2a-go/v2/a2asrv/taskstore"
)

func taskStoreTestContext(tenant, name string) context.Context {
	ctx, cc := NewCallContext(context.Background(), NewServiceParams(nil))
	cc.tenant = tenant
	cc.User = NewAuthenticatedUser(name, nil)
	return ctx
}

func TestNewTaskStoreAuthenticatorTenants(t *testing.T) {
	authenticate := NewTaskStoreAuthenticator()
	cases := []struct {
		tenant string
		name   string
	}{
		{"tenant-a", "alice"},
		{"tenant-b", "alice"},
		{"tenant-a", "bob"},
		{"a:b", "c"},
		{"a", "b:c"},
		{"", "alice"},
		{"", "tenant-a:alice"},
		{"", "tenant:8:tenant-a:alice"},
		{"", "user:tenant:8:tenant-a:alice"},
	}
	seen := make(map[string]int)
	for i, tc := range cases {
		owner, err := authenticate(taskStoreTestContext(tc.tenant, tc.name))
		if err != nil {
			t.Fatalf("case %d: %v", i, err)
		}
		if owner == "" {
			t.Fatalf("case %d: empty owner", i)
		}
		if prev, ok := seen[owner]; ok {
			t.Errorf("cases %d (%q, %q) and %d (%q, %q) share owner %q", prev, cases[prev].tenant, cases[prev].name, i, tc.tenant, tc.name, owner)
		}
		seen[owner] = i
		again, err := authenticate(taskStoreTestContext(tc.tenant, tc.name))
		if err != nil || again != owner {
			t.Errorf("case %d: unstable owner %q, %v; want %q", i, again, err, owner)
		}
	}
}

func TestNewTaskStoreAuthenticatorCompatibility(t *testing.T) {
	authenticate := NewTaskStoreAuthenticator()
	for _, tc := range []struct {
		tenant string
		name   string
		want   string
	}{
		{"", "alice", "alice"},
		{"", "a:b", "a:b"},
		{"", "", ""},
		{"tenant-a", "", ""},
	} {
		got, err := authenticate(taskStoreTestContext(tc.tenant, tc.name))
		if err != nil || got != tc.want {
			t.Errorf("tenant %q, user %q: got %q, %v; want %q", tc.tenant, tc.name, got, err, tc.want)
		}
	}
	if _, err := authenticate(context.Background()); !errors.Is(err, a2a.ErrUnauthenticated) {
		t.Errorf("missing call context: got %v, want %v", err, a2a.ErrUnauthenticated)
	}
}

func TestNewTaskStoreAuthenticatorIsolatesStoredTasks(t *testing.T) {
	store := taskstore.NewInMemory(&taskstore.InMemoryStoreConfig{Authenticator: NewTaskStoreAuthenticator()})
	owner := taskStoreTestContext("tenant-a", "alice")
	other := taskStoreTestContext("tenant-b", "alice")
	task := &a2a.Task{ID: "task-1", Status: a2a.TaskStatus{State: a2a.TaskStateSubmitted}}
	if _, err := store.Create(owner, task); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get(owner, task.ID); err != nil {
		t.Fatalf("owner cannot read task: %v", err)
	}
	if _, err := store.Get(other, task.ID); !errors.Is(err, a2a.ErrTaskNotFound) {
		t.Errorf("same user name in another tenant: got %v, want %v", err, a2a.ErrTaskNotFound)
	}
}
