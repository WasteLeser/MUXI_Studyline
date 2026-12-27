package main

import (
	"crypto/rand"
	"encoding/json"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"library-system/config"
	"library-system/middleware"
	"library-system/models"
	"library-system/routes"

	"github.com/gin-gonic/gin"
)

// 直接把请求交给 Gin，不监听端口，也不访问线上服务。
func request(r *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
	req.Header.Set("Authorization", token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestPermissions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := routes.SetupRouter()
	w := request(r, "OPTIONS", "/books", "", "")
	if w.Code != 204 || w.Header().Get("Access-Control-Expose-Headers") != "X-User-Role" {
		t.Fatal("跨域预检失败", w.Code, w.Header())
	}
	user := middleware.NewToken(models.User{Role: "user"})
	for _, route := range r.Routes() {
		if route.Path == "/api/login" || route.Path == "/api/register" {
			continue
		}
		path := strings.TrimPrefix(route.Path, "/api")
		if strings.HasPrefix(path, "/books") && route.Method != "GET" {
			w := request(r, route.Method, path, user, "")
			if w.Code != 403 || w.Header().Get("X-User-Role") != "user" {
				t.Errorf("%s %s 普通用户应被拒绝", route.Method, path)
			}
		}
		w := request(r, route.Method, path, "", "")
		if w.Code != 401 || w.Body.String() != `{"msg":"请先登录"}` {
			t.Errorf("%s %s 未登录时得到 %d %s", route.Method, route.Path, w.Code, w.Body)
		}
	}
}

func TestLibrary(t *testing.T) {
	if os.Getenv("LIBRARY_TEST_MYSQL") != "1" {
		t.Skip("设置 LIBRARY_TEST_MYSQL=1 后使用本机 MySQL 的临时库")
	}
	name := "library_test_" + strings.ToLower(rand.Text())
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_NAME", name)
	config.InitDB()
	db := models.DB
	t.Cleanup(func() {
		if err := db.Exec("DROP DATABASE " + name).Error; err != nil {
			t.Error(err)
		}
		sqlDB, _ := db.DB()
		sqlDB.Close()
	})

	gin.SetMode(gin.TestMode)
	r := routes.SetupRouter()
	check := func(method, path, token, body string, code int, role, want string) string {
		t.Helper()
		w := request(r, method, path, token, body)
		got := w.Body.String()
		if w.Code != code || w.Header().Get("X-User-Role") != role {
			t.Fatalf("%s %s 得到 %d %s，期望 %d role=%s", method, path, w.Code, got, code, role)
		}
		if path != "/login" {
			t.Logf("%s %s → %d %s", method, path, w.Code, got)
		}
		if want != "" && got != want {
			t.Fatalf("%s %s 得到 %s，期望 %s", method, path, got, want)
		}
		return got
	}
	login := func(body, role string) string {
		got := check("POST", "/login", "", body, 200, role, "")
		var result map[string]string
		if json.Unmarshal([]byte(got), &result) != nil || result["token"] == "" || result["role"] != role {
			t.Fatal("登录结果异常")
		}
		return result["token"]
	}

	const account = `{"username":"tom","password":"test","role":"admin"}`
	const book = `{"title":"Go","author":"木犀","stock":1}`
	const id = `{"book_id":1}`
	admin := login(`{"username":"admin","password":"admin123"}`, "admin")
	check("POST", "/register", "", account, 200, "user", `{"msg":"注册成功","role":"user"}`)
	check("POST", "/register", "", account, 400, "", `{"msg":"用户名已存在"}`)
	check("POST", "/login", "", `{}`, 401, "", `{"msg":"用户名或密码错误"}`)
	user := login(account, "user")
	check("GET", "/me", user, "", 200, "user", `{"id":2,"role":"user","username":"tom"}`)
	check("GET", "/me", "Bearer "+user, "", 401, "", `{"msg":"请先登录"}`)
	check("GET", "/books", user, "", 200, "user", "[]")
	check("POST", "/books", user, book, 403, "user", `{"msg":"需要管理员权限","role":"user"}`)
	check("POST", "/books", admin, book, 200, "admin", `{"data":{"ID":1,"Title":"Go","Author":"木犀","Stock":1},"msg":"添加成功","role":"admin"}`)
	check("PUT", "/books/1", admin, `{"title":"Go2"}`, 200, "admin", `{"msg":"修改成功","role":"admin"}`)
	check("POST", "/borrow", user, id, 200, "user", `{"msg":"借书成功","role":"user"}`)
	check("GET", "/books/1", user, "", 200, "user", `{"ID":1,"Title":"Go2","Author":"木犀","Stock":0}`)
	check("POST", "/borrow", user, id, 400, "user", `{"msg":"库存不足","role":"user"}`)
	check("GET", "/borrows", admin, "", 200, "admin", `[{"ID":1,"UserID":2,"BookID":1,"Status":"borrowed"}]`)
	check("POST", "/return", admin, id, 400, "admin", `{"msg":"没有借这本书","role":"admin"}`)
	check("POST", "/return", user, id, 200, "user", `{"msg":"还书成功","role":"user"}`)
	check("POST", "/return", user, id, 400, "user", `{"msg":"没有借这本书","role":"user"}`)
	check("GET", "/books", user, "", 200, "user", `[{"ID":1,"Title":"Go2","Author":"木犀","Stock":1}]`)
	check("POST", "/borrow", admin, id, 200, "admin", `{"msg":"借书成功","role":"admin"}`)
	check("GET", "/borrows", user, "", 200, "user", `[{"ID":1,"UserID":2,"BookID":1,"Status":"returned"}]`)
	check("POST", "/return", admin, id, 200, "admin", `{"msg":"还书成功","role":"admin"}`)
	// 修改库存为 0 和省略库存的含义不同。请求体里的 ID 不能改变目标。
	check("PUT", "/books/1", admin, `{"ID":9,"Stock":0}`, 200, "admin", `{"msg":"修改成功","role":"admin"}`)
	check("GET", "/books/1", user, "", 200, "user", `{"ID":1,"Title":"Go2","Author":"木犀","Stock":0}`)
	check("PUT", "/books/1", admin, `{"stock":1}`, 200, "admin", `{"msg":"修改成功","role":"admin"}`)

	// 人为复用已存在的主键，让借阅记录插入失败。库存也应该回滚。
	duplicate := models.Borrow{ID: 1, UserID: 2, BookID: 1}
	if duplicate.Checkout() == nil {
		t.Fatal("重复主键应使借书事务失败")
	}
	check("GET", "/books/1", user, "", 200, "user", `{"ID":1,"Title":"Go2","Author":"木犀","Stock":1}`)

	// 两人同时借最后一本，只能一人成功。胜者同时发两次还书，也只能成功一次。
	race := func(path, a, b string) string {
		type result struct {
			token string
			code  int
		}
		results := make(chan result, 2)
		for _, token := range []string{a, b} {
			go func() {
				results <- result{token, request(r, "POST", path, token, id).Code}
			}()
		}
		first, second := <-results, <-results
		if first.code == 400 {
			first, second = second, first
		}
		if first.code != 200 || second.code != 400 {
			t.Fatalf("%s 并发请求的状态码为 %d、%d", path, first.code, second.code)
		}
		return first.token
	}
	winner := race("/borrow", user, admin)
	check("GET", "/books/1", user, "", 200, "user", `{"ID":1,"Title":"Go2","Author":"木犀","Stock":0}`)
	race("/return", winner, winner)
	check("GET", "/books/1", user, "", 200, "user", `{"ID":1,"Title":"Go2","Author":"木犀","Stock":1}`)

	for range 2 {
		check("DELETE", "/books/1", admin, "", 200, "admin", `{"msg":"删除成功","role":"admin"}`)
	}
	check("GET", "/books/1", user, "", 404, "user", `{"msg":"图书不存在","role":"user"}`)
	check("POST", "/borrow", user, id, 404, "user", `{"msg":"图书不存在","role":"user"}`)
}
