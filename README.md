# 本项目用于 Gin 后端学习

基于 Gin + GORM + MySQL 的 TodoList 后端, 附带一个同源托管的单页前端 (`web/index.html`), 支持注册, 登录, 待办增删改查, 筛选/排序/分页, 截止时间, 修改资料与退出登录.

## 1. 运行环境

| 组件  | 版本                               |
| ----- | ---------------------------------- |
| Go    | 1.27.4                             |
| Gin   | v1.12.0                            |
| Gorm  | v1.31.2                            |
| Mysql | 8.0.46                             |
| JWT   | `github.com/golang-jwt/jwt` v3.2.2 |

## 2. 快速开始

### 2.1 准备数据库

```sql
mysql -u <username> -p < config/schema.sql
```

> 数据库账号需要具备 `CREATE DATABASE` 权限 (初始化脚本会建库建表).

### 2.2 准备配置

> `config/config.example.yml` 提供了配置模板

```bash
cp config/config.example.yml config/config.yml
```

编辑 `config/config.yml`, 填入实际 mysql 信息:

```yaml
app:
  name: GoMallApp
  port: :3000
  jwtSecret: <JWT-SECRET>

database:
  host: 127.0.0.1
  port: 3306
  user: <db-user>
  password: <db-password>
  name: go_mall_db
  maxidleconns: 10
  maxopenconns: 100
```

### 2.3 启动

```bash
go mod download
go run .
```

> 看到 `Listening and serving HTTP on :3000` 即启动成功.

### 2.4 访问地址

| 用途     | 地址                      |
| -------- | ------------------------- |
| Web 页面 | http://localhost:3000/    |
| API 基址 | http://localhost:3000/api |

### 2.5 停止

使用 Ctrl+C 以终止整个进程

### 2.6 测试

使用简单的自动化测试

```bash
go test -count=1 -v .
```

> 测试使用 `go_mall_test_db` (schema.sql 已一并创建), 运行前需完成 2.1, 2.2 并保证 MySQL 可连.

实际结果:

```text
=== RUN   TestUserOption
--- PASS: TestUserOption (0.28s)
=== RUN   TestProfile
--- PASS: TestProfile (0.84s)
=== RUN   TestTodo
--- PASS: TestTodo (0.69s)
=== RUN   TestDBFailure
--- PASS: TestDBFailure (0.29s)
PASS
ok  	gomall	2.227s
```

## 3. 使用

打开 http://localhost:3000/ 后:

1. **注册**: 填用户名, 密码 (至少 6 位) -> 返回 201
2. **登录**: 用刚注册的账号登录, token 存入浏览器 localStorage
3. **新增待办**: 填写标题 (必填), 内容, 截止时间 (可选)
4. **管理待办**: 勾选完成, 编辑, 删除
5. **筛选排序分页**: 工具条可按完成状态筛选, 按创建时间/截止时间排序, 切换页码
6. **修改资料**: 右上角可改用户名; 改密码需输入当前密码, 成功后会自动登出
7. **退出登录**: 右上角"退出", 服务端递增 `token_version` 使 token 失效
8. **主题切换**: 右上角可切换亮色 / 暗色主题

## 4. 接口文档

共 10 个接口, 全部返回 JSON, 错误统一为 `{"error": "..."}`.

| 方法   | 路径                | 鉴权 | 说明                          |
| ------ | ------------------- | :--: | ----------------------------- |
| POST   | `/api/users`        | 否   | 注册                          |
| POST   | `/api/users/login`  | 否   | 登录, 返回 token              |
| GET    | `/api/users`        | 是   | 获取个人信息                  |
| PATCH  | `/api/users`        | 是   | 修改用户名 / 密码             |
| POST   | `/api/users/logout` | 是   | 退出登录                      |
| POST   | `/api/todos`        | 是   | 新建待办                      |
| GET    | `/api/todos`        | 是   | 待办列表 (支持筛选/排序/分页) |
| GET    | `/api/todos/{id}`   | 是   | 单个待办                      |
| PATCH  | `/api/todos/{id}`   | 是   | 更新待办                      |
| DELETE | `/api/todos/{id}`   | 是   | 删除待办                      |

鉴权头写法:

```http
Authorization: Bearer <token>
```

> 详细可查询 [Apifox 文档](https://s.apifox.cn/629110e5-3e1f-4c60-9428-463035977cea)  
> [本地文档](./doc/apifox_api.json)

调试用例保存在 Apifox 在线项目中:

- 单接口用例: 正常登录, 列表筛选排序分页, 未登录 401, 越权 404, 登出后访问 401
- 自动化场景"登录_登出_凭证失效验证": 登录 200 -> 登出 200 -> 访问 /api/todos 401, 3/3 通过
- 运行报告: [doc/test_report.html](./doc/test_report.html)
- [本地文档](doc/apifox_api.json) 为 Apifox 原生导出, 含 6 条用例与自动化场景 (OpenAPI 定义 api.yaml 不含用例)

### 4.1 导入到 Apifox

仓库提供 OpenAPI 3.0 定义: [doc/api.yaml](./doc/api.yaml) (另附 Apifox 原生导出 [doc/apifox_api.json](./doc/apifox_api.json)).

1. Apifox -> 新建项目 -> 项目设置 -> 导入数据 -> OpenAPI/Swagger -> 选择 `doc/api.yaml`
2. 进入"环境管理" -> 开发环境:
   - 前置 URL: `http://localhost:3000`
   - 变量 `token`: 先留空
3. 运行"用户登录"接口, 在"后置操作"中提取变量:
   - 变量名 `token`, 来源 JSON Path, 表达式 `$.token`, 作用域选环境变量
4. 其余鉴权接口的 Header 统一写 `Authorization: {{token}}`

> 登录返回的 token 已含 `Bearer ` 前缀, **不要**写成 `Bearer {{token}}`, 否则会双 Bearer 导致 401.

### 列表查询参数

| 参数      | 类型    | 说明                                         |
| --------- | ------- | -------------------------------------------- |
| completed | boolean | 按完成状态筛选, 不传为全部                   |
| sort      | string  | `created_at` / `deadline`, 默认 `created_at` |
| order     | string  | `asc` / `desc`, 默认 `desc`                  |
| page      | integer | 1~1000, 默认 1                               |
| size      | integer | 1~100, **不传默认为 50**                    |

### 示例账号

| 用户名   | 密码   |
| -------- | ------ |
| 测试账号 | 123456 |

> 示例账号仅用于本地调试, 实际使用请自行注册. 文档中的 token 为已失效的占位示例.

## 5. 完成情况

**基础要求**

- [x] 用户注册 / 登录, 密码经 bcrypt 哈希存储, 不存明文
- [x] 修改用户名 / 修改密码
- [x] 退出登录 (`token_version` 机制使旧 token 失效)
- [x] JWT 鉴权中间件, 校验签名, 过期时间与 `token_version`
- [x] 待办增删改查, 按 `user_id` 隔离数据
- [x] 统一响应约定: HTTP 状态码 + `{"error"}` / `{"msg"}`, 不使用 `code` 字段
- [x] 单页前端, 同源托管于 `/`, 无额外静态资源

**Bonus**

- [x] 待办筛选 (按完成状态)
- [x] 排序 (创建时间 / 截止时间, 升序 / 降序)
- [x] 分页 (page / size)
- [x] 截止时间 (可空, 前端按临期/逾期着色)

**工程化**

- [x] 初始化脚本 `config/schema.sql` (可重复执行)
- [x] 自动化测试 4 组, 覆盖正常 / 异常 / 越权 / DB 故障
- [x] Apifox 接口文档与调试用例
- [ ] Docker 化

## 6. 验证记录

### 6.1 浏览器操作

| 步骤 | 操作                          | 结果                            |
| ---- | ----------------------------- | ------------------------------- |
| 1    | 打开 http://localhost:3000/   | 显示登录/注册界面               |
| 2    | 注册新账号                    | 提示注册成功                    |
| 3    | 登录                          | 进入待办列表                    |
| 4    | 新建待办 (含截止时间)         | 列表出现新条目, 按临期/逾期着色 |
| 5    | 勾选完成                      | 状态更新                        |
| 6    | 编辑标题/内容                 | 列表实时更新                    |
| 7    | 筛选"未完成" + 按截止时间升序 | 按条件过滤排序                  |
| 8    | 每页 5 条翻到第 2 页          | 分页器显示总数与页码            |
| 9    | 只改用户名                    | 成功且保持登录                  |
| 10   | 修改密码                      | 成功并自动登出                  |
| 11   | 用旧密码登录                  | 提示用户名或密码错误            |
| 12   | 退出登录后刷新页面            | 回到登录界面                    |
| 13   | 切换亮色/暗色主题             | 生效并持久化                    |

### 6.2 Apifox 调试

| 用例                  | 期望                             | 实际 |
| --------------------- | -------------------------------- | ---- |
| 正常登录              | 200                              | 200  |
| 列表筛选排序分页      | 200                              | 200  |
| 未登录访问 /api/todos | 401 Missing Authorization Header | 401  |
| 越权访问他人待办      | 404 不存在或无权访问             | 404  |
| 登出后旧 token        | 401 invalid token                | 401  |

自动化场景"登录_登出_凭证失效验证"3/3 通过, 报告见 [doc/test_report.html](./doc/test_report.html).

### 6.3 应用重启验证

1. 启动服务, 注册登录并新建待办
2. Ctrl+C 停止, 重新 go run .
3. 刷新页面: 待办仍在 (MySQL 持久化), 登录状态仍有效
4. 退出登录后重启, 用旧 token 请求 /api/todos: 401, 说明 token_version 持久化生效

## 7. 已知问题

1. 在之前的 Git 提交中将保存密码的 config.yml 错误上传
2. 退出登录后 token-version 刷新导致旧 token 失效, 全设备下线, 需要重新登录
3. 部分返回体的状态码可能不匹配
4. 修改密码后需重新登录 (旧 token 失效)

## 8. 未完成内容

- docker 镜像由 AI 生成, 在 release 提交了一份测试镜像, 不建议使用
  - 测试镜像: https://github.com/feiwuy/Go-mall/releases/tag/v1.0.0
- 未配置 CI 自动化流水线
- Apifox 调试用例仅保存在在线项目中, 不随 OpenAPI 导出 (已导出测试报告留档)

## 9. AI 使用说明

本项目的前端界面 `web/index.html` 以及 docker 镜像完全由 AI 生成

README 大部分由 AI 生成 (我实在不会写文档)

部分测试用例, Api 接口定义以及业务逻辑在 AI 辅助下完成
