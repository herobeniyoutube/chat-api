package config

import (
	"testing"
)

func TestBuildPostgresUrl(t *testing.T) {
	t.Setenv("db_host", "127.0.0.1")
	t.Setenv("db_port", "5432")
	t.Setenv("db_user", "test_user")
	t.Setenv("db_name", "test_db")
	t.Setenv("db_pass", "secret")
	t.Setenv("go_env", "")

	got := BuildPostgresUrl()
	want := "host=127.0.0.1 port=5432 user=test_user dbname=test_db password=secret sslmode=disable"
	if got != want {
		t.Fatalf("unexpected env:\nwant: %s\ngot:  %s", want, got)
	}
}
