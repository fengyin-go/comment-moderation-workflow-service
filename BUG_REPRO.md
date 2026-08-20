# 旧回调覆盖重试终态

## Bug 是什么

旧回调覆盖重试终态会让同一条审核链路出现相互关联的错误结果。

## 如何触发

先执行失败的审核任务，再让高版本重试成功，最后放行首轮延迟回调。

## 错误信息

moderation side effect ran 2 times；detail/list disagree after delayed callback。
