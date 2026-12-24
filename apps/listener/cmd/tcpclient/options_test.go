package main

import (
	"flag"
	"strings"
	"testing"
)

// TestOptions 验证默认调试模式、压测参数约束及 ID 长度边界。
func TestOptions(t *testing.T) {
	parse := func(args ...string) (options, error) {
		return parseOptions(flag.NewFlagSet("tcpclient", flag.ContinueOnError), args)
	}
	if o, err := parse("-id", "dev"); err != nil || o.load || o.id != "dev" {
		t.Fatal(o, err)
	}
	prefix := strings.Repeat("a", 61)
	if o, err := parse("-load", "-id", prefix, "-clients", "10"); err != nil || o.deviceID(10) != prefix+"_10" {
		t.Fatal(o, err)
	}
	for _, args := range [][]string{{"-clients", "1"}, {"-load", "-id", prefix + "a", "-clients", "10"}, {"-load", "-id", "?"}, {"-load", "-rate", "0"}, {"-load", "-clients", "-1"}, {"-load", "-duration", "-1s"}, {"-load", "-heartbeat", "0"}, {"-load", "-heartbeat", "1m"}, {"-load", "-duration", "bad"}} {
		if _, err := parse(args...); err == nil {
			t.Error(args)
		}
	}
}
