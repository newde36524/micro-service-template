# VERSION

.PHONY: init amend force-with-lease rebase swagger model migrate-diff gen_api docker_base_dev docker_grafana

init:
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.6.2
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
	go install github.com/zeromicro/go-zero/tools/goctl@latest

# 暂存修改后执行：make amend
amend:
	bash script/amend.sh

# 本地提交覆盖远程仓库：make force-with-lease
force-with-lease:
	bash script/force-with-lease.sh

# Quote arguments so paths with spaces reach the scripts intact.
quote = '$(subst ','"'"',$(1))'

# 同步目标分支并追加当前分支的提交：make rebase TARGETBRANCH=main
rebase:
	bash script/rebase.sh $(call quote,$(TARGETBRANCH))

# 默认端口 12330：make swagger API=apps/client/api/client.api
# 指定端口：make swagger API=apps/client/api/client.api PORT=12331
swagger:
	bash script/swagger.sh $(if $(strip $(PORT)),-p $(call quote,$(PORT))) $(if $(strip $(API)),$(call quote,$(API)))

# 默认输出到 ./internal/model：make model TABLE=demo_user
# 指定输出目录：make model TABLE=demo_user DIR=./internal/model
# 指定连接和模板：make model TABLE=demo_user DIR=./internal/model URL='root:abc123456@tcp(127.0.0.1:13306)/dev' TEMPLATE_HOME='./deploy/goctl/template'
model:
	bash script/model.sh $(call quote,$(TABLE)) \
		$(if $(strip $(DIR)),-dir $(call quote,$(DIR))) \
		$(if $(strip $(URL)),-url $(call quote,$(URL))) \
		$(if $(strip $(TEMPLATE_HOME)),--home $(call quote,$(TEMPLATE_HOME)))

# 对比目标库与本地 SQL：make migrate-diff TARGET_URL='mysql://root:abc123456@127.0.0.1:13306/dev'
migrate-diff:
	@mkdir -p atlas/migrations
	@set -e; \
		schema=$(call quote,$(or $(strip $(ATLAS_SCHEMA_URL)),file://atlas/schema.sql)); \
		name=$(call quote,$(strip $(NAME))); \
		if test -z "$$TARGET_URL"; then \
			atlas migrate diff --env local --to "$$schema" $${name:+"$$name"}; \
			exit 0; \
		fi; \
		case "$$name" in *[!a-zA-Z0-9_-]*) echo "NAME 只能包含字母、数字、下划线和连字符" >&2; exit 2;; esac; \
		record=$$(mktemp atlas/migrations/.pending.XXXXXX); \
		trap 'unlink "$$record" 2>/dev/null || true' EXIT; \
		atlas schema diff --env schema-check --from "$$TARGET_URL" --to "$$schema" \
			--format '{{ sql . "  " }}' > "$$record"; \
		if ! test -s "$$record"; then \
			echo "目标库与本地 SQL 定义一致，无需生成迁移"; \
			exit 0; \
		fi; \
		for existing in atlas/migrations/*.sql; do \
			if test -f "$$existing" && cmp -s "$$record" "$$existing"; then \
				echo "已有相同内容的迁移：$$existing"; \
				exit 0; \
			fi; \
		done; \
		migration="atlas/migrations/$$(TZ=Asia/Shanghai date +%Y%m%d%H%M%S)$${name:+_$$name}.sql"; \
		ln "$$record" "$$migration"; \
		if ! atlas migrate hash --dir file://atlas/migrations; then \
			unlink "$$migration"; \
			exit 1; \
		fi; \
		echo "迁移 SQL 已生成：$$migration"

goctl := $(shell go env GOPATH)/bin/goctl

#生成api
gen_api:
	find apps -type d -depth 1 -print | xargs -L 1 bash -c 'cd "$$0" && pwd && $(MAKE) api'

checklint:
ifeq (, $(shell which golangci-lint))
	@echo 'error: golangci-lint is not installed, please exec `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`'
	@exit 1
endif

# go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
lint: checklint
	golangci-lint run ./... --fix

docker_base_dev:
	docker compose -f deploy/docker-compose/docker-compose.yml up -d

docker_grafana:
	docker compose -f deploy/docker-compose/docker-compose.grafana.yml up -d