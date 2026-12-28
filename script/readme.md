# 仓库脚本

从仓库根目录通过 [Makefile](../Makefile) 调用。脚本中的相对路径以执行目录为准。

| 用途 | 示例 | 行为 |
| --- | --- | --- |
| [生成 model](model.sh) | `make model TABLE=demo_user` | 从 MySQL 读取表结构，默认输出到 `internal/model`，可设置 `DIR`、`URL`、`TEMPLATE_HOME` |
| [查看 API 文档](swagger.sh) | `make swagger API=apps/client/api/client.api PORT=12331` | 用指定 API 文件启动 Swagger 预览，省略端口时使用 12330 |
| [修改上一次提交](amend.sh) | `make amend` | 使用已暂存内容修改上一次提交，保留提交消息 |
| [推送重写后的历史](force-with-lease.sh) | `make force-with-lease` | 向 origin 推送当前分支，使用 `--force-with-lease` |
| [变基并推送](rebase.sh) | `make rebase TARGETBRANCH=main` | 切换并拉取目标分支，返回当前分支执行变基，随后向 origin 推送 |

后三项会修改提交或远程分支。执行前先确认目标分支、工作区状态和授权，遵循[提交规范](../docs/development/git-commit.md)。
