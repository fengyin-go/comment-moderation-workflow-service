# 审核快照并发污染

## Bug 是什么

审核快照并发污染会让同一条审核链路出现相互关联的错误结果。

## 如何触发

缓存审核计数快照，同时更新 store 中的计数，再读取缓存、store 和接口回执。

## 错误信息

WARNING: DATA RACE；cached moderation snapshot changed: 40；response used the live store instead of cached snapshot。
