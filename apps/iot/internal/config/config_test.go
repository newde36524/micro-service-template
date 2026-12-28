package config

import (
	"testing"

	"github.com/zeromicro/go-zero/core/conf"
)

// TestConfig 校验实际配置与保障串行提交所需的限制。
func TestConfig(t *testing.T) {
	var c Config
	if err := conf.Load("../../etc/iot.yaml", &c); err != nil {
		t.Fatal(err)
	}
	if c.Validate() != nil || c.Topic != "listener-topic" || c.Group != "iot" || c.Offset != "first" || c.DevServer.Port != 6067 || c.SysRPC.Target != "127.0.0.1:18080" {
		t.Fatalf("unexpected config: %v", c.Validate())
	}
	for _, change := range []func(*Config){
		func(c *Config) { c.Conns++ }, func(c *Config) { c.Consumers++ }, func(c *Config) { c.Processors++ }, func(c *Config) { c.ForceCommit = true }, func(c *Config) { c.CommitInOrder = true },
	} {
		invalid := c
		change(&invalid)
		if invalid.Validate() == nil {
			t.Fatal("accepted unsafe queue configuration")
		}
	}
}
