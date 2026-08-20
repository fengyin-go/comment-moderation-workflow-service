# 超时任务残留

## Bug 是什么

超时任务残留会让同一条审核链路出现相互关联的错误结果。

## 如何触发

启动带截止时间的审核请求，等待超时返回后继续观察调用数，再关闭调度器。

## 错误信息

retries continued after response deadline；shutdown waited on canceled request work: context deadline exceeded。
