# 当前业务测试用例

基线日期 2026-11-20。共 233 条设计用例，执行状态以 JSON 为准；相关现有测试文件仅作复用参考。完整机器可读字段见 [cases.json](cases.json)，数据准备见 [fixtures.json](fixtures.json)，流程和运行策略见 [说明](README.md)。

每个场景以独立 runId 准备数据。缺口用例采用上线验收目标，当前实现可能不能通过；不能把现有缺陷写成正确行为。

## F01 游客浏览与服务搜索

参与角色：游客。

流程：游客查看已发布服务，搜索和分类进入详情；涉及私有操作时登录。

### TC-F01-001 首页分类和推荐

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已发布两项服务及一个空分类。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 以游客进入首页
2. 打开分类、全部服务及服务详情

预期结果：

- 分类与价格来自后台。
- 推荐去重。
- 详情展示服务说明与须知。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-002 游客与失效会话浏览不依赖私有资源

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：分别准备无会话和已保存但失效的客户会话。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 依次访问首页、全部服务、搜索、详情
2. 在已登录分支让购物车请求失败

预期结果：

- 游客不请求私有购物车。
- 公开服务仍应展示。
- 失效购物车失败不能阻断公开目录。

阻断关联 `G07`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-003 按名称搜索及空结果

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已发布服务名称包含测试关键字。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 搜索关键字
2. 再搜索不存在的名称

预期结果：

- 命中正确服务。
- 空结果不伪装接口失败。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-004 目录失败与重试

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：首次目录请求失败，第二次成功。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 进入首页
2. 点击重新加载

预期结果：

- 先显示错误。
- 重试恢复真实目录。
- 不把错误当空目录。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-005 快速刷新与离页竞态

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：控制两次目录响应先后顺序。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 连续刷新
2. 后发请求先返回
3. 离页后再返回旧响应

预期结果：

- 最新响应生效。
- 旧响应不覆盖页面。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-006 图片失败回退与详情跳转

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：一项服务图片返回404。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 查看首页与详情
2. 点击服务

预期结果：

- 显示回退图形。
- 服务仍可按正确ID打开。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-007 下架服务不可购买

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：记录服务已发布版本后下架。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 刷新公开目录
2. 直接请求旧详情URL
3. 尝试加购

预期结果：

- 目录不再展示。
- 购买被服务端拒绝。
- 旧链接不形成新订单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-008 分类排序与名称显示

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：修改后台分类排序与名称。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 刷新首页及全部服务

预期结果：

- 两处使用当前目录。
- 图标不因排序错配。
- 全部服务入口可用。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F01-009 游客发起私有操作

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：无客户会话。

数据集：CATALOG, IDENTITIES。

操作步骤：

1. 从详情加购、立即下单
2. 进入地址或订单

预期结果：

- 转到手机号登录。
- 登录后回到正确目标。
- 不使用演示Token。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-mini-home.cjs](../../scripts/test-mini-home.cjs)。不代表以上全部用例已覆盖。

## F02 客户手机号登录与会话

参与角色：游客、客户A、客户B。

流程：隐私同意后取得微信登录和手机号Code，注册或恢复客户，会话与微信身份绑定。

### TC-F02-001 首次手机号登录

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：初始化已完成；独立手机号Code和登录Code有效。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 提交两个Code
2. 读取客户资料

预期结果：

- 只创建一个客户和微信身份。
- 返回有效会话。
- 手机号密文和摘要落库。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-002 同手机号再次登录

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：该手机号已有客户和订单。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 使用新Code登录

预期结果：

- 复用同组织客户。
- 历史地址、订单和资料保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-003 取消隐私或手机号授权

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：未登录。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 拒绝隐私
2. 取消手机号授权
3. 选择继续浏览

预期结果：

- 不创建客户会话。
- 公开服务可浏览。
- 不自动再次弹授权。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-004 无效和过期微信Code

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：微信替身分别返回Code错误或超时。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 发起手机号登录
2. 重试新的有效Code

预期结果：

- 失败不生成半成品账号。
- 提示可重试。
- 成功后仅有一个客户。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-005 微信上下文改变

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：保存A会话，微信登录Code属于另一OpenID。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 执行会话verify
2. 进入私有页面

预期结果：

- 返回上下文失效。
- 清除A会话和私有缓存。
- 不可显示A资源。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-006 会话过期与并行校验

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多页面请求同一已过期会话。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 同时访问订单、地址、购物车
2. 再重新登录

预期结果：

- 统一失效处理。
- 不会无限跳转。
- 旧异步响应不得写入新身份。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-007 客户被禁用或删除

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已存在客户会话；在专用测试库设置禁用或删除。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 请求私有接口及重新登录

预期结果：

- 拒绝访问。
- 数据不泄露。
- 不把该操作描述为后台已有管理入口。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-008 未完成初始化拒绝登录

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：全新独立库尚无初始化完成标记。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 发起手机号登录

预期结果：

- 返回PHONE_LOGIN_UNAVAILABLE。
- 无客户会话写入。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F02-009 真实微信手机号与隐私授权

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_DEVICE` · 执行 `NOT_RUN`

前置条件：实际AppID、手机号能力和合法域名已配置。

数据集：IDENTITIES, WECHAT_STUB。

操作步骤：

1. 真机拒绝后同意隐私
2. 获取手机号登录
3. 退出再进

预期结果：

- 真实微信Code可交换。
- 客户资料恢复。
- 无替身替代真实平台结果。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[customer_test.go](../../apps/server-go/internal/customer/customer_test.go)、[isolation_test.go](../../apps/server-go/internal/customer/isolation_test.go)。不代表以上全部用例已覆盖。

## F03 客户资料编辑

参与角色：客户A。

流程：客户编辑头像昵称，点击保存提交，放弃编辑不改变已保存资料。

### TC-F03-001 修改昵称并保存

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A已登录且有当前资料version。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. 修改昵称
2. 点击保存
3. 重新打开资料

预期结果：

- 服务端和我的页面展示新昵称。
- version前进。
- 头像不被清空。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F03-002 更换头像保存与放弃

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有旧头像。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. 选择新头像后返回放弃
2. 再次选择并保存

预期结果：

- 放弃不改变原资料。
- 保存后新头像可通过鉴权下载。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F03-003 资料并发冲突

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两端持有相同资料version。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. 第一端保存
2. 第二端用旧version保存

预期结果：

- 第二端409并提示重新载入。
- 不覆盖第一端修改。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F03-004 上传未完成不可提交

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：头像上传延迟或失败。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. 选择头像
2. 上传中点击保存
3. 失败后重试

预期结果：

- 上传中不提交无效媒体。
- 失败可恢复。
- 不绑定空或他人头像。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F03-005 头像边界与内容验证

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备合法及伪造头像文件。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. 上传空文件、超过5MiB、伪造图片、超过1600万像素和合法JPEG/PNG/WebP

预期结果：

- 非法文件拒绝且无有效绑定。
- 合法文件可保存。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F03-006 跨客户头像隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A与B各有私有头像。

数据集：IDENTITIES, MEDIA。

操作步骤：

1. B读取或绑定A头像
2. 匿名下载

预期结果：

- 均被拒绝。
- 错误中不泄露文件路径和手机号。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[avatar_test.go](../../apps/server-go/internal/media/avatar_test.go)。不代表以上全部用例已覆盖。

## F04 服务地址管理与定位

参与角色：客户A、客户B。

流程：增改删地址并选择默认地址，结算页选址后返回；定位可取消并手填。

### TC-F04-001 新增汉川地址并在结算选择

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A已登录；有合法地址数据。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. 新增地址
2. 进入地址选择模式
3. 选中返回结算

预期结果：

- 联系人、手机号、城市和门牌完整带回。
- 其他结算草稿保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F04-002 修改与删除地址

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有默认及普通地址。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. 编辑普通地址
2. 删除该地址
3. 刷新列表

预期结果：

- 修改持久化。
- 删除后不再列出。
- 历史订单地址快照不改变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F04-003 设置默认地址并发

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有两条地址。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. 并发将两条设为默认
2. 再次读取

预期结果：

- 最多一个默认地址。
- 其他客户默认地址不受影响。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F04-004 城市与联系人字段边界

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备非汉川城市、缺门牌、短姓名和非法手机号。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. 分别提交地址
2. 再提交合法值

预期结果：

- 非法输入被拒绝。
- 不得只依赖小程序校验。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F04-005 地址越权

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A和B各有地址。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. B按A地址ID读取修改删除设默认

预期结果：

- 均拒绝。
- A地址不变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F04-006 定位成功取消与失败回退

优先级 `P1` · 层级 `PLATFORM` · 环境 `WECHAT_DEVICE` · 执行 `NOT_RUN`

前置条件：微信定位能力可用。

数据集：IDENTITIES, ADDRESSES。

操作步骤：

1. 同意隐私后选点
2. 取消选点
3. 模拟权限拒绝

预期结果：

- 成功回填可编辑。
- 取消不覆盖原草稿。
- 拒绝后可手工填写。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[address_test.go](../../apps/server-go/internal/address/address_test.go)。不代表以上全部用例已覆盖。

## F05 购物车选择与数量管理

参与角色：客户A。

流程：加购、数量、勾选、移除与选择结算；购物车不再承载备注编辑。

### TC-F05-001 加购不跳转与角标刷新

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A登录且SKU已发布。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 在详情加入购物车
2. 返回首页、全部服务、我的

预期结果：

- 留在详情并提示成功。
- 购物车条目及角标按真实数据更新。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-002 数量上下界与服务端整数限制

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已有一条购物车商品。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 依次请求数量0、1、9999、10000、小数和负数

预期结果：

- 仅1至9999整数可写入。
- 合计按服务端单价计算。

参数化数据：

```json
[
  {
    "input": {
      "quantity": 0
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "quantity": 1
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "quantity": 9999
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "quantity": 10000
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "quantity": 1.5
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "quantity": -1
    },
    "expected": {
      "accepted": false
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-003 部分勾选与全选合计

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：购物车有SKU-A一件及SKU-B两件。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 只勾选SKU-B
2. 全选
3. 取消全选

预期结果：

- 合计依次为13600、25400、0分。
- 未勾选项不计入结算。

参数化数据：

```json
[
  {
    "input": {
      "selected": [
        "SKU-B"
      ]
    },
    "expected": {
      "totalCents": 13600
    }
  },
  {
    "input": {
      "selected": [
        "SKU-A",
        "SKU-B"
      ]
    },
    "expected": {
      "totalCents": 25400
    }
  },
  {
    "input": {
      "selected": []
    },
    "expected": {
      "totalCents": 0
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-004 数量更新与刷新竞态

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：控制旧刷新晚于修改返回。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 改数量同时刷新
2. 再移除条目

预期结果：

- 旧响应不覆盖已确认的数量或恢复已删除项。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-005 滑动删除取消与失败

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已有多条商品。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 左滑
2. 取消删除
3. 删除请求失败
4. 再次成功删除

预期结果：

- 取消和失败保留条目。
- 成功删除。
- 横滑与纵滚不误点详情。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-006 SKU改价版本二次确认

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：购物车记录旧版本，后台发布新版本。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 去结算
2. 取消版本确认
3. 再次确认更新

预期结果：

- 取消不静默使用新价。
- 确认后显示新快照和合计。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-007 SKU下架仍可移除

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：购物车中SKU已下架。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 进入购物车
2. 尝试结算
3. 移除下架项

预期结果：

- 阻止购买。
- 保留可删除入口。
- 不存在不可清除死项。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-008 连续结算与异常解锁

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：部分商品已勾选。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 快速双击结算
2. 注入刷新、存储或导航失败

预期结果：

- 最多打开一次结算页。
- 失败后选择和结算按钮恢复。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-009 保留旧备注与附件

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：购物车条目已通过既有接口保存备注媒体。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. 刷新购物车
2. 进入确认订单

预期结果：

- 购物车不显示旧编辑器。
- 原备注和媒体带入结算，不被清空。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F05-010 购物车跨客户隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A和B各有购物车。

数据集：IDENTITIES, CATALOG, CART。

操作步骤：

1. B修改或删除A条目
2. 请求伪造客户ID

预期结果：

- 请求不能越权。
- A条目及总价不变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-mini-shopping.cjs](../../scripts/test-mini-shopping.cjs)、[test-mini-cart-checkout.cjs](../../scripts/test-mini-cart-checkout.cjs)。不代表以上全部用例已覆盖。

## F06 立即下单和购物车结算

参与角色：客户A。

流程：两条下单入口共用地址预约校验，服务端重算金额并幂等创建订单。

### TC-F06-001 立即下单独立于购物车

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：购物车SKU-A数量5；详情选择数量2。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 立即下单并提交

预期结果：

- 订单数量2、金额23600分。
- 购物车原数量5保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-002 勾选购物车多服务提交

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：SKU-A数量1和SKU-B数量2均勾选。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 填写地址
2. 选择预约
3. 提交

预期结果：

- 订单金额25400分。
- 仅消费所选购物车条目。
- 生成订单项快照。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-003 空备注正常下单

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已选地址预约；未填备注或附件。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 直接提交订单

预期结果：

- 正常成功。
- 备注非必填。
- 不能要求额外表单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-004 地址和预约缺失定位

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：缺少地址或预约。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 依次点击提交并补齐字段

预期结果：

- 定位对应行。
- 无不完整订单落库。
- 已填草稿保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-005 预约日期和时段边界

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：冻结北京时间2026-11-20。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 提交当天、明天、第30天、第31天及非法时段

预期结果：

- 仅明天起30天内且合法时段通过。
- 前后端口径一致。

参数化数据：

```json
[
  {
    "input": {
      "beijingNow": "2026-11-20T00:30:00+08:00",
      "date": "2026-11-20",
      "slot": "08:00"
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "beijingNow": "2026-11-20T00:30:00+08:00",
      "date": "2026-11-21",
      "slot": "08:00"
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "beijingNow": "2026-11-20T00:30:00+08:00",
      "date": "2026-12-20",
      "slot": "16:00"
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "beijingNow": "2026-11-20T00:30:00+08:00",
      "date": "2026-12-21",
      "slot": "08:00"
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "beijingNow": "2026-11-20T00:30:00+08:00",
      "date": "2026-11-21",
      "slot": "09:00"
    },
    "expected": {
      "accepted": false
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-006 伪造价格数量和SKU版本

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：合法购物车或directItem请求。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 篡改客户端金额、数量或版本提交

预期结果：

- 服务端不信任客户端价格。
- 无效数量或旧版本被拒绝。
- 不存在低价订单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-007 同幂等键同请求重试

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：保存有效下单请求及幂等键。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 并发12次相同提交
2. 断网后重试

预期结果：

- 只生成一个订单。
- 返回同一订单ID。
- 购物车只消费一次。

参数化数据：

```json
[
  {
    "input": {
      "sameKey": true,
      "sameBody": true,
      "concurrency": 12
    },
    "expected": {
      "newOrderCount": 1,
      "distinctOrderIdCount": 1
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-008 同幂等键改写请求

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同键已创建一个订单。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 修改数量或地址并重放

预期结果：

- 返回冲突。
- 原订单和金额不被改变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-009 提交结果未知与草稿恢复

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：服务端已创建但客户端未收到响应。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 模拟响应丢失
2. 返回页面后点击重试

预期结果：

- 重用原幂等键。
- 不因购物车已消费而重复建单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F06-010 跨组织下单与媒体绑定

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A持有另一组织SKU或他人媒体ID。

数据集：IDENTITIES, CATALOG, CART, ADDRESSES, CLOCK。

操作步骤：

1. 构造直接下单或购物车请求

预期结果：

- 拒绝越权SKU及媒体。
- 不留下部分订单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-mini-checkout.cjs](../../scripts/test-mini-checkout.cjs)、[direct_order_integration_test.go](../../apps/server-go/internal/order/direct_order_integration_test.go)、[off_shelf_integration_test.go](../../apps/server-go/internal/order/off_shelf_integration_test.go)。不代表以上全部用例已覆盖。

## F07 结算备注与订单备注更新

参与角色：客户A。

流程：备注选填；订单待确认或履约中可更新，使用独立demandVersion控制并发。

### TC-F07-001 按服务分别保存备注与附件

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多项服务订单待确认。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 分别填写文本、图片、视频
2. 保存再读取

预期结果：

- 备注与正确orderItem绑定。
- 其他服务备注不串项。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-002 订单状态决定可编辑性

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备待确认、履约中、待验收、完成、取消订单。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 逐个读取及提交备注

预期结果：

- 待确认和履约中可改。
- 其他状态只读且服务端拒写。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-003 备注长度边界

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备500字及501字内容。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 分别保存含首尾空格备注

预期结果：

- 按服务端去空格后字数校验。
- 500字通过、501字拒绝。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-004 备注版本冲突与重放

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两端持有同demandVersion。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 一端成功
2. 另一端旧版本保存
3. 复用幂等键改内容

预期结果：

- 旧版本和改写重放拒绝。
- 已保存内容不覆盖。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-005 工单版本与备注版本独立

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：备注草稿未保存；后台改变订单履约状态但仍可改备注。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 触发后台自动刷新
2. 再保存草稿

预期结果：

- 刷新不静默替换草稿demandVersion。
- 冲突明确要求重新确认。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-006 上传失败重试和忽略

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：备注选择图片或视频上传失败。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 重试
2. 或忽略该附件后保存

预期结果：

- 失败附件不作为有效媒体提交。
- 重试按稳定服务ID归属。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-007 媒体用途归属与订单项完整性

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：持有他人媒体、头像用途媒体及非法item集合。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 提交跨客户媒体、重复或缺漏orderItem

预期结果：

- 拒绝并保持原备注。
- 历史记录与正文同事务。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F07-008 离页和身份变更中断

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：选择媒体后延迟返回，随后身份会话改变。

数据集：IDENTITIES, CATALOG, ORDER_STATES, MEDIA。

操作步骤：

1. 继续触发旧上传或保存回调

预期结果：

- 旧客户文件不得上传或回写到新会话。
- 当前编辑状态安全恢复。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-mini-checkout.cjs](../../scripts/test-mini-checkout.cjs)、[demand_integration_test.go](../../apps/server-go/internal/order/demand_integration_test.go)。不代表以上全部用例已覆盖。

## F08 付款与支付异常恢复

参与角色：客户A、支付桥接服务。

流程：本地模拟与真机真实通道分开；通知或查单驱动入账，前端成功回调不直接记账。

### TC-F08-001 本地模拟成功

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：local环境回环监听且显式启用MOCK。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 创建待付款订单
2. 选择模拟成功

预期结果：

- 生成MOCK交易并入账一次。
- 实付满足确认门槛。
- 真实收款汇总排除。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-002 模拟取消失败和处理中

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：三张独立待付款订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 分别选择CANCEL、FAIL、PENDING

预期结果：

- 不增加paid_amount。
- 不显示已支付。
- 可继续恢复或重试。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-003 真机不得降级模拟

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：真机环境真实通道未启用或真实预支付失败。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 点击付款
2. 注入失败

预期结果：

- 不得调用MOCK接口。
- 订单保持真实状态。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-004 生产与代理模拟入口关闭

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：非local环境或请求含代理头。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 访问mock接口并尝试MOCK Prepare

预期结果：

- 不注册入口或拒绝。
- 不能通过代理伪造回环模拟收款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-005 预支付并发租约与复用

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同一订单尚未成功收款。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 并发Prepare及预支付
2. 保存预支付标识后重试

预期结果：

- 同订单只有一个有效收款尝试。
- 复用标识和商户单号。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-006 支付凭据篡改与过期

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：持有有效短时ticket。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 改金额、客户、AppID、订单或到期后重放

预期结果：

- 全部拒绝。
- 渠道金额和OpenID只来自可信Go数据。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-007 服务签名和渠道验签

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：测试密钥及原始通知样本。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 改路由、方法、时间戳、body、公钥ID、签名和密文

预期结果：

- 伪造消息不能入账。
- 无效微信RSA或AES认证失败可追踪。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-008 明文成功通知不能入账

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：构造貌似成功的明文通知。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 向桥接服务发送通知
2. 渠道查单返回未付

预期结果：

- 只触发独立查单。
- 不依据明文字段改paid_amount。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-009 重复成功通知与并发查询

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同一真实签名交易成功事件。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 重复通知12次并执行查询恢复

预期结果：

- 支付流水、订单实付和审计只生效一次。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-010 支付取消与迟到收款竞争

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：订单取消与可信支付成功同时发生。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 交错执行取消、关单和成功通知

预期结果：

- 真实收款不丢失。
- 已取消订单保留取消并提示人工退款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-011 超时关单与渠道不存在宽限

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：订单已过期，渠道未付或查无交易。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 运行Reconcile
2. 测试到期前后及5分钟宽限边界

预期结果：

- 未付按关单复查收敛。
- 查无交易不能过早丢弃迟到收款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-012 前端断网和付款结果未知

优先级 `P0` · 层级 `E2E` · 环境 `SIGNED_CHANNEL_STUB` · 执行 `NOT_RUN`

前置条件：微信收银台成功后客户端断网。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 恢复网络
2. 打开订单
3. 由通知或查单补偿

预期结果：

- 以服务端最终结果显示已付。
- 不重复扣款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-013 暂停新收款保留在途处理

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：真实通道开启，已有在途交易。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 开启CollectionPaused
2. 发起新付款
3. 处理旧通知查询退款

预期结果：

- 只阻止新收款。
- 在途入账、查单和退款仍可处理。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F08-014 真实小额付款和回调路由

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_PAY_REAL` · 执行 `NOT_RUN`

前置条件：已配置商户绑定、CloudBase和HTTPS，受控小额订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB, CLOCK。

操作步骤：

1. 真机支付
2. 核对微信交易与数据库
3. 重复投递真实通知

预期结果：

- 实际扣款一次。
- 权威金额一致。
- 通知可达并可重试。

阻断关联 `G03`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-mini-payment.cjs](../../scripts/test-mini-payment.cjs)、[test.cjs](../../deploy/cloudbase/payment-bridge/test.cjs)、[integration_test.go](../../apps/server-go/internal/payment/integration_test.go)、[security_test.go](../../apps/server-go/internal/payment/security_test.go)。不代表以上全部用例已覆盖。

## F09 后台退款与退款对账

参与角色：退款管理员、支付桥接服务。

流程：具备payment.refund权限的后台人员申请部分或全额退款，处理中金额预留，最终事实由渠道通知或查询确定。

### TC-F09-001 全额与部分退款成功

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两张已成功付款订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 一张全退
2. 另一张部分退后查详情

预期结果：

- 退款金额准确。
- 展示REFUNDED或PARTIALLY_REFUNDED。
- 不删除收款事实。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-002 超过余额及非法金额拒绝

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已付100分且预留70分。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 申请31分、0分、负数和小数分退款

预期结果：

- 非法请求拒绝。
- 余额与原预留不改变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-003 并发退款不能超退

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：实付100分无已退金额。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 并发申请两笔70分退款

预期结果：

- 最多一笔受理。
- 可退余额为30分。

参数化数据：

```json
[
  {
    "input": {
      "paidCents": 100,
      "requests": [
        70,
        70
      ],
      "concurrent": true
    },
    "expected": {
      "acceptedCount": 1,
      "reservedOrRefundedCents": 70,
      "availableCents": 30
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-004 退款幂等键重放与改写

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：一个退款申请已受理。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 同键同金额重复
2. 再用同键改金额或原因

预期结果：

- 重复返回同一退款事实。
- 改写拒绝。
- 不重复预留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-005 渠道受理后异步成功

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：退款初始返回PROCESSING。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 显示处理中
2. 延迟成功通知或查单

预期结果：

- 只有可信成功后计入refunded_amount。
- 页面不把受理当退款完成。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-006 退款异常保持预留

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：退款进入ABNORMAL或网络未知。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 再次申请余款
2. 运行退款复核

预期结果：

- 异常金额仍被预留。
- 不得重新分配同一余额。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-007 权限和跨组织退款隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：只读管理员及另一组织退款管理员。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 访问付款记录
2. 调用退款接口

预期结果：

- 无payment.refund者拒绝退款。
- 不能退款他组织订单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F09-008 真实全额和部分退款

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_PAY_REAL` · 执行 `NOT_RUN`

前置条件：已实际付款且商户退款能力可用。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, PAYMENT_SIGNED_STUB。

操作步骤：

1. 分别申请真实部分、全额退款
2. 核对退款成功渠道账

预期结果：

- 本地及微信金额状态一致。
- 无超退。
- 记录真实凭证。

阻断关联 `G03`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[integration_test.go](../../apps/server-go/internal/payment/integration_test.go)。不代表以上全部用例已覆盖。

## F10 客户订单查询与重新下单

参与角色：客户A。

流程：客户按支付派生阶段查看本人订单、工单、时间线和证据；被打回订单可复制服务到购物车重新提交。

### TC-F10-001 待付款为展示派生阶段

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：新订单主状态PENDING_CONFIRMATION、实付不足。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 查看我的待付款、待服务及订单详情
2. 付款后再刷新

预期结果：

- 未付展示待付款。
- 付清后待服务。
- 不把数据库主状态改为PENDING_PAYMENT。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-002 订单列表筛选与多工单进度

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有不同状态及多工单订单。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 从各状态快捷入口进入
2. 查看详情

预期结果：

- 只显示本人对应阶段。
- 完成工单数与订单聚合状态一致。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-003 时间线与客户可见证据

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：一个工单有可见和内部证据。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 客户打开详情和时间线

预期结果：

- 展示完整已允许进度。
- 内部不可见媒体不泄露。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-004 被打回后重新下单

优先级 `P0` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：取消订单有打回原因，SKU仍可买。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 点击重新下单
2. 查看购物车并提交新订单

预期结果：

- 复制当前可售服务。
- 原订单保持取消。
- 新订单独立支付。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-005 重新下单时SKU下架或改价

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：被打回订单含下架或新版本SKU。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 点击重新下单

预期结果：

- 明确提示不可购买或使用当前有效版本确认。
- 不静默按旧价扣款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-006 订单越权和不存在ID

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有订单，B已登录。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. B读A订单工单、备注、时间线
2. 读取不存在ID

预期结果：

- 拒绝且不返回A联系人、地址、图片。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F10-007 订单量超过当前列表上限

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有超过50个订单，目标订单位于第51条以后。

数据集：IDENTITIES, ORDER_STATES, CATALOG。

操作步骤：

1. 打开全部订单及各状态入口
2. 查找目标订单

预期结果：

- 应可发现或分页访问全部目标订单。
- 当前小程序固定取50条，作为待补齐验收目标。

阻断关联 `G08`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[f6_test.go](../../apps/server-go/test/integration/f6_test.go)。不代表以上全部用例已覆盖。

## F11 后台登录改密和退出

参与角色：后台管理员。

流程：后台Cookie会话与CSRF保护，首次改密后访问业务，退出或账号变更撤销会话。

### TC-F11-001 有效登录与会话Cookie

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：管理员ACTIVE且已改密。

数据集：IDENTITIES。

操作步骤：

1. 登录
2. 请求auth/me和业务接口

预期结果：

- 返回本人组织和权限。
- HttpOnly会话生效。
- 浏览器不保存Basic密码。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-002 首次登录强制改密

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：must_change_password为true。

数据集：IDENTITIES。

操作步骤：

1. 登录后调用业务接口
2. 修改密码后重新进入

预期结果：

- 改密前业务返回423。
- 改密成功后可访问。
- 旧凭据失效。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-003 错误密码与禁用账号

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：分别使用错误密码和DISABLED账号。

数据集：IDENTITIES。

操作步骤：

1. 提交登录

预期结果：

- 统一凭据失败。
- 无有效会话。
- 不返回密码摘要。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-004 CSRF缺失和篡改

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已有有效Cookie会话。

数据集：IDENTITIES。

操作步骤：

1. 不带或伪造X-CSRF-Token执行写接口

预期结果：

- 拒绝修改。
- 合法CSRF可正常操作。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-005 改密校验与会话撤销

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：持有两个会话。

数据集：IDENTITIES。

操作步骤：

1. 用错误旧密码、弱新密码提交
2. 再正确改密

预期结果：

- 非法改密不改变密码。
- 成功后旧会话按实现撤销。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-006 退出与会话过期

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已登录并有页面缓存。

数据集：IDENTITIES。

操作步骤：

1. 退出
2. 重放旧Cookie
3. 设置会话过期后访问

预期结果：

- 旧会话拒绝。
- 清理前端登录状态。
- 不继续显示可操作业务。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F11-007 生产Cookie与开发认证限制

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：生产配置。

数据集：IDENTITIES。

操作步骤：

1. 检查Secure属性
2. 尝试Basic和演示凭据

预期结果：

- 生产Cookie必须Secure。
- 本地兼容认证不得在生产生效。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[session_test.go](../../apps/server-go/internal/platform/auth/session_test.go)。不代表以上全部用例已覆盖。

## F12 后台角色权限用户和审计

参与角色：租户管理员、只读管理员、平台管理员。

流程：创建角色分配菜单和操作权限，创建用户启停重置，授权以服务端为准并留审计。

### TC-F12-001 创建角色分配权限与用户

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：租户管理员有角色和用户管理权限。

数据集：IDENTITIES。

操作步骤：

1. 建只读角色
2. 分配订单查看
3. 创建用户并赋角色
4. 登录新用户

预期结果：

- 只见授权菜单。
- 允许读订单。
- 不能确认订单或退款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-002 角色权限修改与缓存收敛

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：用户已有角色和有效会话。

数据集：IDENTITIES。

操作步骤：

1. 撤销权限
2. 待缓存失效或主动失效后重试

预期结果：

- 服务端撤权生效。
- 不能只依赖前端隐藏菜单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-003 角色删除和内置角色约束

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备被用户引用角色及内置管理员角色。

数据集：IDENTITIES。

操作步骤：

1. 尝试删除、禁用或改写受保护角色

预期结果：

- 按服务端约束拒绝危险操作。
- 不产生悬空授权。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-004 账号停用与密码重置

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：目标后台用户已登录。

数据集：IDENTITIES。

操作步骤：

1. 停用目标账号
2. 重置密码
3. 检查旧会话

预期结果：

- 旧会话不能继续业务操作。
- 重置后要求改密。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-005 跨组织账号角色隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两个组织各有用户角色。

数据集：IDENTITIES。

操作步骤：

1. A管理员读写B用户、角色和权限关系

预期结果：

- 拒绝跨组织操作。
- 不继承另一组织Casbin域权限。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-006 查看客户订单需叠加权限

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：角色只有customer.view而无order.view。

数据集：IDENTITIES。

操作步骤：

1. 查看客户列表详情
2. 查看该客户最近订单

预期结果：

- 客户基本信息可见。
- 订单接口拒绝。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-007 审计写失败事务回滚

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：独立故障注入库；管理员密码重置审计写入失败。

数据集：IDENTITIES。

操作步骤：

1. 执行重置或权限变更

预期结果：

- 业务写入和会话撤销按事务回滚。
- 不出现无审计的成功变更。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F12-008 逐路由未授权矩阵

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：从routes.json读取所有ADMIN、WORKER、CUSTOMER保护路由。

数据集：IDENTITIES。

操作步骤：

1. 分别用匿名、过期会话、错误角色执行
2. 写操作提供合法请求形状

预期结果：

- 保护边界拒绝访问。
- 无越权副作用。
- 条件路由遵循条件注册规则。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[service_test.go](../../apps/server-go/internal/authorization/service_test.go)、[logging_integration_test.go](../../apps/server-go/internal/admin/logging_integration_test.go)。不代表以上全部用例已覆盖。

## F13 经营概览与快捷入口

参与角色：概览管理员。

流程：当前组织按北京时间展示今日指标、七日趋势和运营状态数量，收退款排除模拟交易。

### TC-F13-001 今日指标和七日补零

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：北京时间零点前后订单支付退款及新增客户数据。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 读取概览

预期结果：

- 按各事实发生时间归日。
- 连续7日。
- 无记录日补零。
- 今日与末行一致。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F13-002 真实和模拟金额口径

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：真实收款26900分、MOCK9000分、真实退款2900分。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 读取概览并打开页面

预期结果：

- 真实收款269.00元、退款29.00元、净收款240.00元。
- 下单额不等于收入。

参数化数据：

```json
[
  {
    "input": {
      "ordersCents": 35900,
      "wechatPaidCents": 26900,
      "mockPaidCents": 9000,
      "wechatRefundCents": 2900
    },
    "expected": {
      "paidCents": 26900,
      "refundCents": 2900,
      "netCents": 24000
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F13-003 跨日退款可为负净额

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：昨天已收款，今日只有成功退款。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 读取今日指标和趋势

预期结果：

- 退款计今日。
- 净收款允许负数。
- 不回写昨天付款额。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F13-004 权限和组织隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：有dashboard.view与无此权限两账号。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 直接访问概览
2. 伪造orgId查询参数

预期结果：

- 无权限403。
- 有权限仅当前组织。
- 响应no-store且无客户隐私字段。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F13-005 待办状态筛选跳转

优先级 `P1` · 层级 `WEB_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备待确认订单和待派工单。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 点击各查看处理
2. 刷新目标页
3. 浏览器后退

预期结果：

- 订单或工单列表携带正确状态筛选。
- 返回刷新不丢筛选。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F13-006 加载失败和旧数据提示

优先级 `P1` · 层级 `WEB_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：首次请求失败；后续成功；再次刷新失败。

数据集：IDENTITIES, DASHBOARD, CLOCK。

操作步骤：

1. 打开概览
2. 重试
3. 再刷新

预期结果：

- 首次失败不显示伪造0。
- 后续失败标记上次数据。
- 可重试。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[dashboard_test.go](../../apps/server-go/internal/dashboard/dashboard_test.go)、[dashboard_integration_test.go](../../apps/server-go/internal/app/dashboard_integration_test.go)。不代表以上全部用例已覆盖。

## F14 服务分类和SKU发布

参与角色：目录管理员。

流程：分类统一维护；SKU草稿编辑和发布形成版本快照，客户端消费已发布固定价服务。

### TC-F14-001 分类新增改序与启停

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：有catalog.category.manage权限。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 新增分类
2. 修改排序
3. 停用再启用

预期结果：

- 后台状态保存。
- 小程序读取可用分类。
- SKU不能选停用分类。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-002 SKU草稿到发布

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：合法名称、单位、说明、价格、分类和主图。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 保存草稿
2. 发布
3. 读取公开详情

预期结果：

- 草稿不公开。
- 发布生成完整版本快照和公开媒体。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-003 发布必填与字段长度

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：每次缺少或超长一个发布字段。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 分别发布缺名称、单位、说明、分类、主图和价格的草稿

预期结果：

- 返回字段错误。
- 不产生残缺发布版本。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-004 固定价格边界

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备0、1、99999999、100000000分及非FIXED模式。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 保存和发布

预期结果：

- 草稿与发布按各自约束。
- 发布价为1至99999999分。
- 仅FIXED。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-005 附图顺序和数量

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：主图及0至6张附图。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 保存并发布0、5、6张配置
2. 读取详情

预期结果：

- 最多5附图。
- 顺序稳定。
- 超限拒绝。
- 媒体用途合法。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-006 发布幂等和并发编辑

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两端持有相同SKU版本。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 并发修改
2. 相同内容再发布

预期结果：

- 旧版本修改冲突。
- 不生成混合或重复业务快照。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-007 下架再发布与历史快照

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：SKU已有历史订单。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 下架
2. 再发布
3. 查看历史订单与新详情

预期结果：

- 历史服务说明价格不变。
- 新购买取新有效快照。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F14-008 目录写入跨组织隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：组织B管理员持有A分类SKU和媒体ID。

数据集：IDENTITIES, CATALOG, MEDIA。

操作步骤：

1. 调用创建修改发布接口

预期结果：

- 验收目标为组织隔离。
- 当前目录校验含org_id=1硬编码，需实际验证修正。

阻断关联 `G09`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[simple_service_integration_test.go](../../apps/server-go/internal/catalog/simple_service_integration_test.go)、[publish_integration_test.go](../../apps/server-go/internal/catalog/publish_integration_test.go)。不代表以上全部用例已覆盖。

## F15 工种技能字典

参与角色：师傅管理员。

流程：维护工种与技能的增改启停删除和引用约束，用于师傅档案与候选匹配。

### TC-F15-001 新增工种和技能关联

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已有管理权限。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 新建工种
2. 在该工种下新建技能
3. 编辑名称

预期结果：

- 关联和展示正确。
- 同组织名称等约束符合接口。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F15-002 启停字典与可选列表

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：工种或技能被师傅使用。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 停用后打开师傅编辑和派单筛选
2. 再启用

预期结果：

- 可选列表反映状态。
- 历史档案不被无声删除。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F15-003 引用字典删除保护

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：一个工种或技能已被引用。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 尝试删除
2. 再删除未引用项

预期结果：

- 引用项按约束拒删。
- 未引用项可删。
- 无孤立关联。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F15-004 无权限和跨组织写入

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：只读用户和B组织用户。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 修改删除A字典
2. 伪造关联工种ID

预期结果：

- 拒绝越权或无效关联。
- 字典不变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

## F16 师傅档案启停和账号重置

参与角色：师傅管理员。

流程：师傅草稿完善后启用，工种技能和媒体可维护，停用可保留或退回未开工作业；改号重置撤销会话。

### TC-F16-001 新增师傅草稿与启用

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：独立手机号、工种和技能可用。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 保存草稿
2. 补齐资料并启用

预期结果：

- 分配师傅编号。
- 生成初始密码及强制改密状态。
- 启用后可候选派单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-002 手机号唯一和格式

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同组织已有手机号。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 重复新增、修改为已用号或非法号

预期结果：

- 拒绝且原档案不变。
- 不产生共享账号。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-003 编辑技能照片和证书

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：ACTIVE师傅有旧version。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 编辑工种技能和上传媒体
2. 保存
3. 读取历史

预期结果：

- 档案关联和历史完整。
- 手机号脱敏展示。
- 旧版本写入冲突。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-004 改手机号及重置密码

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：师傅有有效会话。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 后台改号或重置密码
2. 重放旧Token

预期结果：

- 密码版本前进。
- 旧会话撤销。
- 新登录要求改密。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-005 停用并保留工单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：师傅有待接、待上门、服务中工单。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 用KEEP_ASSIGNMENTS停用

预期结果：

- 禁止新派单和登录。
- 旧分配不自动删除。
- 未完成工单可由运营处理。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-006 停用并退回未开工工单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同上三种状态。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 用RETURN_NOT_STARTED停用

预期结果：

- 仅待接和待上门退回待派单。
- 已开工保留。
- 预约及历史可追踪。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F16-007 并发停用和派单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：调度取得ACTIVE候选后后台停用。

数据集：IDENTITIES, WORKFORCE, MEDIA, ORDER_STATES。

操作步骤：

1. 并发执行派单与停用

预期结果：

- 事务最终不向已停用师傅产生非法新分配。
- 失败明确。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

## F17 师傅登录首次改密与会话

参与角色：师傅A、师傅B。

流程：手机号密码登录；首次或重置后先改密，后续访问本人作业；退出、过期或停用使会话失效。

### TC-F17-001 首次登录限制业务操作

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：ACTIVE师傅must_change_password为true。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 初始密码登录
2. 直接调用工单接口
3. 完成改密后重登

预期结果：

- 改密前工单接口423。
- 改密后才进入作业。
- 旧Token失效。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F17-002 错误密码草稿停用账号

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：分别使用错误密码、DRAFT、DISABLED师傅。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 提交登录

预期结果：

- 拒绝并无有效Token。
- 不暴露密码或内部状态。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F17-003 改密字段校验

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已登录师傅。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 错误当前密码、两次不一致、少于8位提交
2. 再合法提交

预期结果：

- 错误不变更密码。
- 合法密码成功后重新登录。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F17-004 退出过期与后台重置

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：师傅持有两个会话。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 退出一个
2. 模拟会话过期
3. 后台重置账号

预期结果：

- 被撤销或过期Token不可访问。
- 重置后的旧密码和会话均失效。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F17-005 两位师傅工单和媒体隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A与B分别分配工单。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. B查询A详情、命令、凭证上传下载

预期结果：

- 拒绝所有越权操作。
- A工单和媒体不变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F17-006 生产拒绝开发Token

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：生产环境关闭WorkerDevToken。

数据集：IDENTITIES, WORKFORCE。

操作步骤：

1. 用local-worker-*请求作业

预期结果：

- 不得通过认证。
- 真实师傅登录仍按正常流程。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[worker_session_test.go](../../apps/server-go/internal/platform/auth/worker_session_test.go)。不代表以上全部用例已覆盖。

## F18 后台确认和打回订单

参与角色：订单管理员。

流程：待确认订单付款满足门槛后生成工单；未付或已全退且无工单的订单可打回，原因保留。

### TC-F18-001 已付款订单确认生成工单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待确认多服务订单已全付且无退款。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 确认订单
2. 检查订单项和工单项映射

预期结果：

- 状态进入FULFILLING。
- 工单待派单。
- 所有订单项有映射且不丢快照。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-002 未付部分退款或退款中禁止确认

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：分别准备未付、部分退及退款中订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 调用确认接口

预期结果：

- 返回ORDER_PAYMENT_REQUIRED。
- 不生成工单。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-003 历史免付订单兼容

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：payment_required=false的历史订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 确认订单

预期结果：

- 按历史豁免继续履约。
- 不伪造新的微信收款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-004 确认重试与并发版本

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同一待确认订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 相同幂等键重放
2. 两端相同version并发确认

预期结果：

- 不重复建工单。
- 冲突不写部分履约数据。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-005 打回原因与已付款门槛

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：无工单待确认订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 空原因打回
2. 有未退实付时打回
3. 全退后打回

预期结果：

- 空原因拒绝。
- 未退实付返回ORDER_REFUND_REQUIRED。
- 满足条件才取消并保留原因。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-006 已有工单不能直接打回

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：订单已确认有履约工单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 调用订单reject接口

预期结果：

- 拒绝。
- 不能绕过工单状态控制直接取消履约。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F18-007 订单查询筛选分页与详情

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多状态多日期订单。

数据集：IDENTITIES, ORDER_STATES, PAYMENT_LOCAL, CATALOG。

操作步骤：

1. 按关键字、联系人、状态、日期和分页查询

预期结果：

- 范围和条数正确。
- 手机号列表脱敏。
- 详情与快照一致。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[integration_test.go](../../apps/server-go/internal/payment/integration_test.go)。不代表以上全部用例已覆盖。

## F19 派单改派改约收回

参与角色：调度管理员。

流程：待派工单选候选师傅；预约冲突或过期阻止派单，部分前置状态支持改派改约收回。

### TC-F19-001 候选匹配与正常派单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：未来预约待派工单；有空闲ACTIVE师傅。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 查候选并选择师傅
2. 派单

预期结果：

- 返回工种技能匹配信息。
- 状态PENDING_ACCEPT。
- 预约与历史落库。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-002 停用师傅与技能不匹配拒绝

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：存在技能要求且候选无任一匹配，另一候选已停用。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 分别强行派单

预期结果：

- 拒绝且工单仍待派。
- 有部分技能匹配是否足够按当前实现单独记录。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-003 预约时段冲突与并发派单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同师傅同一日期时段两个工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 顺序及并发派单

预期结果：

- 不产生重复占用的非法分配。
- 冲突明确。
- 特别验证并发事务竞争。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-004 过期或缺失预约

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待派工单预约已结束或缺失。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 派单
2. 重新预约到合法时段后再派

预期结果：

- 原请求拒绝。
- 改约后可派。
- 历史保留新旧时间。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-005 改派前置状态和原因

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待接、待上门、REWORK_REQUIRED工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 带原因改派
2. 再对服务中或完成工单改派

预期结果：

- 允许的前置状态转待接。
- 原因记录。
- 不允许状态拒绝。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-006 后台收回派单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待接工单已分配师傅。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 填原因收回
2. 师傅再读旧工单

预期结果：

- 恢复待派。
- 清除分配但保留客户预约。
- 旧师傅失去操作权限。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-007 改约冲突与版本过期

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两端持有同version，目标时段有占用。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 冲突时段改约
2. 再用旧version改约

预期结果：

- 冲突及版本错误不改时间。
- 新version成功后可查询历史。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-008 旧订单预约兼容

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：工单appointment为空，订单预约存在。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 查询列表详情和候选
2. 派单

预期结果：

- 回退订单预约用于展示和校验。
- 不错误显示待确认日期。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F19-009 后台页面处理入口完整性

优先级 `P0` · 层级 `WEB_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备待改派、REWORK_REQUIRED及待客服确认工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 打开履约列表详情并尝试对应处理

预期结果：

- 应有可达处理入口。
- 当前页面未完整暴露改派和客服处理，作为待补齐目标。

阻断关联 `G05`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F20 师傅作业接单到开工

参与角色：师傅A。

流程：本人待接工单接单后待上门，标记到达再开始服务；拒单、沟通改期和退回调度是独立分支。

### TC-F20-001 接单到达开始服务主链路

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A本人未过期待接工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. ACCEPT
2. ARRIVE
3. START

预期结果：

- 依次PENDING_ARRIVAL、ARRIVED、IN_SERVICE。
- 每步version前进并留历史。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-002 拒绝接单和原因校验

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有待接工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 空原因REJECT
2. 填写原因REJECT

预期结果：

- 空原因拒绝。
- 成功回待派单并解除当前分配。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-003 师傅改期需沟通确认

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有待接或待上门工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 未确认沟通时改期
2. 确认后改合法日期时段

预期结果：

- 缺确认拒绝。
- 成功更新预约且留痕。
- 冲突不改原时段。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-004 师傅退回调度

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有待接或待上门工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 填写原因退回

预期结果：

- 工单待派。
- 保留预约。
- A不可继续执行旧分配。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-005 预约结束禁止接单到达开工

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：冻结到预约结束边界。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 分别对待接、待上门、已到达调用命令

预期结果：

- 过期动作拒绝。
- 不能通过客户端旧页面绕过。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-006 非法状态跳步与未知命令

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待接工单。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 直接START或提交未知命令
2. 完成后再次ARRIVE

预期结果：

- 拒绝跳步或未知命令。
- 无伪造历史和金额改变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-007 命令幂等与版本冲突

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同版本合法ACCEPT请求。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 同键同请求重放
2. 同键改命令或旧版本再写

预期结果：

- 不得重复迁移。
- 不同请求或旧版本返回冲突。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-008 本人近期工单概览和列表

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A有接单、上门、服务、QA和总监审核状态记录。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 进入工作台和列表

预期结果：

- 按返回近期工单统计。
- 待审核包含两级审核。
- 不声称固定零数据或今日全量。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-009 师傅工单超过100条

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：本人分配超过100条，旧的未完成工单位于截断之外。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 访问工单列表并查找旧未完成工单

预期结果：

- 应能完整找到待办。
- 当前接口固定取前100条，作为待补齐目标。

阻断关联 `G08`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F20-010 拨打客户电话

优先级 `P1` · 层级 `PLATFORM` · 环境 `WECHAT_DEVICE` · 执行 `NOT_RUN`

前置条件：本人已分配工单含联系电话。

数据集：IDENTITIES, WORKFORCE, ORDER_STATES, CLOCK。

操作步骤：

1. 真机点击拨打
2. 取消系统拨号确认

预期结果：

- 号码与详情一致。
- 取消不改工单状态。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F21 现场凭证上传绑定和权限

参与角色：师傅A、客户A。

流程：凭证先上传再按工单项和组号绑定，校验归属及用途；客户只读允许公开给本人的凭证。

### TC-F21-001 每项一组服务前后凭证

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多服务工单处于可上传阶段。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 为每个workOrderItem的unitNo=1上传BEFORE及AFTER并绑定

预期结果：

- 正确关联。
- 客户可见配置生效。
- 工单项不串资料。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F21-002 计价数量不增加必需凭证组

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：工单项quantity为100小时或面积单位。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 只为该项上传第一组完整前后图

预期结果：

- 不要求100组。
- 额外组为选填。
- 完工门槛按服务项核对。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F21-003 组号阶段重复和错项

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：工单含两服务项及已绑定凭证。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 提交非法组号、阶段、另一工单项和重复绑定

预期结果：

- 按接口约束拒绝或稳定去重。
- 不覆盖错误服务凭证。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F21-004 上传后绑定失败恢复

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：上传成功但绑定网络失败。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 重试绑定并刷新详情

预期结果：

- 不重复生成同一必需组。
- 已上传媒体不会误关联到别项。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F21-005 跨师傅跨工单与媒体用途隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：B有另一工单和头像用途媒体。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. A绑定B媒体或错误用途媒体
2. B读A媒体

预期结果：

- 拒绝。
- 客户不可读取隐藏或他人证据。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F21-006 媒体文件边界和伪造类型

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：JPEG/PNG/WebP、10MiB上下界及伪扩展名。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 分别上传凭证图片和非法类型

预期结果：

- 合法图片接受。
- 超限和签名不符拒绝。
- 无文件路径泄露。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F22 提交完工和重试

参与角色：师傅A。

流程：服务中且每项第一组前后凭证齐全，说明5至1000字，提交后进入质检初审并启动7天客户验收期限。

### TC-F22-001 凭证齐全提交完工

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：IN_SERVICE且每项第一组完整。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 填写有效说明并提交

预期结果：

- 进入WAITING_QA_AUDIT。
- 客户验收PENDING。
- 内部PENDING_QA。
- 生成新attempt及7天到期时间。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F22-002 缺少任一服务前后凭证

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多项中一项缺BEFORE或AFTER。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 提交完工

预期结果：

- 返回COMPLETION_EVIDENCE_INCOMPLETE。
- 不生成提交记录和新验收期限。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F22-003 完工说明长度边界

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：凭证齐全。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 依次提交4、5、1000、1001字说明

预期结果：

- 仅5至1000字通过。
- 失败不改工单状态。

参数化数据：

```json
[
  {
    "input": {
      "trimmedRuneCount": 4
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "trimmedRuneCount": 5
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "trimmedRuneCount": 1000
    },
    "expected": {
      "accepted": true
    }
  },
  {
    "input": {
      "trimmedRuneCount": 1001
    },
    "expected": {
      "accepted": false
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F22-004 相同幂等键重复与改写

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：合法完工请求已成功。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 同键同请求并发重放
2. 再改说明重放

预期结果：

- 提交attempt只加一次。
- 改写报幂等冲突。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F22-005 错误版本非本人和错误状态

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备他人工单、旧version、已完成工单。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 分别调用submit-completion

预期结果：

- 拒绝。
- 不产生伪完工、证据或历史。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F22-006 已开工超过预约仍可完工

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：开工发生于合法时段且目前超时。

数据集：IDENTITIES, ORDER_STATES, MEDIA。

操作步骤：

1. 运行自动收回
2. 补证据并提交

预期结果：

- 已开工工单不被自动收回。
- 允许按实际完成服务提交。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F23 客户验收和内部两级审核

参与角色：客户A、质检员、总监。

流程：提交完工后客户验收与QA再DIRECTOR审核并行；两边通过才正常完结；任一驳回进入对应异常分支。

### TC-F23-001 客户先通过内部后通过

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：刚提交完工。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 客户ACCEPT
2. QA通过
3. 总监通过

预期结果：

- 客户通过后仍不能提前COMPLETED。
- 最终工单FINISHED并正常结案。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-002 内部先通过客户后通过

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：刚提交完工。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. QA通过
2. 总监通过
3. 客户ACCEPT

预期结果：

- 内部通过后WAITING_ACCEPTANCE。
- 客户通过后FINISHED。
- 订单聚合正确。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-003 审核跳级和过期版本

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：内部PENDING_QA。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 直接总监通过
2. 再用旧version执行QA

预期结果：

- 跳级和旧版本拒绝。
- 不存在虚构审核记录。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-004 客户拒绝验收

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：QA或总监审核中或待客户验收。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 空原因REJECT
2. 有原因REJECT

预期结果：

- 空原因拒绝。
- 成功后REWORK_REQUIRED、customerAcceptanceStatus=REJECTED。
- 记录二次上门结案状态。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-005 QA或总监驳回

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备相应内部审核阶段。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 空原因驳回
2. 填写原因驳回

预期结果：

- 空原因拒绝。
- 成功后WAITING_CUSTOMER_SERVICE_CONFIRMATION。
- 不是直接退回服务中。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-006 纯质检角色最小权限

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：账号仅有fulfillment.qa_review和必要查看权限。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 从页面或internal-review?level=QA执行初审

预期结果：

- 目标为质检独立完成QA而不能总监审核。
- 当前路由统一映射director_review，需修正或澄清。

阻断关联 `G04`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-007 客户和审核并发互斥

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：客户及审核持有同工单version。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 并发客户拒绝与内部通过
2. 刷新后重试

预期结果：

- 一个旧version写入冲突。
- 不出现客户已拒但工单正常完成。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-008 客户验收不得读取他人工单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A和B分别有工单。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. B对A工单ACCEPT或REJECT

预期结果：

- 拒绝且验收历史不变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-009 7天未操作自动验收

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：验收PENDING、closure=OPEN，内部已通过或仍审核中。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 推进到到期前后
2. 运行AutoAcceptDue

预期结果：

- 到期前不自动验收。
- 到期后AUTO_ACCEPTED。
- 内部未通过不能提前完成。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-010 自动验收陈旧候选并发

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：任务读到候选后用户或后台更新version。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 再执行该旧候选
2. 重复运行任务

预期结果：

- 旧候选不写验收或事件。
- 成功的验收只记录一次。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F23-011 多工单订单聚合

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同订单含完成、履约中和待验收工单。

数据集：IDENTITIES, ORDER_STATES, MEDIA, CLOCK。

操作步骤：

1. 逐个完成和验收
2. 读取订单

预期结果：

- 任一履约中优先为FULFILLING。
- 全部正常或异常完结才COMPLETED。
- 全取消才CANCELLED。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[status_test.go](../../apps/server-go/internal/fulfillment/status_test.go)、[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F24 后台客服确认与二次上门

参与角色：客服确认管理员、调度管理员、师傅A。

流程：后台客服确认是内部履约异常处理接口，区别于已移除的小程序在线客服；页面和二次上门闭环存在缺口。

### TC-F24-001 接口确认无需二次上门

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：工单WAITING_CUSTOMER_SERVICE_CONFIRMATION。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 用当前version提交NO_SECOND_VISIT及说明

预期结果：

- FINISHED_WITH_REVIEW_EXCEPTION。
- completionOutcome为CUSTOMER_CONFIRMED_NO_SECOND_VISIT。
- 历史保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F24-002 接口确认需要二次上门

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：同上。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 提交SECOND_VISIT_REQUIRED及说明

预期结果：

- SECOND_VISIT_PENDING。
- 记录说明和历史。
- 不伪装已完成。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F24-003 错误阶段决定版本或权限

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备服务中和旧version；无客服确认权限角色。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 分别调用客服确认

预期结果：

- 非法决定、阶段、版本或权限被拒绝。
- 无异常结案写入。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F24-004 客户拒收后的返工闭环

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：REWORK_REQUIRED工单已关联原凭证。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 后台安排师傅和预约
2. 接单开工补证据
3. 再次提交审核验收

预期结果：

- 应产生新提交attempt并保留旧证据审核。
- 当前后台缺完整操作入口，作为待补齐目标。

阻断关联 `G05`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F24-005 客服确认后第二次上门闭环

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：SECOND_VISIT_PENDING工单。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 尝试派单或改派
2. 完成第二次服务及验收

预期结果：

- 应可从二次上门进入可作业状态。
- 当前assign和reassign状态白名单未接该状态，待补齐。

阻断关联 `G06`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F24-006 后台可达客服确认入口

优先级 `P0` · 层级 `WEB_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：内部审核已驳回。

数据集：IDENTITIES, ORDER_STATES, WORKFORCE。

操作步骤：

1. 从履约列表详情寻找客服确认操作并提交

预期结果：

- 有可达入口且受权限控制。
- 当前只有接口没有对应页面处理按钮。

阻断关联 `G05`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

## F25 客户服务评价

参与角色：客户A。

流程：服务端以客户已验收为评价门槛，每次完工提交最多一次；小程序当前在工单完结后提供评价入口。

### TC-F25-001 完结后提交合法评价

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：客户已验收且工单FINISHED。

数据集：IDENTITIES, ORDER_STATES。

操作步骤：

1. 填写1至5星评价
2. 提交
3. 读取数据

预期结果：

- 保存到最新completion_submission。
- 不可重复创建。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F25-002 未验收和非法星级拒绝

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备未验收工单及合法工单。

数据集：IDENTITIES, ORDER_STATES。

操作步骤：

1. 提交0、6、负数星级
2. 未验收提交5星

预期结果：

- 非法星级或未验收均拒绝。
- 无评价记录。

参数化数据：

```json
[
  {
    "input": {
      "accepted": true,
      "stars": 0
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "accepted": true,
      "stars": 6
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "accepted": true,
      "stars": -1
    },
    "expected": {
      "accepted": false
    }
  },
  {
    "input": {
      "accepted": false,
      "stars": 5
    },
    "expected": {
      "accepted": false
    }
  }
]
```

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F25-003 重复评价和跨客户

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A已评价；B有有效会话。

数据集：IDENTITIES, ORDER_STATES。

操作步骤：

1. A再次提交
2. B评价A工单

预期结果：

- 重复返回冲突。
- B拒绝。
- 原评价不改变。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F25-004 接口和页面评价时点差异

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：客户已MANUAL_ACCEPTED但内部审核未结束。

数据集：IDENTITIES, ORDER_STATES。

操作步骤：

1. 调用评价API
2. 再检查页面评价按钮

预期结果：

- API可按已验收规则接受。
- 当前页面仅完结后显示，不宣称两者时点相同。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[f6_test.go](../../apps/server-go/test/integration/f6_test.go)。不代表以上全部用例已覆盖。

## F26 后台客户查询与活动统计

参与角色：用户查看管理员。

流程：查询微信客户及注册活跃统计、地址购物车用量和最近订单，手机号展示脱敏，订单查看需附加权限。

### TC-F26-001 列表筛选排序分页及手机号精确查询

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：多昵称手机号注册日期状态客户。

数据集：IDENTITIES, ORDER_STATES, CLOCK。

操作步骤：

1. 按昵称、完整手机号、日期、状态、有无订单及排序分页

预期结果：

- 过滤准确。
- 手机号展示掩码。
- 不接受模糊手机号泄露客户。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F26-002 注册活跃北京时间边界

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：零点前后注册和活动记录，含已删除客户。

数据集：IDENTITIES, ORDER_STATES, CLOCK。

操作步骤：

1. 读取overview及不同列表筛选

预期结果：

- 总体统计不随列表筛选变化。
- 注册含历史，活跃排除删除。
- 未来记录不计。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F26-003 客户详情和最近订单汇总

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：客户有完成取消订单及MOCK交易。

数据集：IDENTITIES, ORDER_STATES, CLOCK。

操作步骤：

1. 读取详情、订单和用量

预期结果：

- 数量按事实聚合。
- 实付汇总排除MOCK。
- 订单排序及头像权限正确。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F26-004 查看权限与组织隔离

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：仅customer.view用户以及他组织用户。

数据集：IDENTITIES, ORDER_STATES, CLOCK。

操作步骤：

1. 读取客户详情和订单
2. 伪造customerId

预期结果：

- 订单需order.view。
- 跨组织不可读。
- 没有代登录、改号或导出入口。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

## F27 公共私有媒体与清理

参与角色：客户A、师傅A、媒体管理员。

流程：SKU发布媒体可公开读，客户头像需求与工单证据按角色归属鉴权；被引用媒体不可直接删除。

### TC-F27-001 公开SKU图与私有需求媒体

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：SKU图已发布，A需求图未公开。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 匿名读取两种媒体

预期结果：

- 只公开发布快照引用的媒体。
- 私有图拒绝匿名读取。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F27-002 图片视频大小和内容校验

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：需求图10MiB上下界、视频50MiB上下界、伪造扩展名。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 通过需求、SKU、师傅媒体各入口上传

预期结果：

- 用途限制与大小限制正确。
- 非法内容不成为可用媒体。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F27-003 引用删除保护和未引用删除

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：媒体分别被SKU订单工单头像引用或完全未引用。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 尝试删除各媒体

预期结果：

- 引用媒体拒删。
- 合法未引用媒体可作废删除。
- 无断链业务记录。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F27-004 跨客户师傅管理员媒体权限

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备不同ownerType和组织媒体。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 逐角色下载和删除不同媒体

预期结果：

- 只允许归属及业务引用授权。
- 不可借ID访问他组织证件。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F27-005 上传中断存储失败与数据库失败

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：隔离媒体目录及故障注入。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 中断上传
2. 模拟磁盘或DB写失败

预期结果：

- 无被业务引用的半文件。
- 失败不返回可绑定媒体。
- 错误不泄露绝对路径。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F27-006 孤立头像24小时清理

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：未引用头像超过24h；另有新头像及被引用头像。

数据集：IDENTITIES, CATALOG, MEDIA, ORDER_STATES。

操作步骤：

1. 运行CollectAvatars两次

预期结果：

- 只清理到期且无引用头像。
- 重复执行安全。
- 保留现用头像。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[service_test.go](../../apps/server-go/internal/media/service_test.go)、[avatar_test.go](../../apps/server-go/internal/media/avatar_test.go)。不代表以上全部用例已覆盖。

## F28 定时任务和故障恢复

参与角色：系统任务。

流程：每分钟顺序执行payment_reconcile、avatar_cleanup、auto_recall、auto_acceptance；启动执行一轮，停止等待退出。

### TC-F28-001 自动收回过期未开工工单

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：待上门或已到达工单预约已结束。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 执行AutoRecallUnstartedDue
2. 再次执行

预期结果：

- 恢复待派并保留预约。
- 清除旧分配。
- 不重复追加成功历史。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F28-002 已开工工单不被收回

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：IN_SERVICE且预约已过。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 执行自动收回

预期结果：

- 状态和师傅分配保持。
- 可继续完成实际作业。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F28-003 支付和退款恢复重试

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：渠道首次不可用后恢复。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 连续执行Reconcile
2. 查询金额和next_check_at

预期结果：

- 退避与后续恢复生效。
- 真实事实只计一次。
- 未知结果不擅自失败。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F28-004 任务异常不会阻断后续轮次

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：任务函数可注入error和panic。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 触发错误或panic
2. 观察下一任务及下一轮

预期结果：

- 记录job.failed或panic。
- 服务可用。
- 后续任务可继续。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F28-005 多实例同时执行同一到期任务

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两服务实例共享隔离库。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 并发自动验收、收回、退款恢复

预期结果：

- 无重复验收和金额副作用。
- 每个实例任务存活可分别观测。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F28-006 任务及服务优雅停止

优先级 `P1` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：有正在运行的任务与请求。

数据集：CLOCK, ORDER_STATES, PAYMENT_SIGNED_STUB, MEDIA。

操作步骤：

1. 发出SIGTERM
2. 在关闭预算内等待

预期结果：

- 取消任务并等待退出。
- 已提交事务不丢失。
- 不截断已确认收款事实。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[logging_test.go](../../apps/server-go/internal/platform/logging/logging_test.go)、[worker_return_test.go](../../apps/server-go/internal/fulfillment/worker_return_test.go)。不代表以上全部用例已覆盖。

## F29 接口诊断日志与敏感数据

参与角色：三端用户、运维人员。

流程：请求参考号贯穿HTTP任务数据库业务日志，客户端可复制诊断信息；日志仅保留受控字段。

### TC-F29-001 请求ID生成校验与返回

优先级 `P1` · 层级 `UNIT` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：提供合法非法重复或缺失X-Request-Id。

数据集：IDENTITIES, OBSERVABILITY。

操作步骤：

1. 发送200、404、405、401及500请求

预期结果：

- 合法ID保留，非法重建。
- 响应及完成日志可关联。
- 路由记录模板。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F29-002 三端错误详情复制

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：API分别返回JSON错误、HTML、网络失败和上传下载错误。

数据集：IDENTITIES, OBSERVABILITY。

操作步骤：

1. 查看错误详情并复制

预期结果：

- 显示安全参考号和操作信息。
- 区分客户端ID。
- 不复制Cookie或Token。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F29-003 日志不含敏感信息

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：输入带Token、手机号、查询哨兵和支付密钥的错误。

数据集：IDENTITIES, OBSERVABILITY。

操作步骤：

1. 触发登录、媒体、DB错误和渠道错误
2. 扫描日志

预期结果：

- 不输出原始Code、Token、密钥、SQL参数、私有对象键。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F29-004 事务回滚不记成功事件

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：业务提交或审计写入失败。

数据集：IDENTITIES, OBSERVABILITY。

操作步骤：

1. 执行一次应失败的派单或权限变更

预期结果：

- DB回滚。
- 无成功业务日志。
- 错误可通过requestId查找。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F29-005 日志采集告警与恢复通知

优先级 `P0` · 层级 `PLATFORM` · 环境 `STAGING` · 执行 `NOT_RUN`

前置条件：隔离环境部署观测栈并配置真实接收渠道。

数据集：IDENTITIES, OBSERVABILITY。

操作步骤：

1. 模拟API失败、任务停跑、日志断流
2. 再恢复

预期结果：

- 告警和恢复实际送达。
- 可按ID定位。
- 保存证据。

阻断关联 `G10`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[test-log-diagnostics.mjs](../../scripts/test-log-diagnostics.mjs)、[middleware_test.go](../../apps/server-go/internal/platform/httpx/middleware_test.go)、[test_probe.py](../../deploy/observability/probe/test_probe.py)。不代表以上全部用例已覆盖。

## F30 初始化迁移部署与恢复

参与角色：运维人员。

流程：先隔离数据和迁移，再初始化必要账号与客户约束，部署配置验证后进行备份恢复和停收款演练。

### TC-F30-001 全新库迁移到当前版本

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：新建独立_test数据库。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 执行全部迁移
2. 检查schema版本和dirty标记
3. 启动测试服务

预期结果：

- 全部迁移成功且dirty=false。
- 健康检查数据库可达。
- 无业务数据清理误触发。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-002 一次性客户初始化预览执行重跑

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：全新专用可销毁库与媒体目录。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 先预览
2. 停止写入后execute
3. 再次execute
4. retry-media

预期结果：

- 预览只读。
- execute按清单清测试客户数据。
- 重跑拒绝整批删除。
- 媒体重试独立。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-003 旧库SKU重建升级保护

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：复制升级前库，有旧SKU及可选已有订单。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 在副本执行020和021迁移

预期结果：

- 有订单时拒绝且无删除。
- 无订单会重建SKU，必须按清单核对重建数据。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-004 支付事实存在时拒绝破坏性回滚

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：专用库有成功支付事实。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 尝试payment迁移Down
2. 按手册回滚应用

预期结果：

- 破坏账务回滚被拒绝。
- 应用回滚保留支付事实和兼容结构。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-005 生产配置启动链路

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：准备完整production配置及对象存储。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 加载配置并启动应用
2. 上传并读取受保护图片

预期结果：

- 目标为生产可启动且媒体可用。
- 当前禁止local而S3适配未包含，阻断项。

阻断关联 `G01`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-006 真实请求域名和两端发布配置

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_DEVICE` · 执行 `NOT_RUN`

前置条件：准备trial和release包。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 真机打开客户和师傅小程序
2. 访问API及上传下载

预期结果：

- 均使用真实HTTPS及合法域名。
- 当前占位域名与师傅localhost必须替换。

阻断关联 `G02`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-007 生产默认密码防护

优先级 `P0` · 层级 `API_DB` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：production配置未覆盖默认密码。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 执行配置校验及管理员初始化演练

预期结果：

- 目标为禁止公开默认密码。
- 当前校验值与默认12345678不一致，需修正。

阻断关联 `G11`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-008 数据库媒体和手机号密钥恢复

优先级 `P0` · 层级 `PLATFORM` · 环境 `STAGING` · 执行 `NOT_RUN`

前置条件：隔离库有订单付款及私有图片，密钥单独备份。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 做备份
2. 在另一隔离库和目录恢复
3. 读取历史数据

预期结果：

- 恢复后订单金额、媒体关联和手机号解密一致。
- 记录RPO/RTO与恢复耗时。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F30-009 只停新收款的发布回退

优先级 `P0` · 层级 `E2E` · 环境 `SIGNED_CHANNEL_STUB` · 执行 `NOT_RUN`

前置条件：存在在途真实或签名替身支付。

数据集：ENVIRONMENTS, INITIALIZATION, CLOCK。

操作步骤：

1. 按手册暂停新收款后更新或回退服务

预期结果：

- 新收款被阻止。
- 回调查单退款持续。
- 不通过关闭通道丢弃在途交易。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[config_test.go](../../apps/server-go/internal/platform/config/config_test.go)、[initialize_test.go](../../apps/server-go/internal/customer/initialize_test.go)、[simple_rebuild_integration_test.go](../../apps/server-go/internal/catalog/simple_rebuild_integration_test.go)。不代表以上全部用例已覆盖。

## F31 上线可见范围与页面完整性

参与角色：游客、客户A、后台管理员、师傅A。

流程：仅展示已经实现的页面与操作，已删除占位模块不能从菜单或旧路由继续访问。

### TC-F31-001 客户占位入口与旧工作台清理

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：使用当前客户包。

数据集：ENVIRONMENTS, IDENTITIES。

操作步骤：

1. 遍历首页我的和服务详情
2. 尝试旧workbench路径

预期结果：

- 无售后质保、投诉、在线客服占位入口。
- 旧工作台不注册。
- 保留购物车订单地址。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F31-002 后台删除模块旧地址回退

优先级 `P1` · 层级 `WEB_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：后台已登录。

数据集：ENVIRONMENTS, IDENTITIES。

操作步骤：

1. 检查菜单
2. 分别访问inventory、after-sales、enterprises

预期结果：

- 菜单不存在。
- 旧地址不展示占位模块。
- 安全回到有效页。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F31-003 所有页面组件事件与跳转完整

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：读取当前app.json和模板。

数据集：ENVIRONMENTS, IDENTITIES。

操作步骤：

1. 校验每个页面四件套、组件、事件方法、静态资源及导航目标

预期结果：

- 无缺失文件、事件方法或未注册目标。
- 不能把检查通过等同真机通过。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F31-004 隐私协议与服务说明入口

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_DEVICE` · 执行 `NOT_RUN`

前置条件：真实微信后台已配置隐私指引。

数据集：ENVIRONMENTS, IDENTITIES。

操作步骤：

1. 登录查看协议隐私
2. 服务详情查看说明须知

预期结果：

- 平台隐私入口可打开。
- 文案不指向不存在客服或承诺售后模块。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F31-005 未实现功能不得靠Toast占位

优先级 `P1` · 层级 `MINI_UI` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：遍历客户及师傅页面和各操作。

数据集：ENVIRONMENTS, IDENTITIES。

操作步骤：

1. 点击所有可见按钮和工具项

预期结果：

- 不存在后续开放、敬请期待或空点击。
- 真实失败提示及合法只读状态仍保留。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

## F32 三端端到端业务组合

参与角色：客户A、后台管理员、师傅A。

流程：用少量独立完整订单串联三端；异常资金和返工场景单独构造数据，不复用被前例改写的状态。

### TC-F32-001 标准服务全流程客户先验收

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：一口价SKU可售；客户师傅管理员可登录；凭证可上传。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 客户下单MOCK支付
2. 后台确认派单
3. 师傅接单到达开工上传前后图提交
4. 客户通过
5. QA总监通过
6. 客户评价

预期结果：

- 全程状态金额关联一致。
- 一单一组有效支付。
- 最终订单COMPLETED。
- 评价和审计可查。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F32-002 多服务购物车内部先审核

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：两项SKU均勾选；客户有效地址。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 提交支付
2. 确认工单
3. 分别完成服务
4. QA总监先通过
5. 客户逐工单验收

预期结果：

- 所选服务完整消费。
- 全部工单完成前订单不提前完成。
- 最终金额25400分。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F32-003 拒单收回改期再派

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：客户已付且预约未来；至少两师傅可选。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 确认派A
2. A拒单
3. 后台改约派B
4. B完成服务和审核验收

预期结果：

- 拒单保留预约历史。
- 旧师傅无操作权。
- 无需重复付款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F32-004 退款后打回并重新下单

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：已付款待确认且无工单。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 后台完成全退再打回
2. 客户复制到购物车重新提交付款

预期结果：

- 旧订单取消、退款事实保留。
- 新订单独立支付。
- 不复用旧收款。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F32-005 跨客户和跨师傅全程隔离

优先级 `P0` · 层级 `E2E` · 环境 `LOCAL` · 执行 `NOT_RUN`

前置条件：A下单、A师傅履约；B客户和B师傅同时在线。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 每个阶段由B尝试读取或操作A资源

预期结果：

- 任何阶段都不泄露或修改A订单、媒体、地址或凭证。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

### TC-F32-006 真实微信全链路发布验收

优先级 `P0` · 层级 `PLATFORM` · 环境 `WECHAT_PAY_REAL` · 执行 `NOT_RUN`

前置条件：真实域名商户媒体和两端真机均已配置。

数据集：IDENTITIES, CATALOG, ADDRESSES, WORKFORCE, MEDIA, PAYMENT_LOCAL, ORDER_STATES, CLOCK。

操作步骤：

1. 真实手机号登录
2. 受控小额付款
3. 三端完整履约验收
4. 真实退款独立订单验证

预期结果：

- 平台能力实际通过且凭证可追溯。
- 不得以MOCK测试结果代替。

阻断关联 `G03`，预期类型 `ACCEPTANCE_TARGET`；修正缺口后再作为放行用例。

清理：按 runId 删除本例创建的数据和媒体；保留失败证据；不得修改共享业务数据。

现有测试参考：[f6_test.go](../../apps/server-go/test/integration/f6_test.go)。不代表以上全部用例已覆盖。
