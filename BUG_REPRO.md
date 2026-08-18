# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

请修复以下问题：重复计划编码、无效外键等可预期业务冲突被 HTTP 层返回为 500，调用方无法区分输入冲突和服务故障。

期望行为：数据库唯一键、外键、非空和检查约束错误应保留错误链中的业务冲突标识，HTTP 稳定返回 conflict。

修复后请确保相关既有功能不受影响。

## 含 Bug 版本

- 仓库：vance1028/graniteflux3-07
- 仓库地址：https://github.com/vance1028/graniteflux3-07.git
- parent SHA：c7bb689b41dbf1eb3042555e23b002a88a11fde2

## 复现步骤

```bash
git clone -- https://github.com/vance1028/graniteflux3-07.git bug-repro
cd bug-repro
git checkout --detach c7bb689b41dbf1eb3042555e23b002a88a11fde2
go test ./internal/integration -run "^TestDatabaseConstraintErrorsAreBusinessConflicts$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestDatabaseConstraintErrorsAreBusinessConflicts$" -count=1 -v
=== RUN   TestDatabaseConstraintErrorsAreBusinessConflicts
    infrastructure_contract_test.go:46: duplicate error=database constraint: ERROR: duplicate key value violates unique constraint "sampling_plans_code_key" (SQLSTATE 23505)
--- FAIL: TestDatabaseConstraintErrorsAreBusinessConflicts (0.19s)
FAIL
FAIL	environment-sample-platform/internal/integration	0.190s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/integration -run "^TestDatabaseConstraintErrorsAreBusinessConflicts$" -count=1 -v
=== RUN   TestDatabaseConstraintErrorsAreBusinessConflicts
    infrastructure_contract_test.go:46: duplicate error=database constraint: ERROR: duplicate key value violates unique constraint "sampling_plans_code_key" (SQLSTATE 23505)
--- FAIL: TestDatabaseConstraintErrorsAreBusinessConflicts (0.34s)
FAIL
FAIL	environment-sample-platform/internal/integration	0.470s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，数据库唯一键、外键、非空和检查约束错误应保留错误链中的业务冲突标识，HTTP 稳定返回 conflict。
定向验证 go test ./internal/integration -run '^TestDatabaseConstraintErrorsAreBusinessConflicts$' -count=1 -v 必须通过，相关包测试和 go test ./... -count=1 必须通过，go vet ./... 与 go build ./... 必须通过。
不得删除或跳过公开测试、降低断言强度或绕过目标业务逻辑。
