package svc

import (
	"testing"

	"micro-service-template/apps/listener/internal/config"
)

// TestMetricsOnce 验证多个服务上下文可共享默认注册表，不重复注册。
func TestMetricsOnce(t *testing.T) {
	for range 2 {
		NewServiceContext(config.Config{})
	}
}
