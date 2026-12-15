package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"messenger_v2/internal/domain"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func testAdministration(t *testing.T, db *sql.DB, adminPassword, userPassword string) {
	t.Run("administration", func(t *testing.T) {
		server := httptest.NewServer(newHandler(db))
		defer server.Close()
		newClient := func() *http.Client {
			jar, _ := cookiejar.New(nil)
			return &http.Client{Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
		}
		request := func(client *http.Client, method, path string, body io.Reader, want int) []byte {
			t.Helper()
			r, err := http.NewRequest(method, server.URL+path, body)
			if err != nil {
				t.Fatal(err)
			}
			if body != nil {
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			}
			res, err := client.Do(r)
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			data, _ := io.ReadAll(res.Body)
			if res.StatusCode != want {
				t.Fatalf("%s %s: got %d, want %d: %s", method, path, res.StatusCode, want, data)
			}
			return data
		}
		login := func(email, password string) *http.Client {
			t.Helper()
			client := newClient()
			request(client, "POST", "/login", strings.NewReader(url.Values{"email": {email}, "password": {password}}.Encode()), 303)
			return client
		}
		count := func(query string, args ...interface{}) int {
			t.Helper()
			var n int
			if err := db.QueryRow(query, args...).Scan(&n); err != nil {
				t.Fatal(err)
			}
			return n
		}
		exec := func(query string, args ...interface{}) int {
			t.Helper()
			result, err := db.Exec(query, args...)
			if err != nil {
				t.Fatal(err)
			}
			id, _ := result.LastInsertId()
			return int(id)
		}
		admin := login("admin@example.test", adminPassword)
		alex := login("alex@example.test", userPassword)
		anon := newClient()
		for _, path := range []string{"/admin", "/api/admin/users", "/api/admin/posts", "/api/admin/messages", "/api/admin/report", "/api/admin/report?format=csv"} {
			request(anon, "GET", path, nil, 401)
			request(alex, "GET", path, nil, 403)
		}
		for _, kind := range []string{"users", "posts", "messages"} {
			request(anon, "DELETE", "/api/admin/"+kind+"?id=3", nil, 401)
			request(alex, "DELETE", "/api/admin/"+kind+"?id=3", nil, 403)
		}
		request(admin, "GET", "/admin", nil, 200)
		request(admin, "GET", "/api/admin/users?access_role=invalid", nil, 400)
		request(admin, "GET", "/api/admin/users?q="+strings.Repeat("a", 121), nil, 400)
		request(admin, "GET", "/api/admin/report?from=2026-02-30", nil, 400)
		request(admin, "GET", "/api/admin/report?from=2026-12-15&to=2026-12-13", nil, 400)
		request(admin, "GET", "/api/admin/report?format=sql", nil, 400)
		request(admin, "POST", "/api/admin/report", nil, 405)
		request(admin, "DELETE", "/api/admin/users?id=-1", nil, 400)
		request(admin, "DELETE", "/api/admin/users?id=999999", nil, 404)
		request(admin, "DELETE", "/api/admin/users?id=1", nil, 409)
		protectedID := exec(`INSERT INTO users (login,password,name,sex,access_role)
			SELECT 'protected@example.test',password,'Protected Admin','Мужской','admin' FROM users WHERE id=1`)
		request(admin, "DELETE", "/api/admin/users?id="+strconvID(protectedID), nil, 409)
		var users []domain.AdminUser
		data := request(admin, "GET", "/api/admin/users?q="+url.QueryEscape("Борис"), nil, 200)
		if err := json.Unmarshal(data, &users); err != nil || len(users) != 1 || users[0].ID != 3 {
			t.Fatalf("user search failed: %s", data)
		}
		data = request(admin, "GET", "/api/admin/users?access_role=admin", nil, 200)
		if err := json.Unmarshal(data, &users); err != nil || len(users) != 2 {
			t.Fatalf("role filter failed: %s", data)
		}
		data = request(admin, "GET", "/api/admin/users?q="+url.QueryEscape("' OR 1=1 --"), nil, 200)
		if err := json.Unmarshal(data, &users); err != nil || len(users) != 0 {
			t.Fatal("search was not parameterized")
		}
		request(admin, "GET", "/api/admin/posts", nil, 200)
		request(admin, "GET", "/api/admin/messages", nil, 200)

		connect := func(client *http.Client, chatID int) *websocket.Conn {
			t.Helper()
			u, _ := url.Parse(server.URL)
			header := http.Header{"Origin": {server.URL}}
			for _, cookie := range client.Jar.Cookies(u) {
				header.Add("Cookie", cookie.String())
			}
			conn, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(server.URL, "http")+"/ws?chat_id="+strconvID(chatID), header)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { conn.Close() })
			return conn
		}
		boris := login("boris@example.test", userPassword)
		watch := connect(boris, 10)
		request(admin, "DELETE", "/api/admin/messages?id=202", nil, 204)
		watch.SetReadDeadline(time.Now().Add(5 * time.Second))
		var event struct {
			Event string `json:"event"`
			Data  struct {
				ID int `json:"id"`
			} `json:"data"`
		}
		if err := watch.ReadJSON(&event); err != nil || event.Event != "message_deleted" || event.Data.ID != 202 {
			t.Fatalf("moderation was not broadcast: %+v, %v", event, err)
		}
		watch.Close()
		if count("SELECT COUNT(*) FROM interactions WHERE message_id=202") != 0 {
			t.Fatal("deleted message kept interaction references")
		}
		if count("SELECT COUNT(*) FROM wall WHERE idwall=302") != 1 {
			t.Fatal("message deletion removed a separate post")
		}
		request(admin, "DELETE", "/api/admin/posts?id=302", nil, 204)
		request(admin, "DELETE", "/api/admin/posts?id=302", nil, 404)
		request(admin, "DELETE", "/api/admin/messages?id=202", nil, 404)

		var report domain.AdminReport
		data = request(admin, "GET", "/api/admin/report", nil, 200)
		if err := json.Unmarshal(data, &report); err != nil {
			t.Fatal(err)
		}
		if report.Totals.Users != count("SELECT COUNT(*) FROM users") || report.Totals.Messages != count("SELECT COUNT(*) FROM messeges") || report.Totals.Posts != count("SELECT COUNT(*) FROM wall") {
			t.Fatal("report totals do not match stored rows")
		}
		var messages, posts int
		for _, a := range report.Activity {
			messages += a.Messages
			posts += a.Posts
		}
		if messages != report.Totals.Messages || posts != report.Totals.Posts || len(report.Activity) != report.Totals.Users {
			t.Fatal("activity joins multiplied or lost rows")
		}
		exec("UPDATE users SET name='=SUM(1,2)',group_name='+test' WHERE id=3")
		exec("INSERT INTO messeges (text,from_id,chats_id,created_at) VALUES ('end of day',3,10,'2030-01-10 23:59:59'),('next day',3,10,'2030-01-11 00:00:00')")
		data = request(admin, "GET", "/api/admin/report?from=2030-01-10&to=2030-01-10", nil, 200)
		if err := json.Unmarshal(data, &report); err != nil || report.Totals.Messages != 1 || report.Totals.Posts != 0 || report.Totals.GroupChats != 0 || report.Totals.PersonalChats != 0 {
			t.Fatalf("last-day boundary is incorrect: %s", data)
		}
		data = request(admin, "GET", "/api/admin/report?from=2030-01-10&to=2030-01-10&format=csv", nil, 200)
		if !bytes.HasPrefix(data, []byte{0xef, 0xbb, 0xbf}) || !strings.Contains(string(data), "'=SUM(1,2)") || !strings.Contains(string(data), "'+test") {
			t.Fatal("CSV encoding or formula protection is missing")
		}
		data = request(admin, "GET", "/api/admin/report?from=1990-01-01&to=1990-01-01", nil, 200)
		if err := json.Unmarshal(data, &report); err != nil || report.Totals.Messages != 0 || report.Totals.Posts != 0 || len(report.Activity) == 0 {
			t.Fatal("empty period must retain users with zero activity")
		}

		keepGroup := exec("INSERT INTO chats (title,is_group,created_by) VALUES ('Preserved group',1,2)")
		exec("INSERT INTO users_has_chats (users_id,chats_id) VALUES (2,?),(3,?)", keepGroup, keepGroup)
		loneGroup := exec("INSERT INTO chats (title,is_group,created_by) VALUES ('Empty after deletion',1,2)")
		exec("INSERT INTO users_has_chats (users_id,chats_id) VALUES (2,?)", loneGroup)
		ownMessage := exec("INSERT INTO messeges (text,from_id,chats_id) VALUES ('Owner message',2,?)", keepGroup)
		peerMessage := exec("INSERT INTO messeges (text,from_id,chats_id) VALUES ('Peer message stays',3,?)", keepGroup)
		postID := exec("INSERT INTO wall (title,text,users_id) VALUES ('Owner post','Test deletion',2)")
		exec("INSERT INTO interactions (message_id,wall_id,friend_id) VALUES (?,?,101)", ownMessage, postID)
		userSocket := connect(alex, keepGroup)
		privateSocket := connect(boris, 10)
		snapshot := func() map[string]int {
			out := map[string]int{}
			for _, table := range []string{"users", "chats", "messeges", "wall", "friends", "users_has_chats", "interactions"} {
				out[table] = count("SELECT COUNT(*) FROM " + table)
			}
			return out
		}
		before := snapshot()
		exec("CREATE TABLE admin_delete_guard (user_id INT PRIMARY KEY, FOREIGN KEY (user_id) REFERENCES users(id))")
		exec("INSERT INTO admin_delete_guard (user_id) VALUES (2)")
		request(admin, "DELETE", "/api/admin/users?id=2", nil, 500)
		if !reflect.DeepEqual(before, snapshot()) || count("SELECT created_by FROM chats WHERE id=?", keepGroup) != 2 {
			t.Fatal("failed deletion did not roll back dependent changes")
		}
		exec("DROP TABLE admin_delete_guard")
		data = request(admin, "DELETE", "/api/admin/users?id=2", nil, 200)
		var deleted domain.DeletedAccount
		if err := json.Unmarshal(data, &deleted); err != nil || deleted.TransferredGroups < 1 {
			t.Fatalf("missing group transfer: %s", data)
		}
		if count("SELECT COUNT(*) FROM users WHERE id=2") != 0 || count("SELECT COUNT(*) FROM messeges WHERE from_id=2") != 0 || count("SELECT COUNT(*) FROM wall WHERE users_id=2") != 0 || count("SELECT COUNT(*) FROM friends WHERE users_id=2 OR friend_user_id=2") != 0 || count("SELECT COUNT(*) FROM users_has_chats WHERE users_id=2") != 0 || count("SELECT COUNT(*) FROM chats WHERE created_by=2") != 0 {
			t.Fatal("account deletion left dependent records")
		}
		if count("SELECT created_by FROM chats WHERE id=?", keepGroup) != 3 || count("SELECT COUNT(*) FROM messeges WHERE id=?", peerMessage) != 1 {
			t.Fatal("group or another member's message was lost")
		}
		if count("SELECT COUNT(*) FROM chats WHERE id IN (10,?)", loneGroup) != 0 || count("SELECT COUNT(*) FROM interactions WHERE message_id=?", ownMessage) != 0 {
			t.Fatal("private/empty chats or interaction references were retained")
		}
		for _, conn := range []*websocket.Conn{userSocket, privateSocket} {
			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			if _, _, err := conn.ReadMessage(); err == nil {
				t.Fatal("deleted account/chat kept an active socket")
			}
		}
		request(alex, "GET", "/api/profile", nil, 401)
		request(admin, "GET", "/api/admin/report", nil, 200)
	})
}

func strconvID(id int) string { return strconv.Itoa(id) }
