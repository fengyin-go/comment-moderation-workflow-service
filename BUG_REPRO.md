# 延迟导出污染首批数据

## Bug 是什么

延迟导出污染首批数据会让同一条审核链路出现相互关联的错误结果。

## 如何触发

缓存并排队导出第一批评论，在导出阻塞期间复用缓冲解析第二批，再放行导出。

## 错误信息

first cached batch changed to "later"；deferred first export changed to "later"。
