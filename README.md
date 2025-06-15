# cluster-api-provider-bke

- bke部署核心组件，为基础设施provider。

> bkeagent二进制存放于cluster-api-provider-bke镜像中，存放路径为/bkeagent_linux_${ARCH}。cluster-api-provider-bke镜像中有双架构的bkeagent

本项目基于木兰许可证（Mulan License），但包含部分 Apache License 2.0 代码（Kubelet）。

utils\deploymentutil\deploymentutil.go 代码基于 Apache License 2.0 授权。
pkg\kube\converter.go 代码基于 Apache License 2.0 授权。
utils\clustertracker\cluster.go 代码基于 Apache License 2.0 授权。
utils\addonutil\helper.go 代码基于 Apache License 2.0 授权。
utils\clustertracker\restconfig.go 代码基于 Apache License 2.0 授权。
utils\clustertracker\stoppable_cache.go 代码基于 Apache License 2.0 授权。
utils\clustertracker\index.go 代码基于 Apache License 2.0 授权。
pkg\kube\wait.go  代码基于 Apache License 2.0 授权。
utils\log\logger.go 代码基于 Apache License 2.0 授权。
