#!/bin/bash
# wrk 压测脚本

wrk -t12 \
    -c100 \
    -d30s \
    --latency \
    -s wrk/post.lua \
    http://127.0.0.1:8080/users/login

#-t12：12 个线程（建议设为 CPU 核心数的 2-4 倍）。
#
#-c100：100 个并发连接。
#
#-d30s：持续压测 30 秒。
#
#--latency：压测结束后打印详细的延迟分布（P50、P90、P99），比只看平均值更有参考价值。