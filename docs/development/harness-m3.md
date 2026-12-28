# 本机 RPC 自检

在模板根目录审核 [正式映射](harness-m3.json) 后安装。当前项目已安装 M5.2 严格模式。复制模板只继承模板经验，新项目需单独安装策略。

```sh
H=../micro-service-harness/bin/harness
"$H" policy docs/development/harness-m3.json --strict
"$H" doctor
"$H" check
```

安装后从下一条任务建立基线。改动契约时按 [RPC 规范](rpc.md) 核对调用链和生成代码，在同一轮使用 `"$H" verify TURN_ID` 提交受控验证，TURN_ID 为当前 Hook 轮次。普通 go test 不产生受控凭据。严格模式在工具调用后提示 Codex 补验，确认测试失败后要求在原有授权内修复并复检。凭据缺失、过期或测试失败时，Stop 最多要求续跑一次。测试需要正常的执行权限，遇到审批仍由本人决定。若只希望报告，在重新安装时省略 --strict。只有工作树中的文件变化可被识别。仅修改生成文件需人工确认来源。

- sys 和 demo 共用消息类型，验证 sys、client、admin、job。job 初始化客户端。
- listener 验证 listener 和 client。
- 明确无测试文件的包只记编译，至少一个包需实际通过测试。编译检查不能证明业务调用正确。
- 修改包结构、生成路径或调用链后更新显式清单，重新运行下列回归，再重新安装。脚本在临时仓库运行真实 Go 测试，检查所列项目的包是否遗漏。新增调用项目仍需人工核对。

```sh
python3 ../micro-service-harness/scripts/template_check.py "$H" . docs/development/harness-m3.json
"$H" stats --advice
```

本机安装前没有正式映射。执行 `"$H" policy off` 可恢复该状态。历史数据保留。


## M5.2 审核与周报

本机已安排每周一 09:00 生成上一完整自然周的日常开发报告。缺失的周报在下次输入时补生成。实验组单独查看，不计入日常统计。周报只保存在本机。审核通知在用户输入时触发，每轮最多一条，同一待审状态 24 小时内去重。按提示使用真实编号替换 ID，确认后才能批准或拒绝。

```sh
"$H" weekly
"$H" weekly --all
"$H" stats --trial fix52 --details
"$H" memory list
"$H" memory explain ID
```

定时任务使用独立可执行文件副本。更新副本时在 Harness 仓库依次执行下列命令，将 PROJECT_ID 替换为 doctor 输出的完整项目身份（含 project: 前缀）。只运行第一行可关闭固定时间调度，按需补报仍然保留。

```sh
python3 scripts/weekly_macos.py remove PROJECT_ID
python3 scripts/weekly_macos.py install PROJECT_ID
```
