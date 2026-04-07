package config

import "testing"

func TestRouteMap(t *testing.T) {
	cfg := Config{Routes: "a=x,b=y,bad,=no,k="}
	m := cfg.RouteMap()
	if len(m) != 2 {
		t.Fatalf("len=%d", len(m))
	}
	if m["a"] != "x" || m["b"] != "y" {
		t.Fatalf("map=%v", m)
	}
}
