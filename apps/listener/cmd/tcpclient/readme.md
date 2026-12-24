

#### 测试客户端
开启 listener
cd micro-service-template/apps/listener
go run .
###### 压测命令

go run . -addr 127.0.0.1:12001 -id load -load -clients 10000 -rate 500 -heartbeat 3s -duration 10m

###### 单开一个客户端

go run . -id zsk999