# bkeagent

## 许可证说明

本项目基于木兰宽松许可证（MulanPSL2），详见 [LICENSE](LICENSE)。

本项目部分代码基于 Apache License 2.0许可，具体包括以下文件/模块：

- `utils/pkiutil/consts_sca.go` 代码基于 Apache License 2.0 授权。
- `utils/initsystem/initsystem_windows.go` 代码基于 Apache License 2.0 授权。
- `tils/mutx/idlocker.go` 代码基于 Apache License 2.0 授权。
- `utils/log/logger.go` 代码基于 Apache License 2.0 授权。
- `pkg/executor/exec/exec.go` 代码基于 Apache License 2.0 授权。

上述文件遵循 [Apache License 2.0](http://www.apache.org/licenses/LICENSE-2.0) 许可协议。相关版权和许可声明已保留在对应文件头部。

## 指令

① command crd只可以顺序执行，当前CRD未执行完成不可执行下一个CRD

② command中多个指令也必须是顺序执行，当前指令为执行完成不可执行下一个指令

③ 指令类型分为内置指令、k8s操作指令、SHELL指令

④ 关于内置指令有哪些，后续在讨论
