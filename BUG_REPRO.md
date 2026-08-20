# 发布重试产生重复终态

## Bug 是什么

发布重试产生重复终态会让同一条审核链路出现相互关联的错误结果。

## 如何触发

让审核通知第一次发布失败，随后对同一审核结果重试成功，再查看外部事件和审计。

## 错误信息

external success was published more than once: [review-r1 review-r1]；audit retained contradictory states。
