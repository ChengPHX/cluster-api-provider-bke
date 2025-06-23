# cluster-api-provider-bke

- bke部署核心组件，为基础设施provider。

> bkeagent二进制存放于cluster-api-provider-bke镜像中，存放路径为/bkeagent_linux_${ARCH}。cluster-api-provider-bke镜像中有双架构的bkeagent

## 许可证说明

本项目基于木兰宽松许可证（MulanPSL2），详见[LICENSE](./LICENSE)。
本项目部分代码给予Apache License 2.0许可，具体包括一下文件/模块。

- utils\deploymentutil\deploymentutil.go
- pkg\kube\converter.go
- utils\clustertracker\cluster.go
- utils\addonutil\helper.go
- utils\clustertracker\restconfig.go
- utils\clustertracker\stoppable_cache.go
- utils\clustertracker\index.go
- pkg\kube\wait.go
- utils\log\logger.go
