# 下游错误分类丢失

## Bug 是什么

下游错误分类丢失会让同一条审核链路出现相互关联的错误结果。

## 如何触发

先返回业务拒绝，再单独模拟一次临时失败后成功，比较调用次数和最终写入数。

## 错误信息

business rejection was retried or committed: {Status:200 Calls:2 Writes:4}；temporary retry left duplicate writes。
