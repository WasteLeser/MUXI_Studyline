# 图书馆系统（Gin + GORM + MySQL）

一个采用 **MVC** 分层的图书借阅后端。前端对接见 [FRONTEND.md](FRONTEND.md)。

## 目录结构

```
library-system/
├── api_test.go          # 权限测试和本机 MySQL 全流程测试
├── main.go              # 程序入口：初始化数据库、注册路由、启动服务
├── config/
│   └── db.go            # 数据库配置：自动建库、连接 MySQL、建表、创建默认管理员
├── models/
│   ├── borrow.go        # Checkout 和 Return 负责借还事务与行锁
│   └── models.go        # 模型层：User / Book / Borrow 结构体与全局 DB
├── controllers/
│   ├── auth.go          # 控制器：注册 Register、登录 Login
│   ├── book.go          # 控制器：图书增删改查
│   └── borrow.go        # 控制器：借书、还书、借阅记录
├── middleware/
│   ├── cors.go          # 跨域和 OPTIONS 预检
│   └── auth.go          # 中间件：登录校验、管理员校验、token 管理
└── routes/
    └── routes.go        # 路由层：把 URL 绑定到控制器
```

对应关系：

| 层 | 作用 | 目录 |
| --- | --- | --- |
| Model 模型 | 定义数据结构，持有数据库连接，处理借还事务 | `models/` |
| View 视图 | 本项目是纯 JSON API，由控制器直接返回 JSON | — |
| Controller 控制器 | 接收请求、处理业务、操作模型、返回结果 | `controllers/` |
| Router 路由 | 把请求 URL 分发给对应控制器和中间件 | `routes/` |
| Middleware 中间件 | 登录态、管理员权限校验 | `middleware/` |
| Config 配置 | 初始化数据库连接 | `config/` |

## 已实现功能

- 用户注册、登录（返回 token，后续请求放在 `Authorization` 请求头）
- 图书列表、查看详情（登录用户）
- 图书新增、修改、删除（仅管理员）
- 借书（库存减 1，生成借阅记录）、还书（库存加 1）
- 借阅记录：管理员看全部，普通用户看自己的
- 启动时自动建库建表，并自动创建默认管理员 `admin / admin123`

## 运行

启动本机 MySQL，在本目录运行以下命令。连接参数可用下方的环境变量覆盖，默认值见 [config/db.go](config/db.go)。

```bash
go run .
```

本机访问 `http://127.0.0.1:8080/api/books`，未带 token 时应返回 401。服务实际监听 `:8080`。当前版本为学习项目，保留了明文密码、默认管理员和内存中的时间戳 token，建议在本机隔离练习。

## 验证接口

在项目目录用 PowerShell 执行。第二条测试命令会用本机 MySQL 创建随机命名的临时库并在结束后清理，要求账号有建库和删库权限。

```powershell
go test -run TestPermissions -v .
$env:LIBRARY_TEST_MYSQL = "1"
go test -run TestLibrary -count=1 -v .
Remove-Item Env:LIBRARY_TEST_MYSQL
```

两个测试都直接调用 Gin，无需先运行服务。手动练习前请先把 [api-test.http](api-test.http) 的 `@baseUrl` 从云端改为 `http://127.0.0.1:8080`。

## 接口一览

| 方法 | 路径 | 权限 | 说明 |
| --- | --- | --- | --- |
| POST | `/api/register` | 公开 | 注册普通用户 |
| POST | `/api/login` | 公开 | 登录，返回 token 和 role |
| GET | `/api/me` | 登录 | 当前登录用户信息（含 role） |
| GET | `/api/books` | 登录 | 查询全部图书 |
| GET | `/api/books/:id` | 登录 | 查询一本书 |
| GET | `/api/borrows` | 登录 | 借阅记录（管理员看全部） |
| POST | `/api/borrow` | 登录 | 借书，body：`{"book_id":1}` |
| POST | `/api/return` | 登录 | 还书，body：`{"book_id":1}` |
| POST | `/api/books` | 管理员 | 新增图书，body：`{"title":"...","author":"...","stock":3}` |
| PUT | `/api/books/:id` | 管理员 | 修改图书 |
| DELETE | `/api/books/:id` | 管理员 | 删除图书 |

登录后各接口的响应头都会带 `X-User-Role`（`admin` / `user`）；注册、借还书、管理员增改删图书的 JSON 响应体里也带 `role` 字段。详细见 [前端说明](FRONTEND.md)。

联调时请留意，已登录用户查看不存在的图书或普通用户尝试管理图书时，错误 JSON 也带有 `role`。修改图书仅更新提交的字段，路径中的 ID 决定修改目标。格式错误的修改请求返回 400，图书增删改或借还写入遇到数据库错误时返回 500。

## 部署到云服务器（Linux）

数据库连接参数已支持环境变量覆盖：`DB_USER`、`DB_PASS`、`DB_HOST`、`DB_PORT`、`DB_NAME`（不设置则沿用本机默认值）。

```powershell
# 1. 本机交叉编译 Linux 二进制（amd64；ARM 服务器把 GOARCH 改成 arm64）
$env:GOOS='linux'; $env:GOARCH='amd64'
go build -o library-system-linux .
Remove-Item Env:GOOS, Env:GOARCH

# 2. 上传到服务器
ssh root@服务器IP "mkdir -p /opt/library-system"
scp library-system-linux root@服务器IP:/opt/library-system/library-system
scp -r deploy root@服务器IP:/opt/library-system/
```

服务器上准备 MySQL、环境变量文件和 systemd（`deploy/` 目录已提供样例）：

```bash
sudo apt install -y mysql-server
sudo systemctl enable --now mysql

sudo mysql <<'SQL'
CREATE USER 'libuser'@'127.0.0.1' IDENTIFIED BY '换成强密码';
GRANT ALL PRIVILEGES ON library_db.* TO 'libuser'@'127.0.0.1';
FLUSH PRIVILEGES;
SQL

sudo cp deploy/library-system.env.example /etc/library-system.env
sudo nano /etc/library-system.env          # 填入数据库密码
sudo chmod 600 /etc/library-system.env

sudo cp deploy/library-system.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now library-system
sudo systemctl status library-system
```

云服务器安全组放行 TCP `8080` 入方向，然后访问 `http://服务器IP:8080`。生产环境建议用 Nginx 反代并配置 HTTPS，把 MySQL 3306 只留在本机，不要对公网开放。
