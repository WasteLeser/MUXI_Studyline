# 图书馆系统前端对接说明

## 基本信息

- **接口地址（Base URL）**：`http://101.132.177.67:8080`
- **数据格式**：请求和响应均为 JSON（UTF-8）
- **跨域**：后端已开启 CORS，允许任意来源、方法和 `Authorization` 请求头，浏览器可直接调用
- **登录方式**：登录成功后拿到的 token 放在请求头 `Authorization` 中。**直接放 token 本身，不要加 `Bearer ` 前缀**，例如：

```http
Authorization: 1797947333435778772
```

- **默认管理员账号**：`admin` / `admin123`（仅用于联调，正式使用前建议修改）
- **注意**：token 保存在后端内存中，服务重启后所有 token 会失效，接口返回 401 时让用户重新登录即可。

## 角色 role 怎么拿（前端权限区分）

- 登录成功时，响应体里直接有 `role`（`admin` 管理员 / `user` 普通用户），前端可以存下来。
- 登录成功后，之后所有携带有效 token 的接口响应（token 无效返回的 401 除外）响应头里都会带 `X-User-Role`；注册成功响应也会带。后端已通过 CORS 暴露该头，前端可以这样读：

```js
const role = res.headers.get('X-User-Role') // 'admin' 或 'user'
```

- 也可以随时调用 `GET /api/me`（带 token）获取当前用户信息，返回：

```json
{ "id": 1, "username": "admin", "role": "admin" }
```

- 返回对象/消息的接口（注册、借书、还书、管理员增改删图书）在 JSON 里也带了 `role` 字段。
- 查询图书、查询借阅记录返回的是数组，数组本身不能带字段，请用响应头 `X-User-Role` 或 `/api/me` 拿角色。

## 统一响应格式

接口出错时返回：

```json
{ "msg": "错误说明" }
```

常见状态码：

| 状态码 | 含义 |
| --- | --- |
| 200 | 成功 |
| 400 | 参数错误或业务失败（库存不足、没有借这本书等） |
| 401 | 未登录或 token 已失效，返回 `{"msg":"请先登录"}` |
| 403 | 已登录但不是管理员，返回 `{"msg":"需要管理员权限"}` |
| 404 | 图书不存在，返回 `{"msg":"图书不存在"}` |

## 数据结构（JSON 字段名区分大小写！）

> 后端的 Book、Borrow 结构体没有加 json tag，所以返回的字段名是**大写开头**的，前端取值时请按下面的字段名来。

### Book 图书

```json
{
  "ID": 1,
  "Title": "Go 语言圣经",
  "Author": "Alan Donovan",
  "Stock": 3
}
```

请求体里字段大小写不敏感（`title` 或 `Title` 都可以），推荐统一用下划线/小写风格：
新增/修改图书时传 `title`、`author`、`stock`。

### Borrow 借阅记录

```json
{
  "ID": 1,
  "UserID": 2,
  "BookID": 1,
  "Status": "borrowed"
}
```

`Status` 取值：`borrowed`（借出中）、`returned`（已归还）。

## 接口一览

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| POST | `/api/register` | 公开 | 注册普通用户 |
| POST | `/api/login` | 公开 | 登录，返回 token 和 role |
| GET | `/api/me` | 登录 | 获取当前登录用户信息（含 role） |
| GET | `/api/books` | 登录 | 查询全部图书 |
| GET | `/api/books/:id` | 登录 | 查询一本书 |
| POST | `/api/borrow` | 登录 | 借书 |
| POST | `/api/return` | 登录 | 还书 |
| GET | `/api/borrows` | 登录 | 借阅记录（管理员看全部，普通用户看自己的） |
| POST | `/api/books` | 管理员 | 新增图书 |
| PUT | `/api/books/:id` | 管理员 | 修改图书 |
| DELETE | `/api/books/:id` | 管理员 | 删除图书 |

## 接口详情

### 1. 注册

`POST /api/register`

请求体：

```json
{ "username": "alice", "password": "123456" }
```

成功返回：

```json
{ "msg": "注册成功", "role": "user" }
```

说明：注册出来的用户角色固定是普通用户 `user`，不能注册管理员。
错误：用户名或密码为空返回 400 `{"msg":"用户名和密码不能为空"}`；用户名已存在返回 400 `{"msg":"用户名已存在"}`。

### 2. 登录

`POST /api/login`

请求体：

```json
{ "username": "admin", "password": "admin123" }
```

成功返回：

```json
{
  "token": "1797947333435778772",
  "role": "admin"
}
```

`role` 是账号权限：`admin` 表示管理员，`user` 表示普通用户。前端可以用它决定是否显示管理员的增删改图书按钮。之后每次请求的响应头也会带 `X-User-Role`。

错误：401 `{"msg":"用户名或密码错误"}`。

### 2.1 获取当前用户信息

`GET /api/me`

需要请求头 `Authorization: <token>`。成功返回：

```json
{ "id": 1, "username": "admin", "role": "admin" }
```

前端刷新页面后如果只存了 token，可以用这个接口重新拿 `role`。

### 3. 查询全部图书

`GET /api/books`

需要请求头 `Authorization: <token>`。

成功返回（数组，可能为空数组 `[]`）：

```json
[
  { "ID": 1, "Title": "Go 语言圣经", "Author": "Alan Donovan", "Stock": 3 }
]
```

### 4. 查询单本图书

`GET /api/books/:id`

成功返回单个图书对象；不存在返回 404 `{"msg":"图书不存在"}`。

### 5. 借书

`POST /api/borrow`

请求体：

```json
{ "book_id": 1 }
```

成功返回：

```json
{ "msg": "借书成功", "role": "user" }
```

错误：
- 图书不存在：404 `{"msg":"图书不存在","role":"user"}`
- 库存不足：400 `{"msg":"库存不足","role":"user"}`
- 未登录：401

### 6. 还书

`POST /api/return`

请求体：

```json
{ "book_id": 1 }
```

成功返回：

```json
{ "msg": "还书成功", "role": "user" }
```

错误：没有借这本书返回 400 `{"msg":"没有借这本书","role":"user"}`。

### 7. 查看借阅记录

`GET /api/borrows`

- 管理员：返回所有人的借阅记录
- 普通用户：只返回自己的借阅记录

返回示例：

```json
[
  { "ID": 1, "UserID": 2, "BookID": 1, "Status": "borrowed" }
]
```

### 8. 新增图书（管理员）

`POST /api/books`

请求体：

```json
{ "title": "Go 语言圣经", "author": "Alan Donovan", "stock": 3 }
```

成功返回：

```json
{
  "msg": "添加成功",
  "data": { "ID": 2, "Title": "Go 语言圣经", "Author": "Alan Donovan", "Stock": 3 },
  "role": "admin"
}
```

错误：标题为空或参数错误返回 400 `{"msg":"参数错误","role":"admin"}`；非管理员返回 403 `{"msg":"需要管理员权限","role":"user"}`。

### 9. 修改图书（管理员）

`PUT /api/books/:id`

请求体可以只传要修改的字段，例如：

```json
{ "title": "Go 语言圣经（第 2 版）", "author": "Alan Donovan", "stock": 5 }
```

成功返回：

```json
{ "msg": "修改成功", "role": "admin" }
```

不存在返回 404 `{"msg":"图书不存在","role":"admin"}`。

### 10. 删除图书（管理员）

`DELETE /api/books/:id`

成功返回：

```json
{ "msg": "删除成功", "role": "admin" }
```

注意：删除不存在的 ID 也会返回成功。

## 前端调用示例

```js
const BASE = 'http://101.132.177.67:8080'

async function api(path, { method = 'GET', token, body } = {}) {
  const headers = {}
  if (body !== undefined) headers['Content-Type'] = 'application/json'
  if (token) headers['Authorization'] = token

  const res = await fetch(BASE + path, {
    method,
    headers,
    body: body === undefined ? undefined : JSON.stringify(body)
  })

  const data = await res.json()
  // 任意接口都能从响应头拿到当前角色
  if (res.headers.get('X-User-Role')) data.role = res.headers.get('X-User-Role')
  if (!res.ok) {
    throw new Error(data.msg || `请求失败（${res.status}）`)
  }
  return data
}

// 登录
const { token, role } = await api('/api/login', {
  method: 'POST',
  body: { username: 'admin', password: 'admin123' }
})
// role === 'admin' 为管理员，role === 'user' 为普通用户

// 页面刷新后只知道 token 时，可以重新拿角色
const me = await api('/api/me', { token }) // { id, username, role }

// 查询图书
const books = await api('/api/books', { token })

// 借书
await api('/api/borrow', { method: 'POST', token, body: { book_id: 1 } })
```

## 常见问题

### 为什么浏览器直接打开 `http://101.132.177.67:8080/` 是 404？

因为后端只注册了 `/api/...` 的接口路由，没有配置首页和静态页面。根路径 `/` 没有对应路由，所以 Gin 返回 `404 page not found`，这是正常现象，不是服务坏了。

前端页面需要单独运行在别的地方（例如 Vite/React/Vue 开发服务器或 Nginx），然后通过上面这些 `/api/...` 地址去调用后端。后端已经配置好 CORS，前端页面和接口不同源也能正常请求。

### 为什么接口返回 401？

- 没在 `Authorization` 头里带 token；
- token 写错了，或加了多余的 `Bearer ` 前缀；
- 后端服务重启过，token 已失效，重新登录即可。

### 为什么接口返回 403？

当前登录的是普通用户，但调用了管理员接口（新增/修改/删除图书）。换管理员账号登录即可。
