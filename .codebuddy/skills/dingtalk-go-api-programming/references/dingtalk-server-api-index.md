# 钉钉服务端 API 功能说明

> 本文档基于钉钉开放平台官方文档整理，涵盖钉钉服务端 API 的主要功能模块、接口说明及参考地址。
>
> 官方文档中心：https://open.dingtalk.com/document/

---

## 一、API 调用指南

钉钉服务端 API 的基础调用说明，包括调用流程、SDK 下载、权限申请、分页及频率限制等。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| API 调用步骤详解 | 钉钉服务端 API 的完整调用流程说明 | [文档](https://open.dingtalk.com/document/development/server-api-calling-guide) |
| 服务端SDK下载 | 各语言 SDK 下载与使用指南 | [文档](https://open.dingtalk.com/document/development/download-the-server-side-sdk) |
| 添加接口调用权限 | 为应用添加 API 调用权限的操作指南 | [文档](https://open.dingtalk.com/document/development/add-api-permission) |
| 应用使用敏感权限 | 敏感权限的申请与使用说明 | [文档](https://open.dingtalk.com/document/development/use-sensitive-permissions) |
| API 权限列表 | 所有 API 权限点与映射关系 | [文档](https://open.dingtalk.com/document/development/permission-pointp-mapping-document) |
| 授权套件 | 第三方应用授权套件的概述、流程与 SDK | [文档](https://open.dingtalk.com/document/development/function-description) |
| 数据分页 | API 返回数据的分页机制说明 | [文档](https://open.dingtalk.com/document/development/pagination) |
| 调用频率限制 | API 调用频率的限制规则与处理 | [文档](https://open.dingtalk.com/document/development/call-frequency-limit) |
| 全局错误码 | 所有服务端 API 的错误码说明 | [文档](https://open.dingtalk.com/document/development/server-api-error-codes-1) |
| 常见问题 | 开发过程中的常见问题解答 | [文档](https://open.dingtalk.com/document/development/data-faq) |

---

## 二、事件订阅

通过事件订阅机制，开发者可以实时接收钉钉中发生的各类事件通知。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 事件订阅概述 | 事件订阅的整体介绍与接入说明 | [文档](https://open.dingtalk.com/document/development/event-subscription-overview) |
| 获取推送失败的事件列表 | 查询推送失败的回调事件 | [文档](https://open.dingtalk.com/document/development/obtain-the-event-list-of-failed-push-messages) |

---

## 三、认证与授权

### 3.1 身份验证（免登）

实现钉钉内用户的身份验证，支持多种应用形态的免登方案。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| SSO 概述 | 单点登录（免登）整体介绍 | [文档](https://open.dingtalk.com/document/development/sso-overview) |
| 小程序应用免登 | 小程序内获取用户身份 | [文档](https://open.dingtalk.com/document/development/small-program-application-free-of-registration) |
| 网页应用（H5微应用）免登 | H5 微应用内免登方案 | [文档](https://open.dingtalk.com/document/development/enterprise-internal-application-logon-free) |
| 实现网页方式登录应用 | 登录第三方网站方案 | [文档](https://open.dingtalk.com/document/development/tutorial-obtaining-user-personal-information) |
| 第三方企业网页应用免登 | 第三方 H5 应用免登开发与测试 | [文档](https://open.dingtalk.com/document/development/web-applications-h5) |
| 第三方企业小程序免登 | 第三方小程序免登开发与测试 | [文档](https://open.dingtalk.com/document/development/applications-without-registration) |
| 应用管理后台免登 | 应用管理后台的免登实现 | [文档](https://open.dingtalk.com/document/development/log-on-site-application-management-backend) |
| 第三方个人应用免登 | 第三方个人应用获取用户信息 | [文档](https://open.dingtalk.com/document/development/quickstart) |
| 通过免登码获取用户信息 | API：根据免登授权码获取用户信息 | [文档](https://open.dingtalk.com/document/development/obtain-the-userid-of-a-user-by-using-the-log-free) |
| 获取微应用后台免登的accessToken | API：获取微应用后台免登的 accessToken | [文档](https://open.dingtalk.com/document/development/obtain-the-access-token-of-the-micro-application-background-without-log-on) |
| 获取应用管理后台免登的用户信息 | API：获取应用管理员身份信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-identity-of-an-application-administrator) |
| 常见问题 | 免登开发常见问题 | [文档](https://open.dingtalk.com/document/development/development-mlogon-faq) |

### 3.2 访问凭证

获取各类 API 访问所需的 Token 和凭证。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 授权概述 | 钉钉授权机制整体介绍 | [文档](https://open.dingtalk.com/document/development/authorization-overview) |
| 获取登录用户的访问凭证 | 获取用户级别的访问凭证 | [文档](https://open.dingtalk.com/document/development/obtain-identity-credentials) |
| 获取应用的API访问凭证 | 获取应用级别的 API 访问凭证 | [文档](https://open.dingtalk.com/document/development/used-application-authorization) |
| 获取用户授权的持久授权码 | API：获取用户持久授权码 | [文档](https://open.dingtalk.com/document/development/persistent-authorization-code) |
| 获取用户token | API：获取用户 token | [文档](https://open.dingtalk.com/document/development/obtain-user-token) |
| 获取企业内部应用的accessToken | API：获取企业内部应用 accessToken | [文档](https://open.dingtalk.com/document/development/obtain-the-access-token-of-an-internal-app) |
| 获取第三方应用授权企业的accessToken | API：获取第三方企业授权 accessToken | [文档](https://open.dingtalk.com/document/development/obtain-the-access-token-of-the-authorized-enterprise-1) |
| 获取第三方个人应用的access_token | API：获取第三方个人应用 accessToken | [文档](https://open.dingtalk.com/document/development/obtain-personal-application) |
| 获取第三方企业应用的suiteAccessToken | API：获取第三方企业套件 accessToken | [文档](https://open.dingtalk.com/document/development/obtains-the-suite-acess-token-of-third-party-enterprise-applications) |
| 获取应用的 Access Token | API：通用获取 Access Token | [文档](https://open.dingtalk.com/document/development/api-gettoken) |
| 获取定制应用的accessToken | API：获取定制应用 accessToken | [文档](https://open.dingtalk.com/document/development/obtain-the-access-token-of-the-third-party-application-authorization-enterprise) |
| 获取jsapiTicket | API：获取 JSAPI 鉴权 ticket | [文档](https://open.dingtalk.com/document/development/create-a-jsapi-ticket) |

### 3.3 应用授权

第三方应用获取企业授权信息的相关接口。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 应用授权整体介绍 | [文档](https://open.dingtalk.com/document/development/overview-of-application-licensing) |
| 获取企业授权信息 | API：获取企业的基本信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-basic-information-of-an-enterprise) |
| 获取授权应用的基本信息 | API：获取授权应用信息 | [文档](https://open.dingtalk.com/document/development/obtains-application-information-of-an-enterprise) |
| 重新授权未激活应用的企业 | API：重新授权未激活的企业 | [文档](https://open.dingtalk.com/document/development/re-authorize-enterprises-whose-applications-are-not-activated) |
| 获取企业开通应用后的授权信息 | API：获取授权信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-authorization-information-after-the-enterprise-activates-the-application-1) |
| 获取应用未激活的企业列表 | API：获取未激活企业列表 | [文档](https://open.dingtalk.com/document/development/obtains-a-list-of-enterprises-whose-applications-are-not-activated) |
| 查询个人授权记录 | API：查询个人授权记录 | [文档](https://open.dingtalk.com/document/development/query-personal-authorization-records) |

---

## 四、通讯录管理

企业管理通讯录用户、部门、角色、外部联系人等的全套 API。

### 4.1 用户管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 通讯录管理整体介绍 | [文档](https://open.dingtalk.com/document/development/contacts-overview) |
| 获取用户基本信息 | API：通过临时授权码获取用户信息 | [文档](https://open.dingtalk.com/document/development/queries-basic-user-information) |
| 获取通讯录权限范围 | API：获取应用的通讯录权限范围 | [文档](https://open.dingtalk.com/document/development/obtain-corpsecret-authorization-scope) |
| 获取用户通讯录个人信息 | API：获取用户个人信息 | [文档](https://open.dingtalk.com/document/development/dingtalk-retrieve-user-information) |
| 创建用户 | API：创建企业用户 | [文档](https://open.dingtalk.com/document/development/user-information-creation) |
| 查询用户详情 | API：根据 userid 查询用户详情 | [文档](https://open.dingtalk.com/document/development/query-user-details) |
| 更新用户信息 | API：更新用户资料 | [文档](https://open.dingtalk.com/document/development/user-information-update) |
| 删除用户 | API：删除企业用户 | [文档](https://open.dingtalk.com/document/development/delete-a-user) |
| 获取员工人数 | API：获取企业员工总数 | [文档](https://open.dingtalk.com/document/development/user-management-acquires-number-employees) |
| 搜索用户userId | API：搜索用户 | [文档](https://open.dingtalk.com/document/development/address-book-search-user-id) |
| 通讯录userId排序 | API：通讯录用户排序 | [文档](https://open.dingtalk.com/document/development/address-book-userid-sorting) |
| 获取部门用户详情 | API：获取部门用户完整信息列表 | [文档](https://open.dingtalk.com/document/development/queries-the-complete-information-of-a-department-user) |
| 根据手机号查询用户 | API：通过手机号查询用户 | [文档](https://open.dingtalk.com/document/development/query-users-by-phone-number) |
| 根据unionid获取用户userid | API：通过 unionid 查询用户 | [文档](https://open.dingtalk.com/document/development/query-a-user-by-the-union-id) |
| 获取部门用户userid列表 | API：获取部门用户 ID 列表 | [文档](https://open.dingtalk.com/document/development/query-the-list-of-department-userids) |
| 获取部门用户基础信息 | API：获取部门用户简要信息 | [文档](https://open.dingtalk.com/document/development/queries-the-simple-information-of-a-department-user) |
| 获取未登录钉钉的员工列表 | API：查询未激活/活跃用户 | [文档](https://open.dingtalk.com/document/development/queries-the-inactive-users-or-active-users-under-an-enterprise) |
| 获取管理员列表 | API：查询企业管理员列表 | [文档](https://open.dingtalk.com/document/development/query-the-administrator-list) |
| 获取管理员的应用管理权限 | API：检查管理员应用权限 | [文档](https://open.dingtalk.com/document/development/obtains-the-administrator-s-microapplication-management-permission) |
| 获取管理员通讯录权限范围 | API：获取管理员通讯录权限 | [文档](https://open.dingtalk.com/document/development/query-permissions-of-the-administrator-address-book) |
| 设置高管模式 | API：设置用户高管模式 | [文档](https://open.dingtalk.com/document/development/update-executive-settings) |
| 获取用户高管模式设置 | API：获取用户高管模式 | [文档](https://open.dingtalk.com/document/development/get-user-executive-mode-settings) |
| 查询离职记录列表 | API：查询离职员工详情 | [文档](https://open.dingtalk.com/document/development/query-the-details-of-employees-who-have-left-office) |
| 设置用户属性可见性 | API：设置员工属性隐藏 | [文档](https://open.dingtalk.com/document/development/add-or-update-the-hidden-settings-of-the-employee-property) |
| 获取用户属性可见性设置 | API：获取员工属性可见性 | [文档](https://open.dingtalk.com/document/development/pull-hidden-property-field-for-enterprise-employees) |
| 删除用户属性可见性设置 | API：删除员工属性可见性设置 | [文档](https://open.dingtalk.com/document/development/delete-enterprise-employee-attribute-field-visibility-settings) |
| 创建、获取、更新和删除企业员工 | 使用教程 | [文档](https://open.dingtalk.com/document/development/address-book-employee-operations) |

### 4.2 部门管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建部门 | API：创建企业部门 | [文档](https://open.dingtalk.com/document/development/address-book-creation-department-established-department) |
| 更新部门 | API：更新部门信息 | [文档](https://open.dingtalk.com/document/development/address-book-update-department) |
| 删除部门 | API：删除企业部门 | [文档](https://open.dingtalk.com/document/development/address-book-deletion-department) |
| 搜索部门ID | API：搜索部门 | [文档](https://open.dingtalk.com/document/development/address-book-search-department-id) |
| 获取部门详情 | API：查询部门详细信息 | [文档](https://open.dingtalk.com/document/development/query-department-details0-v2) |
| 获取部门列表 | API：获取子部门列表 | [文档](https://open.dingtalk.com/document/development/user-management-acquires-the-list-departments) |
| 获取子部门ID列表 | API：获取子部门 ID 列表 | [文档](https://open.dingtalk.com/document/development/obtain-the-list-of-sub-department-ids) |
| 获取指定部门的所有父部门列表 | API：查询部门的父部门链 | [文档](https://open.dingtalk.com/document/development/query-the-list-of-all-parent-departments-of-a-department) |
| 获取指定用户的所有父部门列表 | API：查询用户的父部门链 | [文档](https://open.dingtalk.com/document/development/queries-the-list-of-all-parent-departments-of-a-user) |
| 创建、获取、更新和删除企业部门 | 使用教程 | [文档](https://open.dingtalk.com/document/development/operations-related-to-address-book-departments) |

### 4.3 角色管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建角色 | API：新增企业角色 | [文档](https://open.dingtalk.com/document/development/address-book-add-role) |
| 删除角色 | API：删除角色 | [文档](https://open.dingtalk.com/document/development/delete-role-information) |
| 更新角色名称 | API：修改角色名称 | [文档](https://open.dingtalk.com/document/development/update-the-character-name) |
| 获取角色列表 | API：获取企业角色列表 | [文档](https://open.dingtalk.com/document/development/obtains-a-list-of-enterprise-roles) |
| 获取角色详情 | API：查询角色详细信息 | [文档](https://open.dingtalk.com/document/development/queries-role-details) |
| 创建角色组 | API：新增角色组 | [文档](https://open.dingtalk.com/document/development/add-a-role-group) |
| 获取角色组列表 | API：获取角色组信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-role-group-information) |
| 批量增加员工角色 | API：批量为员工添加角色 | [文档](https://open.dingtalk.com/document/development/add-role-information-to-employees-in-batches) |
| 批量删除员工角色 | API：批量移除员工角色 | [文档](https://open.dingtalk.com/document/development/delete-the-color-information-of-employee-corners-in-batches) |
| 设定角色成员管理范围 | API：设置角色管理部门范围 | [文档](https://open.dingtalk.com/document/development/update-role-member-management-department-scope) |
| 获取指定角色的员工列表 | API：查询角色下的员工 | [文档](https://open.dingtalk.com/document/development/obtain-the-list-of-employees-of-a-role) |

### 4.4 外部联系人

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 添加外部联系人 | API：新增企业外部联系人 | [文档](https://open.dingtalk.com/document/development/add-enterprise-external-contacts) |
| 删除外部联系人 | API：删除外部联系人 | [文档](https://open.dingtalk.com/document/development/delete-external-contact) |
| 更新外部联系人 | API：修改外部联系人信息 | [文档](https://open.dingtalk.com/document/development/update-enterprise-external-contacts) |
| 获取外部联系人列表 | API：获取外部联系人列表 | [文档](https://open.dingtalk.com/document/development/obtain-the-external-contact-list) |
| 获取外部联系人标签列表 | API：获取外部联系人标签 | [文档](https://open.dingtalk.com/document/development/obtains-a-list-of-external-contact-tags) |
| 获取外部联系人详情 | API：查询外部联系人详细信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-external-contact-details-of-an-enterprise) |

### 4.5 企业账号

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 企业账号概述 | 企业账号（专属账号）功能说明 | [文档](https://open.dingtalk.com/document/development/dedicated-account-overview) |
| 创建SSO企业账号 | API：创建 SSO 企业账号 | [文档](https://open.dingtalk.com/document/development/create-an-sso-account) |
| 企业账号修改钉钉号 | API：修改企业账号钉钉号 | [文档](https://open.dingtalk.com/document/development/api-changedingtalkid) |
| 创建钉钉自建企业账号 | API：创建自建企业账号 | [文档](https://open.dingtalk.com/document/development/create-dingtalk-user-created-dedicated-account) |
| 更新企业账号用户信息 | API：更新企业账号信息 | [文档](https://open.dingtalk.com/document/development/update-dedicated-accounts-information) |
| 查询企业账号用户详情 | API：查询企业账号详情 | [文档](https://open.dingtalk.com/document/development/queries-the-details-of-a-dedicated-account) |
| 启用企业账号 | API：启用企业账号 | [文档](https://open.dingtalk.com/document/development/enable-a-dedicated-account) |
| 停用企业账号 | API：停用企业账号 | [文档](https://open.dingtalk.com/document/development/disable-an-exclusive-account) |
| 强制登出企业账号 | API：强制企业账号登出 | [文档](https://open.dingtalk.com/document/development/force-logout-from-dedicated-account) |
| 查询企业账号状态 | API：查询账号状态 | [文档](https://open.dingtalk.com/document/development/query-dedicated-account-status-1) |
| 查询企业账号拥有的组织 | API：查询账号所属组织 | [文档](https://open.dingtalk.com/document/development/you-can-call-this-operation-to-query-the-organization-that) |
| 授权企业账号可加入多组织 | API：授权多组织权限 | [文档](https://open.dingtalk.com/document/development/authorize-a-dedicated-account-to-join-multiple-organizations) |
| 邀请其他组织企业账号加入 | API：邀请其他组织账号 | [文档](https://open.dingtalk.com/document/development/invite-other-organization-specific-accounts-to-join) |
| 获取部门企业账号用户详情 | API：查询部门企业账号列表 | [文档](https://open.dingtalk.com/document/development/queries-account-details) |
| 根据手机号查询企业账号用户 | API：手机号查询企业账号 | [文档](https://open.dingtalk.com/document/development/obtain-the-userid-of-your-mobile-phone-number) |
| 企业账号转交主管理员（创建者） | API：转让主管理员 | [文档](https://open.dingtalk.com/document/development/transfer-exclusive-account-to-main-administrator-creator) |
| 根据迁移后的dingId查询原dingId | API：dingId 迁移查询 | [文档](https://open.dingtalk.com/document/development/query-the-original-dingid-based-on-the-dingid-after-migration) |
| 根据迁移后的unionId查询原unionId | API：unionId 迁移查询 | [文档](https://open.dingtalk.com/document/development/query-the-original-union-id-based-on-the-union-id) |
| 根据原dingId查询迁移后的dingId | API：反向查询迁移后 dingId | [文档](https://open.dingtalk.com/document/development/query-the-new-dingid-based-on-the-original-dingid) |
| 根据原unionId查询迁移后的unionId | API：反向查询迁移后 unionId | [文档](https://open.dingtalk.com/document/development/the-union-id-that-you-want-to-query-you-can) |
| 授权其他组织查看本组织的企业账号信息 | API：跨组织账号信息授权 | [文档](https://open.dingtalk.com/document/development/api-orgaccountmobilevisibleinotherorg) |

### 4.6 企业管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取企业认证信息 | API：获取企业认证信息 | [文档](https://open.dingtalk.com/document/development/obtain-enterprise-authentication-information) |
| 获取企业邀请信息 | API：获取企业邀请信息 | [文档](https://open.dingtalk.com/document/development/obtain-invitation-information) |
| 获取企业最新钉钉指数信息 | API：查询钉钉指数 | [文档](https://open.dingtalk.com/document/development/queries-the-latest-dingtalk-index-information) |
| 查询管理员是否有应用管理权限 | API：检查管理员应用权限 | [文档](https://open.dingtalk.com/document/development/check-whether-the-administrator-has-application-management-permissions) |

### 4.7 行业通讯录

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取部门列表 | API：获取行业通讯录部门列表 | [文档](https://open.dingtalk.com/document/development/obtains-a-list-of-industry-departments) |
| 获取部门详情 | API：获取行业通讯录部门信息 | [文档](https://open.dingtalk.com/document/development/industry-address-book-api-for-obtaining-department-information) |
| 获取部门下人员列表 | API：获取行业部门人员 | [文档](https://open.dingtalk.com/document/development/obtains-the-list-of-people-under-a-department) |
| 获取部门用户详情 | API：查询行业部门用户详情 | [文档](https://open.dingtalk.com/document/development/queries-department-user-details) |
| 获取企业信息 | API：获取行业企业信息 | [文档](https://open.dingtalk.com/document/development/obtain-enterprise-information) |

### 4.8 通讯录可见性管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取通讯录隐藏设置 | API：获取通讯录隐藏设置 | [文档](https://open.dingtalk.com/document/development/obtains-the-hide-settings-of-the-address-book) |
| 删除通讯录隐藏设置 | API：删除隐藏设置 | [文档](https://open.dingtalk.com/document/development/delete-hide-settings) |
| 设置部门可见性优先级 | API：设置部门可见性优先级 | [文档](https://open.dingtalk.com/document/development/set-address-book-visibility-sub-department-settings-to-take-precedence) |
| 新增或更新通讯录隐藏设置 | API：更新隐藏设置 | [文档](https://open.dingtalk.com/document/development/update-address-book-hide-settings) |
| 新增或修改限制查看通讯录设置 | API：限制查看通讯录 | [文档](https://open.dingtalk.com/document/development/add-or-modify-visibility-settings-for-address-book-restrictions) |
| 获取限制查看通讯录设置列表 | API：获取限制查看设置 | [文档](https://open.dingtalk.com/document/development/gets-a-list-of-address-book-limit-visibility-settings) |
| 删除限制查看通讯录设置 | API：删除限制查看设置 | [文档](https://open.dingtalk.com/document/development/delete-visible-restrictions) |

### 4.9 上下游组织（原合作空间）

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 上下游组织功能介绍 | [文档](https://open.dingtalk.com/document/development/cooperation-space-overview) |
| 创建上下游组织 | API：创建合作空间 | [文档](https://open.dingtalk.com/document/development/create-a-cooperation-space) |
| 解除关联组织 | API：解除关联组织 | [文档](https://open.dingtalk.com/document/development/disassociate-upstream-and-downstream-organizations) |
| 获取上下游组织的邀请信息 | API：获取邀请信息 | [文档](https://open.dingtalk.com/document/development/obtain-the-invitation-information-of-a-cooperation-space) |
| 批量通过伙伴组织的加入申请 | API：批量通过加入申请 | [文档](https://open.dingtalk.com/document/development/apply-for-batch-addition-through-upstream-and-downstream-organizations) |
| 更新伙伴组织属性信息 | API：更新伙伴组织属性 | [文档](https://open.dingtalk.com/document/development/update-properties-of-branches-in-alibaba-group-1) |
| 设置伙伴组织可见范围 | API：设置伙伴组织可见范围 | [文档](https://open.dingtalk.com/document/development/set-the-visible-range-of-the-branch-in-the-group-1) |
| 获取企业已加入的上下游组织信息 | API：查询已加入的合作空间 | [文档](https://open.dingtalk.com/document/development/obtains-information-about-the-workspaces-that-the-enterprise-has-joined) |
| 获取已加入或正在申请加入的组织信息 | API：查询加入申请信息 | [文档](https://open.dingtalk.com/document/development/obtains-the-information-about-how-to-join-or-apply-to) |

### 4.10 上下级组织（原关联组织）

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 关联组织功能介绍 | [文档](https://open.dingtalk.com/document/development/associated-organizations-overview) |
| 解除关联组织 | API：解除关联 | [文档](https://open.dingtalk.com/document/development/disassociate-an-organization) |
| 获取主干组织列表 | API：获取主干组织 | [文档](https://open.dingtalk.com/document/development/obtain-backbone-organization-list) |
| 获取分支组织列表 | API：获取分支组织 | [文档](https://open.dingtalk.com/document/development/obtains-the-branch-organization-list) |
| 批量通过伙伴组织的加入申请 | API：批量通过加入申请 | [文档](https://open.dingtalk.com/document/development/batch-through-the-application-of-partner-organizations-to-join-contact) |
| 获取分支授权数据 | API：获取分支授权数据 | [文档](https://open.dingtalk.com/document/development/data-authorized-by-a-branch-of-an-associated-organization) |
| 设置分支组织可见范围 | API：设置分支可见范围 | [文档](https://open.dingtalk.com/document/development/sets-the-visible-range-of-branch-organizations-within-the-group) |
| 更新分支组织属性信息 | API：更新分支属性 | [文档](https://open.dingtalk.com/document/development/updates-the-property-information-of-a-branch-organization-in-a) |
| 授权数据编码及入参条件概览 | 授权数据编码说明 | [文档](https://open.dingtalk.com/document/development/overview-of-authorized-data-encoding-and-input-conditions) |

### 4.11 通讯录ID转译

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 异步转译通讯录ID | API：异步转译通讯录文件内容 | [文档](https://open.dingtalk.com/document/development/asynchronous-address-book-file-content-translation) |
| 获取异步转译任务结果 | API：获取转译任务结果 | [文档](https://open.dingtalk.com/document/development/obtains-the-results-of-an-asynchronous-translation-task) |
| 通讯录加密 | 通讯录加密说明 | [文档](https://open.dingtalk.com/document/development/address-book-encryption) |

### 4.12 通讯录同步教程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 企业OA系统与钉钉通讯录实现同步 | 通讯录同步教程 | [文档](https://open.dingtalk.com/document/development/synchronization-between-enterprise-oa-system-and-dingtalk-address-book) |
| 第三方个人小程序获取登录用户信息 | 第三方小程序获取用户信息教程 | [文档](https://open.dingtalk.com/document/development/third-party-personal-applet-to-obtain-login-user-information-tutorial) |
| 常见问题 | 通讯录开发常见问题 | [文档](https://open.dingtalk.com/document/development/common-errors) |

---

## 五、考勤

考勤管理全套 API，包括考勤组、打卡、班次、排班、统计、假期管理等。

### 5.1 考勤概述与教程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 考勤 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/attendance-overview) |
| 创建、获取、更新及删除考勤组 | 使用教程 | [文档](https://open.dingtalk.com/document/development/operation-related-to-attendance-group) |
| 新增、获取、更新及删除考勤人员 | 使用教程 | [文档](https://open.dingtalk.com/document/development/attendance-group-member-operations) |
| 同步与更新企业自有考勤补卡信息 | 使用教程 | [文档](https://open.dingtalk.com/document/development/the-replenishment-card-of-enterprise-self-developed-attendance-system-is-synchronized) |
| 通过考勤接口与事件获取员工到岗情况 | 使用教程 | [文档](https://open.dingtalk.com/document/development/the-enterprise-big-screen-displays-the-attendance-of-employees) |
| 按天获取员工考勤报表信息 | 使用教程 | [文档](https://open.dingtalk.com/document/development/obtain-the-employee-attendance-report-information) |
| 企业自有假勤审批同步到钉钉 | 使用教程 | [文档](https://open.dingtalk.com/document/development/enterprise-s-own-oa-approval-system-synchronized-to-dingtalk-during-holidays) |
| 企业自有系统考勤打卡信息同步到钉钉 | 使用教程 | [文档](https://open.dingtalk.com/document/development/attendance-synchronizes-information) |

### 5.2 考勤组管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建考勤组 | API：新增考勤组 | [文档](https://open.dingtalk.com/document/development/attendance-group-write) |
| 更新考勤组 | API：修改考勤组 | [文档](https://open.dingtalk.com/document/development/attendance-group-update-interface) |
| 删除考勤组 | API：删除考勤组 | [文档](https://open.dingtalk.com/document/development/delete-attendance-group) |
| 搜索考勤组摘要 | API：搜索考勤组 | [文档](https://open.dingtalk.com/document/development/attendance-group-search) |
| 获取考勤组详情 | API：查询单个考勤组 | [文档](https://open.dingtalk.com/document/development/query-a-single-attendance-group) |
| 根据groupKey查询考勤组信息 | API：通过 groupKey 查询 | [文档](https://open.dingtalk.com/document/development/queries-attendance-group-information-by-id) |
| groupKey转换为groupId | API：groupKey 转 groupId | [文档](https://open.dingtalk.com/document/development/convert-groupkey-to-groupid) |
| groupId转换为groupKey | API：groupId 转 groupKey | [文档](https://open.dingtalk.com/document/development/groupid-to-groupkey) |
| 批量获取考勤组摘要 | API：批量查询考勤组简要信息 | [文档](https://open.dingtalk.com/document/development/batch-query-of-simple-information-of-the-attendance-group) |
| 批量获取考勤组详情 | API：批量获取考勤组详情 | [文档](https://open.dingtalk.com/document/development/batch-obtain-attendance-group-details) |
| 获取用户考勤组 | API：查询用户所属考勤组 | [文档](https://open.dingtalk.com/document/development/queries-a-user-attendance-group) |
| 批量新增参与考勤人员 | API：批量添加考勤人员 | [文档](https://open.dingtalk.com/document/development/batch-add-employees-under-the-attendance-group) |
| 更新参与考勤人员 | API：更新考勤人员 | [文档](https://open.dingtalk.com/document/development/attendance-group-member-update) |
| 获取参与考勤人员 | API：批量查询考勤组成员 | [文档](https://open.dingtalk.com/document/development/batch-query-of-attendance-group-members) |
| 获取参与考勤人员的userid | API：批量查询考勤人员 userid | [文档](https://open.dingtalk.com/document/development/query-attendance-group-personnel-information-in-batches) |
| 批量删除参与考勤人员 | API：批量移除考勤人员 | [文档](https://open.dingtalk.com/document/development/batch-delete-employees-under-the-attendance-group) |
| 查询参与考勤人员列表 | API：查询考勤组成员 | [文档](https://open.dingtalk.com/document/development/batch-query-of-employees-in-the-attendance-group) |
| 校验用户是否在当前考勤组 | API：检查成员是否在考勤组 | [文档](https://open.dingtalk.com/document/development/query-members-by-id) |
| 批量新增Wi-Fi信息 | API：批量添加考勤 Wi-Fi | [文档](https://open.dingtalk.com/document/development/batch-add-wifi-under-attendance-group) |
| 批量移除Wi-Fi信息 | API：批量移除考勤 Wi-Fi | [文档](https://open.dingtalk.com/document/development/batch-remove-wifi-under-attendance-group) |
| 批量查询Wi-Fi信息 | API：批量查询考勤 Wi-Fi | [文档](https://open.dingtalk.com/document/development/batch-query-wifi-under-attendance-group) |
| 批量新增地点 | API：批量添加考勤地点 | [文档](https://open.dingtalk.com/document/development/atch-add-position-under-attendance-group) |
| 批量删除地点 | API：批量删除考勤地点 | [文档](https://open.dingtalk.com/document/development/delete-position-in-batches-under-the-attendance-group) |
| 批量查询地点 | API：批量查询考勤地点 | [文档](https://open.dingtalk.com/document/development/batch-query-position-under-attendance-group) |
| 查询考勤写操作权限 | API：检查考勤写权限 | [文档](https://open.dingtalk.com/document/development/attendance-writing-operation-is-brand-new-query) |

### 5.3 考勤打卡

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取打卡结果 | API：获取打卡结果数据 | [文档](https://open.dingtalk.com/document/development/open-attendance-clock-in-data) |
| 获取打卡详情 | API：获取打卡记录详情 | [文档](https://open.dingtalk.com/document/development/attendance-clock-in-record-is-open) |
| 上传打卡记录 | API：上传打卡记录 | [文档](https://open.dingtalk.com/document/development/upload-punch-records) |

### 5.4 考勤班次

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建班次 | API：创建/修改班次 | [文档](https://open.dingtalk.com/document/development/create-modify-shifts) |
| 删除班次 | API：删除班次 | [文档](https://open.dingtalk.com/document/development/delete-shift) |
| 修改打卡时段设置 | API：修改打卡时段 | [文档](https://open.dingtalk.com/document/development/modify-card-settings) |
| 查询历史班次 | API：查询历史班次 | [文档](https://open.dingtalk.com/document/development/query-history-shifts) |
| 按名称搜索班次 | API：搜索班次 | [文档](https://open.dingtalk.com/document/development/search-shifts-by-rank) |
| 获取班次摘要信息 | API：批量查询班次摘要 | [文档](https://open.dingtalk.com/document/development/enterprise-shift-query-in-batches) |
| 获取班次详情 | API：查询班次详情 | [文档](https://open.dingtalk.com/document/development/shift-query) |

### 5.5 考勤排班

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询成员排班信息 | API：按天查询排班 | [文档](https://open.dingtalk.com/document/development/query-scheduling-for-a-day) |
| 批量查询人员排班信息 | API：批量查询排班 | [文档](https://open.dingtalk.com/document/development/query-batch-scheduling-information) |
| 排班制考勤组排班 | API：排班制排班 | [文档](https://open.dingtalk.com/document/development/scheduling-system-attendance-group-scheduling) |
| 查询排班打卡结果 | API：查询排班打卡结果 | [文档](https://open.dingtalk.com/document/development/query-the-results-of-a-batch-of-tasks) |
| 查询企业考勤排班详情 | API：每日全量查询排班 | [文档](https://open.dingtalk.com/document/development/interface-for-daily-full-query-of-attendance-scheduling-information) |
| 批量查询成员排班概要信息 | API：批量查询排班概要 | [文档](https://open.dingtalk.com/document/development/query-scheduling-summary-information) |
| 配置考勤排班附加信息 | API：同步排班附加信息 | [文档](https://open.dingtalk.com/document/development/synchronization-scheduling-information) |

### 5.6 考勤规则

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 分页获取加班规则列表 | API：获取加班规则 | [文档](https://open.dingtalk.com/document/development/retrieve-a-list-of-overtime-rules-by-page) |
| 分页获取补卡规则列表 | API：获取补卡规则 | [文档](https://open.dingtalk.com/document/development/retrieve-a-list-of-replenishment-rules-by-page) |
| 批量获取加班规则设置 | API：批量获取加班规则 | [文档](https://open.dingtalk.com/document/development/batch-retrieve-overtime-rules) |

### 5.7 考勤统计

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询是否启用智能统计报表 | API：检查智能报表状态 | [文档](https://open.dingtalk.com/document/development/determine-whether-to-enable-attendance-intelligent-report) |
| 获取用户考勤数据 | API：获取考勤更新数据 | [文档](https://open.dingtalk.com/document/development/obtain-the-attendance-update-data) |
| 获取报表假期数据 | API：获取假期统计数据 | [文档](https://open.dingtalk.com/document/development/obtains-the-holiday-data-from-the-smart-attendance-report) |
| 获取考勤报表列定义 | API：查询报表列定义 | [文档](https://open.dingtalk.com/document/development/queries-the-enterprise-attendance-report-column) |
| 获取考勤报表列值 | API：查询报表列值 | [文档](https://open.dingtalk.com/document/development/queries-the-column-value-of-the-attendance-report) |
| 查询用户是否处于封账状态 | API：检查封账状态 | [文档](https://open.dingtalk.com/document/development/checks-whether-a-user-has-blocked-accounts-within-a-specified) |

### 5.8 考勤机管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询员工智能考勤机列表 | API：获取员工考勤机列表 | [文档](https://open.dingtalk.com/document/development/query-the-list-of-employee-intelligent-attendance-machines) |
| 根据设备ID获取员工信息 | API：获取考勤机员工信息 | [文档](https://open.dingtalk.com/document/development/obtain-information-about-employees-based-on-device-ids) |
| 查询考勤机信息 | API：查询考勤机详情 | [文档](https://open.dingtalk.com/document/development/query-attendance-machine-information) |
| 变更智能考勤机员工 | API：变更考勤机员工 | [文档](https://open.dingtalk.com/document/development/change-intelligent-attendance-machine-staff) |

### 5.9 假勤审批

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 预计算时长 | API：预计算时长 | [文档](https://open.dingtalk.com/document/development/api-calculateduration) |
| 通知审批通过 | API：通知审批完成 | [文档](https://open.dingtalk.com/document/development/api-processapprovefinish) |
| 通知审批撤销 | API：通知审批撤销 | [文档](https://open.dingtalk.com/document/development/notify-the-attendance-to-modify-the-punch-result-when-the) |
| 通知补卡通过 | API：补卡审批通过后操作 | [文档](https://open.dingtalk.com/document/development/make-up-the-card-after-approval) |
| 通知换班通过 | API：换班审批通过后操作 | [文档](https://open.dingtalk.com/document/development/shift-change-operation-after-approval) |
| 计算请假时长 | API：计算请假时长 | [文档](https://open.dingtalk.com/document/development/calculate-leave-duration) |
| 查询请假状态 | API：查询请假状态 | [文档](https://open.dingtalk.com/document/development/query-status) |

### 5.10 假期管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 假期管理功能介绍 | [文档](https://open.dingtalk.com/document/development/holiday-management-describe) |
| 添加假期规则 | API：新增假期规则 | [文档](https://open.dingtalk.com/document/development/add-holiday-rules) |
| 更新假期规则 | API：修改假期规则 | [文档](https://open.dingtalk.com/document/development/update-holiday-rules) |
| 删除假期规则 | API：删除假期规则 | [文档](https://open.dingtalk.com/document/development/api-for-deleting-holiday-types) |
| 初始化假期余额 | API：初始化假期余额 | [文档](https://open.dingtalk.com/document/development/initialize-holiday-balance) |
| 批量更新假期余额 | API：批量更新假期余额 | [文档](https://open.dingtalk.com/document/development/bulk-update-holiday-balance) |
| 查询假期规则列表 | API：查询假期类型 | [文档](https://open.dingtalk.com/document/development/holiday-type-query) |
| 查询假期余额 | API：查询假期余额 | [文档](https://open.dingtalk.com/document/development/query-holiday-balance) |
| 批量查询员工假期余额变更记录 | API：查询假期变更记录 | [文档](https://open.dingtalk.com/document/development/batch-query-employee-leave-balance-change-record) |
| 查询用户考勤节假日信息 | API：获取节假日信息 | [文档](https://open.dingtalk.com/document/development/obtain-user-attendance-and-holiday-information) |

### 5.11 封账规则

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询指定用户的封账规则 | API：查询封账规则 | [文档](https://open.dingtalk.com/document/development/encapsulate-account-sealing-and-unsealing-rules) |

### 5.12 常见问题

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 考勤接口常见问题 | 考勤开发常见问题 | [文档](https://open.dingtalk.com/document/development/attendance-interface-common-problems) |

---

## 六、日程（Calendar）

日程管理全套 API，包括日程、参与者、忙闲、日历、签到、会议室等。

### 6.1 概述与教程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 日程 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/dingtalk-event-overview) |
| 创建、修改、查询及删除日程 | 使用教程 | [文档](https://open.dingtalk.com/document/development/create-and-delete-an-event) |
| 添加、获取及删除日程参与者 | 使用教程 | [文档](https://open.dingtalk.com/document/development/calendar-participant-process) |

### 6.2 用户访问控制

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建访问控制 | API：创建日历 ACL | [文档](https://open.dingtalk.com/document/development/create-schedule-access-control) |
| 删除访问控制 | API：删除 ACL | [文档](https://open.dingtalk.com/document/development/delete-an-access-control-list) |
| 获取访问控制列表 | API：获取日历 ACL 列表 | [文档](https://open.dingtalk.com/document/development/obtain-the-access-control-list-of-the-calendar) |

### 6.3 日程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 创建日程 | API：创建日程事件 | [文档](https://open.dingtalk.com/document/development/create-schedule) |
| 删除日程 | API：删除日程 | [文档](https://open.dingtalk.com/document/development/delete-event) |
| 修改日程 | API：修改日程 | [文档](https://open.dingtalk.com/document/development/modify-event) |
| 查询单个日程详情 | API：获取日程详情 | [文档](https://open.dingtalk.com/document/development/query-details-about-an-event) |
| 查询日程列表 | API：获取日程列表 | [文档](https://open.dingtalk.com/document/development/query-an-event-list) |
| 查询日程视图 | API：获取日程视图 | [文档](https://open.dingtalk.com/document/development/query-schedule-view) |

### 6.4 日程参与者

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 添加日程参与者 | API：添加参与者 | [文档](https://open.dingtalk.com/document/development/add-schedule-participant) |
| 删除日程参与者 | API：移除参与者 | [文档](https://open.dingtalk.com/document/development/delete-schedule-participant) |
| 设置日程响应邀请状态 | API：响应日程邀请 | [文档](https://open.dingtalk.com/document/development/configure-response-status) |
| 获取日程参与者 | API：获取参与者列表 | [文档](https://open.dingtalk.com/document/development/get-the-participants-of-a-schedule) |

### 6.5 忙闲

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取用户忙闲信息 | API：查询用户忙闲 | [文档](https://open.dingtalk.com/document/development/free-schedule) |

### 6.6 日历

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询日历 | API：查询日历列表 | [文档](https://open.dingtalk.com/document/development/query-a-calendar) |
| 订阅公共日历 | API：订阅公共日历 | [文档](https://open.dingtalk.com/document/development/subscribe-to-a-public-calendar) |
| 取消订阅公共日历 | API：取消订阅 | [文档](https://open.dingtalk.com/document/development/unsubscribe-from-a-public-calendar) |
| 创建订阅日历 | API：创建订阅日历 | [文档](https://open.dingtalk.com/document/development/create-subscription-calendar) |
| 查询单个订阅日历详情 | API：获取订阅日历详情 | [文档](https://open.dingtalk.com/document/development/query-a-single-subscription-calendar) |
| 更新订阅日历 | API：更新订阅日历 | [文档](https://open.dingtalk.com/document/development/update-subscription-calendar) |
| 删除订阅日历 | API：删除订阅日历 | [文档](https://open.dingtalk.com/document/development/delete-subscription-calendar) |

### 6.7 签到

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查看单个日程的签到详情 | API：获取签到详情 | [文档](https://open.dingtalk.com/document/development/view-the-check-in-details-of-a-single-schedule) |
| 查看单个日程的签退详情 | API：获取签退详情 | [文档](https://open.dingtalk.com/document/development/view-the-billing-details-of-a-single-schedule) |
| 针对单个日程进行签到 | API：日程签到 | [文档](https://open.dingtalk.com/document/development/sign-in-single-schedule-news) |
| 针对单个日程进行签退 | API：日程签退 | [文档](https://open.dingtalk.com/document/development/sign-off-for-a-single-schedule) |
| 获取签到链接 | API：获取签到链接 | [文档](https://open.dingtalk.com/document/development/api-getsigninlink) |
| 获取签退链接 | API：获取签退链接 | [文档](https://open.dingtalk.com/document/development/api-getsignoutlink) |

### 6.8 会议室

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取会议室忙闲信息 | API：查询会议室忙闲 | [文档](https://open.dingtalk.com/document/development/queries-free-and-busy-meeting-room-information) |
| 预定会议室 | API：预定会议室 | [文档](https://open.dingtalk.com/document/development/add-a-meeting-room) |
| 取消预定会议室 | API：取消预定 | [文档](https://open.dingtalk.com/document/development/remove-a-meeting-room) |

### 6.9 常见问题

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 日程常见问题 | 日程开发常见问题 | [文档](https://open.dingtalk.com/document/development/schedule-faq) |

---

## 七、公告（Blackboard）

企业公告管理 API。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 公告 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/blackboard-announcement-overview) |
| 创建、获取、更新及删除公告 | 使用教程 | [文档](https://open.dingtalk.com/document/development/create-and-delete-announcements) |
| 创建公告 | API：创建企业公告 | [文档](https://open.dingtalk.com/document/development/create-an-enterprise-announcement) |
| 删除公告 | API：根据 ID 删除公告 | [文档](https://open.dingtalk.com/document/development/delete-announcements-based-on-the-announcement-id) |
| 更新公告 | API：修改公告 | [文档](https://open.dingtalk.com/document/development/modify-the-announcement-according-to-the-announcement-id) |
| 获取公告详情 | API：获取公告详情 | [文档](https://open.dingtalk.com/document/development/obtains-the-details-get-blackboard) |
| 获取公告ID列表 | API：获取未删除公告 ID 列表 | [文档](https://open.dingtalk.com/document/development/obtains-the-id-list-of-announcements-that-are-not-deleted) |
| 获取公告分类列表 | API：获取公告分类 | [文档](https://open.dingtalk.com/document/development/obtains-the-list-of-categories-not-deleted-for-enterprise-announcements) |
| 获取用户可查看的公告 | API：获取用户公告列表 | [文档](https://open.dingtalk.com/document/development/list-the-user-s-announcement-list) |
| 获取公告钉盘空间信息 | API：获取公告钉盘空间 | [文档](https://open.dingtalk.com/document/development/obtain-bulletin-nail-disk-space-information) |
| 查询公告已读未读人员列表 | API：查询已读/未读 | [文档](https://open.dingtalk.com/document/development/query-bulletin-read-unread-persons-list) |

---

## 八、签到（Check-in）

外勤签到管理 API。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 签到 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/sign-check-overview) |
| 获取员工签到信息 | 使用教程 | [文档](https://open.dingtalk.com/document/development/obtain-check-in-information) |
| 获取用户签到记录 | API：获取多用户签到记录 | [文档](https://open.dingtalk.com/document/development/obtain-the-check-in-records-of-multiple-users) |
| 获取部门用户签到记录 | API：获取部门签到数据 | [文档](https://open.dingtalk.com/document/development/get-check-in-data) |

---

## 九、日志（Report）

工作日志管理 API。

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 日志 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/report-log-overview) |
| 三方系统发起和查看日志信息 | 使用教程 | [文档](https://open.dingtalk.com/document/development/log-api-use-cases) |
| 创建日志 | API：创建日志 | [文档](https://open.dingtalk.com/document/development/create-a-log) |
| 保存日志内容 | API：保存自定义日志内容 | [文档](https://open.dingtalk.com/document/development/save-custom-log-content) |
| 获取模板详情 | API：按名称获取模板 | [文档](https://open.dingtalk.com/document/development/query-template-details) |
| 获取用户发出的日志列表 | API：查询员工日志 | [文档](https://open.dingtalk.com/document/development/query-logs-sent-by-an-employee) |
| 获取用户发送日志的概要信息 | API：查看日志概要 | [文档](https://open.dingtalk.com/document/development/view-log-summary-data) |
| 获取日志相关人员列表 | API：按类型获取日志相关人员 | [文档](https://open.dingtalk.com/document/development/obtains-a-list-of-log-related-personnel-by-type) |
| 获取日志接收人员列表 | API：查询日志分享人员 | [文档](https://open.dingtalk.com/document/development/queries-log-sharing-personnel) |
| 获取日志评论详情 | API：查询日志评论 | [文档](https://open.dingtalk.com/document/development/queries-log-comment-details) |
| 获取用户日志未读数 | API：查询未读日志数 | [文档](https://open.dingtalk.com/document/development/querying-the-employee-s-log-is-not-reading) |
| 获取用户可见的日志模板 | API：获取可见模板列表 | [文档](https://open.dingtalk.com/document/development/obtains-the-list-of-visible-log-templates-based-on-the) |

---

## 十、宜搭（Yida）

低代码应用开发平台 API，包括流程、表单、任务、附件、应用管理等。

### 10.1 概述与教程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 概述 | 宜搭 API 整体介绍 | [文档](https://open.dingtalk.com/document/development/overview-yida) |
| 创建、获取、查询及审批宜搭审批单 | 使用教程 | [文档](https://open.dingtalk.com/document/development/suitable-for-the-basic-operation-process-of-approval) |

### 10.2 流程

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 发起宜搭审批流程 | API：发起流程实例 | [文档](https://open.dingtalk.com/document/development/api-startinstance-v2) |
| 删除流程实例 | API：删除流程实例 | [文档](https://open.dingtalk.com/document/development/delete-the-process-instance) |
| 终止流程实例 | API：终止流程 | [文档](https://open.dingtalk.com/document/development/terminate-a-process-instance) |
| 预览审批流程 | API：预览流程 | [文档](https://open.dingtalk.com/document/development/api-previewpublishedprocess) |
| 退回宜搭审批流程 | API：退回流程 | [文档](https://open.dingtalk.com/document/development/api-restartinstance) |
| 获取实例ID列表 | API：获取实例 ID 列表 | [文档](https://open.dingtalk.com/document/development/api-getinstanceidlist-v2) |
| 批量获取流程实例列表 | API：批量查询流程实例 | [文档](https://open.dingtalk.com/document/development/queries-multiple-process-instances) |
| 获取流程实例 | API：查询流程实例 | [文档](https://open.dingtalk.com/document/development/api-getinstances-v2) |
| 根据流程实例ID获取流程实例 | API：按 ID 查询实例 | [文档](https://open.dingtalk.com/document/development/api-getinstancebyid-v2) |
| 通过流程code获取流程定义 | API：获取流程定义 | [文档](https://open.dingtalk.com/document/development/obtain-definition-through-process-code) |

### 10.3 表单

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 批量创建表单实例 | API：批量保存表单数据 | [文档](https://open.dingtalk.com/document/development/create-multiple-form-instances) |
| 新增或更新表单实例 | API：创建或更新表单 | [文档](https://open.dingtalk.com/document/development/api-createorupdateformdata-v2) |
| 获取流程设计结构 | API：获取流程设计 | [文档](https://open.dingtalk.com/document/development/api-getprocessdesign) |
| 获取组件别名列表 | API：获取组件别名 | [文档](https://open.dingtalk.com/document/development/api-getformcomponentaliaslist) |
| 获取指定应用下的表单列表 | API：按应用获取表单列表 | [文档](https://open.dingtalk.com/document/development/depending-on-the-application-id-to-get-the-form-list) |
| 获取表单内的组件信息 | API：获取表单字段定义 | [文档](https://open.dingtalk.com/document/development/get-form-field-information-based-on-form-uuid) |
| 获取员工组件的值 | API：搜索员工字段值 | [文档](https://open.dingtalk.com/document/development/gets-the-value-of-the-employee-component) |
| 获取表单组件定义列表 | API：获取组件定义列表 | [文档](https://open.dingtalk.com/document/development/get-a-list-of-form-component-definitions) |
| 获取子表组件数据 | API：获取子表数据 | [文档](https://open.dingtalk.com/document/development/obtain-child-table-component-data) |
| 获取多个表单实例ID | API：搜索表单实例 ID | [文档](https://open.dingtalk.com/document/development/api-searchformdataidlist-v2) |
| 查询表单实例数据 | API：搜索表单数据 | [文档](https://open.dingtalk.com/document/development/api-searchformdatas-v2) |
| 查询表单的变更记录 | API：查询操作日志 | [文档](https://open.dingtalk.com/document/development/change-records-of-query-forms) |
| 批量获取表单实例数据 | API：批量获取表单数据 | [文档](https://open.dingtalk.com/document/development/obtain-multiple-form-instance-data) |
| 保存表单数据 | API：保存表单数据 | [文档](https://open.dingtalk.com/document/development/api-saveformdata-v2) |
| 批量更新表单实例内的组件值 | API：批量更新组件值 | [文档](https://open.dingtalk.com/document/development/batch-update-of-component-values-in-form-instances) |
| 更新宜搭子表单数据 | API：更新子表 | [文档](https://open.dingtalk.com/document/development/api-updatesubtable) |
| 通过RowId更新子表单数据 | API：通过 RowId 更新子表 | [文档](https://open.dingtalk.com/document/development/update-the-subform-data-via-rowid) |
| 更新表单数据 | API：更新表单数据 | [文档](https://open.dingtalk.com/document/development/api-updateformdata-v2) |
| 查询表单数据 | API：按 ID 查询表单数据 | [文档](https://open.dingtalk.com/document/development/api-getformdatabyid-v2) |
| 删除表单数据 | API：删除表单数据 | [文档](https://open.dingtalk.com/document/development/delete-form-data) |
| 批量删除表单实例 | API：批量删除表单 | [文档](https://open.dingtalk.com/document/development/delete-multiple-form-instances) |
| 通过高级查询获取表单实例数据（含子表单） | API：高级查询（含子表） | [文档](https://open.dingtalk.com/document/development/api-searchformdatasecondgeneration-v2) |
| 通过高级查询获取表单实例数据（不含子表单） | API：高级查询（不含子表） | [文档](https://open.dingtalk.com/document/development/obtain-form-instance-data-using-advanced-query-conditions-excluding-subform) |
| 通过表单实例数据批量更新表单实例 | API：批量更新表单 | [文档](https://open.dingtalk.com/document/development/update-multiple-form-instances-with-the-form-instance-data) |

### 10.4 任务

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取审批记录 | API：查询审批记录 | [文档](https://open.dingtalk.com/document/development/queries-an-approval-record) |
| 同意或拒绝宜搭审批任务 | API：执行审批任务 | [文档](https://open.dingtalk.com/document/development/execute-approval-tasks) |
| 获取组织内某人提交的任务 | API：查询提交的任务 | [文档](https://open.dingtalk.com/document/development/obtains-the-tasks-submitted-by-someone-in-an-organization) |
| 获取组织内已完成的审批任务 | API：查询已完成任务 | [文档](https://open.dingtalk.com/document/development/obtains-the-completed-approval-tasks-in-an-organization) |
| 转交任务 | API：转交任务 | [文档](https://open.dingtalk.com/document/development/transfer-tasks) |
| 查询流程运行任务（VPC） | API：查询运行中任务 | [文档](https://open.dingtalk.com/document/development/query-process-running-tasks-vpc) |
| 获取任务列表（组织维度） | API：组织维度查询任务 | [文档](https://open.dingtalk.com/document/development/query-tasks-from-the-organization-dimension) |
| 获取发送给用户的通知 | API：获取通知 | [文档](https://open.dingtalk.com/document/development/get-notifications-sent-to-users) |
| 查询抄送我的任务列表 | API：查询抄送任务 | [文档](https://open.dingtalk.com/document/development/query-copied-my-task-list-application-dimension) |
| 批量执行宜搭审批任务 | API：批量执行审批 | [文档](https://open.dingtalk.com/document/development/batch-execution-should-take-the-lead-of-approval-tasks) |
| 提交评论 | API：保存表单评论 | [文档](https://open.dingtalk.com/document/development/submit-comment) |
| 批量查询宜搭表单实例的评论 | API：批量查询评论 | [文档](https://open.dingtalk.com/document/development/batch-query-of-comments-appropriate-for-form-instances) |

### 10.5 附件

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取宜搭附件临时免登地址 | API：获取附件免登链接 | [文档](https://open.dingtalk.com/document/development/obtain-the-temporary-free-access-address-of-yixian-accessories) |

### 10.6 应用

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询宜搭应用列表 | API：查询应用列表 | [文档](https://open.dingtalk.com/document/development/query-the-application-list) |

### 10.7 平台管理

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 批量更新宜搭角色成员 | API：批量更新角色成员 | [文档](https://open.dingtalk.com/document/development/batch-rolemembers) |
| 批量删除宜搭角色成员 | API：批量删除角色成员 | [文档](https://open.dingtalk.com/document/development/batch-deleterolemembers) |
| 获取指定宜搭角色的角色详情 | API：获取角色详情 | [文档](https://open.dingtalk.com/document/development/get-roledetailbyid) |
| 获取指定权限矩阵的明细数据 | API：获取矩阵明细 | [文档](https://open.dingtalk.com/document/development/api-getmatrixdetailbyid) |
| 更新指定矩阵的明细数据 | API：更新矩阵数据 | [文档](https://open.dingtalk.com/document/development/api-saveandupdatematrixdata) |
| 批量删除指定矩阵的明细数据 | API：批量删除矩阵数据 | [文档](https://open.dingtalk.com/document/development/api-deletematrixdatabyrowids) |

### 10.8 服务调用

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 查询宜搭表单服务调用执行记录 | API：查询服务调用记录 | [文档](https://open.dingtalk.com/document/development/the-query-should-be-based-on-the-execution-records-of) |

### 10.9 服务日志

| 功能 | 说明 | 参考地址 |
| :--- | :--- | :--- |
| 获取集成自动化日志详情 | API：获取自动化日志详情 | [文档](https://open.dingtalk.com/document/development/api-getautoflowlogdetail) |
| 分页获取集成自动化日志列表 | API：分页查询自动化日志 | [文档](https://open.dingtalk.com/document/development/api-pageautoflowlog) |

---

## 十一、其他服务端 API 模块

以下模块同样属于钉钉服务端 API 体系，在 API 总览中有列出（数据来源于钉钉 API 文档总览页面）：

### 11.1 即时通信 IM

| 模块 | 说明 |
| :--- | :--- |
| 会话管理 | 群管理、群模板、群吊顶、群助手等 |
| 消息通知 | 工作通知消息发送 |
| 机器人 | 消息发送、接收、撤回、互动卡片、机器人管理 |

### 11.2 OA 审批

| 模块 | 说明 |
| :--- | :--- |
| 官方OA审批 | 表单、实例、附件、任务相关 API |
| 自有OA审批 | 企业自有 OA 审批系统对接 |

### 11.3 智能人事

| 模块 | 说明 |
| :--- | :--- |
| 职位管理 | 职位相关 API |
| 花名册 | 员工花名册管理 |
| 员工管理 | 员工入转调离 |
| 员工关系 | 员工关系管理 |

### 11.4 文档/文件

| 模块 | 说明 |
| :--- | :--- |
| 知识库 | 知识库管理 |
| 钉盘 | 企业文件存储 |
| 群文件 | 群文件管理 |
| 媒体文件 | 媒体文件上传下载 |
| 文档（表格） | 在线表格操作 |
| 储存管理 | 存储空间管理 |

### 11.5 音视频

| 模块 | 说明 |
| :--- | :--- |
| 会议 | 视频会议管理 |
| 直播 | 直播相关 API |
| 智能会议室 | 会议室管理 |

### 11.6 其他模块

| 模块 | 说明 |
| :--- | :--- |
| 待办任务 | 个人待办任务管理 |
| Teambition 项目管理 | 项目、任务、工时、企业用户 |
| 智能填表 | 智能填表相关 API |
| 服务窗 | 企业服务窗 |
| 钉钉客联 | 客服连接 |
| 工作台 | 工作台管理 |
| 互动卡片 | 互动卡片开发 |
| 企业文化 | 荣誉、钉钉运动、企业百科 |
| 钉工牌 | 钉工牌相关 API |
| 客户管理（官方CRM） | 客户、联系人、跟进记录、自定义对象、客户群 |
| 应用管理 | 应用生命周期管理 |
| 智能硬件 | 智能硬件设备管理 |
| 专属开放 | 专属钉钉（审计、可信设备、互动服务窗、产业互联等） |
| 行业开放 | 数字乡村、地产、医疗、制造业、设备上钉、服务群、新教育 |
| 生态开放 | 智能客服、小蜜客服、AI、员工服务台、阿里商旅、金智CRM、氚云、e签宝 |

---

## 十二、参考资源

| 资源 | 地址 |
| :--- | :--- |
| 钉钉开放平台文档中心 | https://open.dingtalk.com/document/ |
| 钉钉 API 总览 | https://open.dingtalk.com/document/orgapp/api-overview |
| 钉钉 API Fox 文档 | https://dingtalk.apifox.cn/doc-392466 |
| 服务端API调用指南 | https://open.dingtalk.com/document/development/server-api-calling-guide |
| 全局错误码 | https://open.dingtalk.com/document/development/server-api-error-codes-1 |
| 调用频率限制 | https://open.dingtalk.com/document/development/call-frequency-limit |

---

> **说明**：
> - 本文档中标记为 "API" 的为可直接调用的接口，标记为 "使用教程" 的为官方推荐的使用指南。
> - 第十一章中的模块基于钉钉 API 总览页面整理，具体每个模块下的 API 详情请访问官方文档。
> - 文档更新日期：2026-06-26，基于钉钉开放平台最新文档整理。
