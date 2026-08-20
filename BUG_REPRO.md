# 无效批次无法收口

## Bug 是什么

无效批次无法收口会让同一条审核链路出现相互关联的错误结果。

## 如何触发

按顺序提交一条有效审核项和一条无效审核项，等待批次结果返回。

## 错误信息

batch request hung after the invalid second item；invalid item error was lost。
