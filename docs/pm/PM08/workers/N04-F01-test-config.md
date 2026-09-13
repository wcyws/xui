# N04-F01 TestConfig

```go
func TestConfig(binary, configPath string) (TestResult, error)
```

精确执行 `<binary> run -test -c <configPath>`，不经shell。TestResult保留Started、ExitCode、Stdout、Stderr；0退出成功，非0返回TestConfigError，23额外匹配ErrConfigInvalid，非0均匹配ErrConfigTestFailed；缺binary匹配ErrBinaryNotFound并保留底层cause。

现有两参数API没有caller取消能力；实现的context.Background不能视为可取消接口。缺binary时Started=false，零ExitCode不表示执行成功。

Reference：Xray-core `v26.7.28@5ca6f4b7d4dc20a881d4330e498892697627ec0c`，`main/run.go`确认run/-test/-c与退出23语义；固定binary合法JSON exit0、非法JSON exit23的smoke已记录于PR #43。

实现路径 `internal/node/xray/test_config.go`；必要证明为真实临时executable的exact argv、含空格路径、stdout/stderr及cause。配置测试是provider能力，不等于应用/启动成功。

验证记录对应所列交付版本；本轮只整理文档，未重跑产品测试。当前分工和产品语义见 [PM README](../README.md)。
