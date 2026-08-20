# 默认策略零值失效

## Bug 是什么

默认策略零值失效会让同一条审核链路出现相互关联的错误结果。

## 如何触发

在未配置审核规则的状态下先提交空白评论，再记录该次审核计数。

## 错误信息

blank comment passed the default validator；随后计数 map 写入会触发 assignment to entry in nil map。
