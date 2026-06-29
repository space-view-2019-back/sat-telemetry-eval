# dingtalk-go-api-programming Skill

这是一个面向 Go 项目的 CodeBuddy Skill，用于约束钉钉开放平台服务端 API 调用的设计、实现、封装、调试、测试和重构。

## 放置位置

将本目录整体放到项目根目录：

```text
.codebuddy/skills/dingtalk-go-api-programming/
```

最终结构应为：

```text
your-project/
  .codebuddy/
    skills/
      dingtalk-go-api-programming/
        SKILL.md
        references/
          dingtalk-server-api-index.md
          README.md
```

## 使用边界

只有在设计或实现钉钉服务端 API 调用时才使用本 Skill。

例如：

- 封装钉钉 Go client
- 获取或刷新 access_token
- 调用通讯录、审批、工作通知、考勤、日程、宜搭等 API
- 处理钉钉 API 错误码、分页、频率限制
- 为钉钉 API 调用补充测试

不涉及 API 调用的普通文案、产品需求、页面展示、数据库字段命名，不应触发本 Skill。

## 项目内 API 索引文档

`references/dingtalk-server-api-index.md` 是本项目的钉钉服务端 API 强制参考入口。

它来自钉钉开放平台官方文档整理，用于定位：

- API 模块
- 功能说明
- 权限
- 分页
- 频率限制
- 全局错误码
- 官方参考地址

如果索引文档没有包含 endpoint、HTTP method、请求参数、响应字段等实现细节，应沿索引文档中的官方参考地址继续确认。

## 默认项目约定

- 开发语言：Go
- 应用类型：企业内部应用
- 鉴权方式：access_token
- AppSecret、ClientSecret、corp_id、agent_id 等固定配置必须来自项目配置文件
- access_token 是运行期凭证，不得写入静态配置文件

## 推荐使用方式

向 CodeBuddy 提问时可以这样写：

```text
使用 dingtalk-go-api-programming skill，基于项目内 API 索引文档，帮我在 Go 项目中封装钉钉企业内部应用 access_token 获取逻辑。
要求：
1. AppSecret、corp_id 等固定配置从配置文件读取。
2. access_token 做缓存和过期刷新。
3. 使用 context.Context。
4. 补充 httptest 单元测试。
```
