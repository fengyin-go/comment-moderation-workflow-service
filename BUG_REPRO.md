# 批次失败仍提交成功

## Bug 是什么

批次失败仍提交成功会让同一条审核链路出现相互关联的错误结果。

## 如何触发

连续处理多条审核项并在后段加入不合格数据，随后检查错误、资源峰值、事务和审计。

## 错误信息

business error was replaced: <nil>；rejected batch was committed；audit states contain success。
