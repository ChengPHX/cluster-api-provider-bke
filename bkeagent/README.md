# bkeagent

## 开源声明

This project code is licensed under under Mulan PSL v2, and some code is under other licenses.

utils/pkiutil/consts_sca.go references Kubernetes Kubelet code, which is licensed under APache License 2.0.
utils/initsystem/initsystem_windows.go references Kubernetes Kubelet code, which is licensed under APache License 2.0.
utils/mutx/idlocker.go references bocloud carina code, which is licensed under APache License 2.0.
utils/log/logger.go references bocloud carina code, which is licensed under APache License 2.0.
pkg/executor/exec/exec.go references bocloud carina code, which is licensed under APache License 2.0.

## 指令

① command crd只可以顺序执行，当前CRD未执行完成不可执行下一个CRD

② command中多个指令也必须是顺序执行，当前指令为执行完成不可执行下一个指令

③ 指令类型分为内置指令、k8s操作指令、SHELL指令

④ 关于内置指令有哪些，后续在讨论
