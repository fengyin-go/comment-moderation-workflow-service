# 请求取消跨请求污染

## Bug 是什么

请求取消跨请求污染会让同一条审核链路出现相互关联的错误结果。

## 如何触发

在首个下游调用后取消请求，等待其结束，再提交一个新的正常请求。

## 错误信息

canceled request kept retrying: calls=4；fresh request inherited the old cancellation: context canceled。
