# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

做溢出演练时发现分类线会被装过头。C01 的 capacity_ft 是 123，场区的 coupler_slack_ft 是 2，我们把两辆 60 ft 的箱车按同一个块编进去，计划里 C01 的 used_ft 写成 124、remaining_ft 是 -1，car_ids 里两辆车都在，第二辆车的状态还是 assigned；溢出线 C08 是空的，overflow_cars 也是空的。按现场口径每辆车占 60+2=62 ft，这条线只能站一辆，第二辆必须推到溢出线。把 capacity_ft 加大到 124 以上就一切正常，超吨的车也照常被推到溢出线，只有长度这一项会把线装到超过它自己的容量。请修复分类线长度容量的判定，让装不下的车按溢出处理，同时保持重量判定、坏车进修车线、未编组车与已有的容量告警行为不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-61
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-61.git
- parent SHA：a08d63198e2779c0e4c67d4b04c977d5b9b34d5c

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-61.git bug-repro
cd bug-repro
git checkout --detach a08d63198e2779c0e4c67d4b04c977d5b9b34d5c
go test ./internal/blocking -run "^TestBlockTrackIsNeverLoadedPastItsStatedCapacity$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/blocking -run "^TestBlockTrackIsNeverLoadedPastItsStatedCapacity$" -count=1 -v
=== RUN   TestBlockTrackIsNeverLoadedPastItsStatedCapacity
    track_capacity_regression_test.go:83: second car status "assigned", want "overflow"
--- FAIL: TestBlockTrackIsNeverLoadedPastItsStatedCapacity (0.00s)
FAIL
FAIL	HumpYard/internal/blocking	0.004s
FAIL

```

stderr：

```text
warning: internal/blocking/track_capacity_regression_test.go has type 100755, expected 100644
warning: internal/blocking/track_capacity_regression_test.go has type 100755, expected 100644

```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/blocking -run "^TestBlockTrackIsNeverLoadedPastItsStatedCapacity$" -count=1 -v
=== RUN   TestBlockTrackIsNeverLoadedPastItsStatedCapacity
    track_capacity_regression_test.go:83: second car status "assigned", want "overflow"
--- FAIL: TestBlockTrackIsNeverLoadedPastItsStatedCapacity (0.01s)
FAIL
FAIL	HumpYard/internal/blocking	0.128s
FAIL

```

stderr：

```text
warning: internal/blocking/track_capacity_regression_test.go has type 100755, expected 100644
warning: internal/blocking/track_capacity_regression_test.go has type 100755, expected 100644

```

## 通过条件

C01（capacity_ft=123、coupler_slack_ft=2）上第一辆 60 ft 车 status=assigned、track_id=C01、该线 used_ft=62 且 car_ids 只有这一辆；第二辆车 status=overflow、track_id 为场区 overflow_track（C08）并出现在 overflow_cars；报告里的每条线都满足 used_ft<=capacity_ft、remaining_ft>=0、used_tons<=limit_tons；plan.Digest() 为 assigned=1、overflow=1、rejected=0；重量超限、坏车进修车线、未编组车与既有容量告警不回归；定向测试、全量 go test ./... -count=1 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
