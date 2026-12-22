package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smallgo/server/database"
	"smallgo/server/middleware"
)

// sessionCookieOf 取响应里的应用会话 cookie。
func sessionCookieOf(t *testing.T, w *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "token" {
			return cookie
		}
	}
	t.Fatalf("no token cookie, headers: %v", w.Header().Values("Set-Cookie"))
	return nil
}

// doFnOSJSONWithCookie 在网关请求上追加应用会话 cookie。
func doFnOSJSONWithCookie(r http.Handler, method, path, uid, username string, body interface{}, cookie *http.Cookie) *httptest.ResponseRecorder {
	var buf *strings.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		buf = strings.NewReader(string(b))
	} else {
		buf = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if uid != "" {
		req.Header.Set("X-Trim-Userid", uid)
		req.Header.Set("X-Trim-Username", username)
		req.Header.Set("X-Trim-Isadmin", "true")
		req = req.WithContext(middleware.MarkFnOSGateway(req.Context()))
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// TestGatewayPasswordLoginSessionViaCookie 复现并锁住审核驳回的那条链路：
// 统一网关域上用应用账号登录后，前端不带 Authorization（会被接入层拦），
// 必须靠登录响应种下的 HttpOnly 会话 Cookie 继续访问 /api/version/check；
// 否则该接口 401，request 拦截器把用户踢回登录页。
func TestGatewayPasswordLoginSessionViaCookie(t *testing.T) {
	r, db := setupFnOSTestRouter(t)
	const base = "/app/techfunway-contract/api"

	// 注册期间即使网关注入了 NAS 身份，也只创建应用账号，不自动绑定。
	w := doFnOSJSON(r, http.MethodPost, base+"/auth/register", "1000", "nas-admin", map[string]string{"username": "admin", "password": "secret123"})
	if w.Code != http.StatusOK {
		t.Fatalf("gateway register status %d body %s", w.Code, w.Body.String())
	}
	var admin database.User
	if err := db.Where("username = ?", "admin").First(&admin).Error; err != nil {
		t.Fatal(err)
	}
	if admin.FnOSUserID != nil {
		t.Fatalf("gateway register must not bind fn_os_user_id, got %v", *admin.FnOSUserID)
	}
	cookie := sessionCookieOf(t, w)
	if cookie.Path != "/app/techfunway-contract" || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge <= 0 {
		t.Fatalf("gateway register must issue constrained app session cookie, got %#v", cookie)
	}

	// 账密登录走同一条 Cookie 通道（审核描述的就是这一步之后 401）。
	w = doFnOSJSON(r, http.MethodPost, base+"/auth/login", "1000", "nas-admin", map[string]string{"username": "admin", "password": "secret123"})
	if w.Code != http.StatusOK {
		t.Fatalf("gateway login status %d body %s", w.Code, w.Body.String())
	}
	cookie = sessionCookieOf(t, w)
	if cookie.Value == "" {
		t.Fatal("login session cookie is empty")
	}
	if err := db.First(&admin, admin.ID).Error; err != nil || admin.FnOSUserID != nil {
		t.Fatalf("password login must not auto-bind fn_os_user_id: user=%#v err=%v", admin, err)
	}

	// 只带 Cookie、不带 Authorization —— 这正是网关域前端的真实请求形态。
	w = doFnOSJSONWithCookie(r, http.MethodGet, base+"/version/check", "1000", "nas-admin", nil, cookie)
	if w.Code != http.StatusOK || decode(t, w)["code"].(float64) != 0 {
		t.Fatalf("gateway /api/version/check with cookie: status %d body %s", w.Code, w.Body.String())
	}

	// 会话来源应判为应用自有（auth_via=token），不是跟随 NAS 的 gateway 会话。
	w = doFnOSJSONWithCookie(r, http.MethodGet, base+"/auth/check", "1000", "nas-admin", nil, cookie)
	data := decode(t, w)["data"].(map[string]interface{})
	if data["authenticated"] != true || data["session_source"] != "app" {
		t.Fatalf("cookie session check = %#v, want authenticated app session", data)
	}
	w = doFnOSJSONWithCookie(r, http.MethodGet, base+"/bootstrap", "1000", "nas-admin", nil, cookie)
	boot := decode(t, w)["data"].(map[string]interface{})
	if boot["session_source"] != "app" {
		t.Fatalf("cookie bootstrap session_source=%v, want app", boot["session_source"])
	}

	// 退出要清 Cookie（否则被旧 cookie 认回来）。
	w = doFnOSJSONWithCookie(r, http.MethodPost, base+"/auth/logout", "1000", "nas-admin", nil, cookie)
	if w.Code != http.StatusOK {
		t.Fatalf("logout status %d body %s", w.Code, w.Body.String())
	}
	cleared := false
	for _, c := range w.Result().Cookies() {
		if c.Name == "token" && c.MaxAge < 0 && c.Path == "/app/techfunway-contract" {
			cleared = true
		}
	}
	if !cleared {
		t.Fatalf("logout must clear the app session cookie, got %v", w.Result().Cookies())
	}
}

// TestDirectPasswordLoginDoesNotSetSessionCookie：直连（非飞牛）部署不种网关 Cookie，
// 仍然走 Authorization Bearer，行为与原来一致。
func TestDirectPasswordLoginDoesNotSetSessionCookie(t *testing.T) {
	r, _, _ := setupTestRouter(t)
	w := doJSON(r, http.MethodPost, "/api/auth/register", "", map[string]string{"username": "admin", "password": "secret123"})
	if w.Code != http.StatusOK || len(w.Result().Cookies()) != 0 {
		t.Fatalf("direct register must not set cookie: status %d cookies %v", w.Code, w.Result().Cookies())
	}
	w = doJSON(r, http.MethodPost, "/api/auth/login", "", map[string]string{"username": "admin", "password": "secret123"})
	if w.Code != http.StatusOK || len(w.Result().Cookies()) != 0 {
		t.Fatalf("direct login must not set cookie: status %d cookies %v", w.Code, w.Result().Cookies())
	}
	data := decode(t, w)["data"].(map[string]interface{})
	tok, _ := data["token"].(string)
	if tok == "" {
		t.Fatal("direct login missing token")
	}
	w = doJSON(r, http.MethodGet, "/api/version/check", tok, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("direct /api/version/check with bearer: status %d body %s", w.Code, w.Body.String())
	}
}
