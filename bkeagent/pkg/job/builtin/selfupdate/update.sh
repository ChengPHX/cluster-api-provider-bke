#!/bin/bash

log_file="/var/log/bkeagent.log"
[ -f "$log_file" ] || touch "$log_file"

log() {
  local msg=$1
  echo "$(date +'%Y-%m-%d %H:%M:%S')     INFO    update.sh     $msg" >> "$log_file"
  echo "$(date +'%Y-%m-%d %H:%M:%S')     INFO    update.sh     $msg"
}

exec_cmd() {
  local cmd=$1
  # 执行cmd 并将结果输出到res
  local output
  output=$($cmd 2>&1)
  local cmd_exit_status=$?

  if [ $cmd_exit_status -eq 0 ]; then
    log "exec '$cmd' success"
  else
    log "exec '$cmd' failed，exit code: $?, output: $output"
    exit 1
  fi
}

bin_path=$1
if [ -z "$bin_path" ]; then
  log "latest_agent_bin is empty"
  exit 1
fi

log "The update will start in 3 seconds"
sleep 3


# 停止BKEAgent
exec_cmd "systemctl stop bkeagent"

# 复制BKEAgent
exec_cmd "cp -f $bin_path /usr/local/bin/bkeagent"

# 启动BKEAgent
exec_cmd "systemctl start bkeagent"

for i in {1..10}; do
  # 判断BKEAgent是否启动
  if systemctl is-active --quiet bkeagent; then
    break
  fi
  log "Waiting for BKEAgent service to start..."
  sleep 1
done

# 删除二进制
exec_cmd "rm -f $bin_path"