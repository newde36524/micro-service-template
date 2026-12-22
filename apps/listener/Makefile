PB_PACKAGE := micro-service-template/apps/listener/pb

.PHONY: api

# 生成 proto 目录下所有 RPC 服务的代码：make api
api:
	cd proto && find . -type f -name '*.proto' -exec sh -ec 'for proto in "$$@"; do \
		goctl rpc protoc "$$proto" -I . --go_out=../pb --go-grpc_out=../pb \
			--go_opt=module=$(PB_PACKAGE) --go-grpc_opt=module=$(PB_PACKAGE) \
			--zrpc_out=.. --multiple; \
	done' sh {} +
