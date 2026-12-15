package main

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"messenger_v2/internal/database"
	"messenger_v2/internal/repository"
	"messenger_v2/pkg/auth"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// Run only against a new, explicitly named test database. No DROP/TRUNCATE is used.
func TestLabIntegration(t *testing.T) {
	name := os.Getenv("LAB_TEST_DB_NAME")
	if name == "" {
		t.Skip("set LAB_TEST_DB_NAME=messanger_lab5_test_<suffix> for the MySQL integration test")
	}
	if !strings.HasPrefix(name, "messanger_lab5_test_") {
		t.Fatal("integration test requires a separate messanger_lab5_test_* database")
	}
	t.Chdir("../..")
	t.Setenv("DB_NAME", name)
	t.Setenv("SESSION_KEY", rand.Text()+rand.Text())
	t.Setenv("UPLOAD_DIR", t.TempDir())
	db, err := database.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var tableCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE()").Scan(&tableCount); err != nil || tableCount != 0 {
		t.Fatal("test database must be empty")
	}
	schema, err := os.ReadFile("db/lab4/01_schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range strings.Split(string(schema), ";") {
		if strings.TrimSpace(statement) != "" {
			if _, err := db.Exec(statement); err != nil {
				t.Fatal(err)
			}
		}
	}
	seed, err := os.ReadFile("db/lab4/02_demo.sql")
	if err != nil {
		t.Fatal(err)
	}
	adminPassword, userPassword := rand.Text(), rand.Text()
	if err := database.SeedDemo(db, string(seed), adminPassword, userPassword); err != nil {
		t.Fatal(err)
	}
	if err := database.SeedDemo(db, string(seed), adminPassword, userPassword); !errors.Is(err, database.ErrNotEmpty) {
		t.Fatal("re-seeding must refuse to overwrite existing data")
	}
	if err := database.CheckSchema(db); err != nil {
		t.Fatal(err)
	}
	if err := auth.InitStore(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(newHandler(db))
	defer server.Close()
	newClient := func() *http.Client {
		jar, _ := cookiejar.New(nil)
		return &http.Client{Jar: jar, Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	}
	request := func(client *http.Client, method, path, contentType string, body io.Reader, want int) []byte {
		t.Helper()
		r, err := http.NewRequest(method, server.URL+path, body)
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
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
		form := url.Values{"email": {email}, "password": {password}}
		request(client, "POST", "/login", "application/x-www-form-urlencoded", strings.NewReader(form.Encode()), 303)
		return client
	}
	anon := newClient()
	request(anon, "GET", "/api/profile", "", nil, 401)
	request(anon, "GET", "/ws?chat_id=10&user_id=2", "", nil, 401)
	request(anon, "POST", "/login", "application/x-www-form-urlencoded", strings.NewReader("email=alex%40example.test&password=incorrect"), 401)
	alex := login("alex@example.test", userPassword)
	boris := login("boris@example.test", userPassword)
	vera := login("vera@example.test", userPassword)
	admin := login("admin@example.test", adminPassword)
	// The two simultaneous paths used by a new dialog must return the same chat.
	type chatResult struct {
		id  int
		err error
	}
	results := make(chan chatResult, 2)
	for _, pair := range [][2]int{{1, 3}, {3, 1}} {
		go func(first, second int) {
			id, err := repository.NewMessageRepo(db).GetOrCreateChat(first, second)
			results <- chatResult{id, err}
		}(pair[0], pair[1])
	}
	firstChat, secondChat := <-results, <-results
	if firstChat.err != nil || secondChat.err != nil || firstChat.id != secondChat.id {
		t.Fatalf("concurrent dialog creation failed: %+v, %+v", firstChat, secondChat)
	}
	profile := request(admin, "GET", "/api/profile", "", nil, 200)
	if !bytes.Contains(profile, []byte(`"access_role":"admin"`)) || bytes.Contains(profile, []byte(`"password"`)) {
		t.Fatalf("unexpected profile: %s", profile)
	}

	// Client-supplied account ID and role must never change another account or grant rights.
	request(alex, "PUT", "/api/profile", "application/json", strings.NewReader(`{"id":3,"name":"Alex Updated","about":"test","group":"DEMO","access_role":"admin"}`), 200)
	var otherName, role string
	if err := db.QueryRow("SELECT name FROM users WHERE id=3").Scan(&otherName); err != nil || otherName == "Alex Updated" {
		t.Fatal("another profile was changed")
	}
	if err := db.QueryRow("SELECT access_role FROM users WHERE id=2").Scan(&role); err != nil || role != "user" {
		t.Fatal("profile update changed access rights")
	}
	var friends []struct {
		ID int `json:"id"`
	}
	data := request(alex, "GET", "/api/friend", "", nil, 200)
	if err := json.Unmarshal(data, &friends); err != nil || len(friends) != 1 || friends[0].ID != 3 {
		t.Fatalf("friend_user_id is not used correctly: %s", data)
	}
	request(vera, "PUT", "/api/friend?friendID=1", "", nil, 409)
	request(alex, "PUT", "/api/friend?friendID=1", "", nil, 200)
	request(alex, "POST", "/api/friend?id=2", "", nil, 409)
	request(alex, "POST", "/api/friend?id=3", "", nil, 409)
	request(alex, "POST", "/api/friend?id=4", "", nil, 201)
	data = request(vera, "GET", "/api/incomingrequest", "", nil, 200)
	if err := json.Unmarshal(data, &friends); err != nil || len(friends) != 1 || friends[0].ID != 2 {
		t.Fatalf("wrong incoming request: %s", data)
	}
	request(alex, "GET", "/api/outgoingrequest", "", nil, 200)
	request(alex, "DELETE", "/api/outgoingrequest?id=4", "", nil, 204)
	request(alex, "PUT", "/api/post?id=302", "application/json", strings.NewReader(`{"title":"foreign","text":"foreign"}`), 403)
	request(alex, "DELETE", "/api/post?id=302", "", nil, 403)
	request(alex, "PUT", "/api/post?id=301", "application/json", strings.NewReader(`{"title":"Updated","text":"Own post"}`), 204)
	request(alex, "PUT", "/api/post?id=301", "application/json", strings.NewReader(`null`), 400)
	request(alex, "GET", "/api/post", "", nil, 200)
	request(alex, "DELETE", "/api/post?id=301", "", nil, 204)
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM interactions WHERE wall_id=301").Scan(&count); err != nil || count != 0 {
		t.Fatal("interaction references were not removed with the deleted post")
	}

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")
	headers := func(client *http.Client) http.Header {
		u, _ := url.Parse(server.URL)
		h := http.Header{"Origin": {server.URL}}
		for _, cookie := range client.Jar.Cookies(u) {
			h.Add("Cookie", cookie.String())
		}
		return h
	}
	if conn, res, err := websocket.DefaultDialer.Dial(wsURL+"/ws?chat_id=10&user_id=2", headers(vera)); err == nil {
		conn.Close()
		t.Fatal("non-member connected to a chat")
	} else if res == nil || res.StatusCode != 403 {
		t.Fatalf("expected forbidden WebSocket, got %v", err)
	}
	badOrigin := headers(alex)
	badOrigin.Set("Origin", "http://other.example.test")
	if conn, _, err := websocket.DefaultDialer.Dial(wsURL+"/ws?chat_id=10", badOrigin); err == nil {
		conn.Close()
		t.Fatal("cross-origin WebSocket was allowed")
	}
	conn, _, err := websocket.DefaultDialer.Dial(wsURL+"/ws?chat_id=10&user_id=3", headers(alex))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	type event struct {
		Event   string `json:"event"`
		Message struct {
			ID     int `json:"id"`
			FromID int `json:"from_id"`
		} `json:"message"`
	}
	readEvent := func(want string) event {
		t.Helper()
		conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		var e event
		if err := conn.ReadJSON(&e); err != nil || e.Event != want {
			t.Fatalf("expected WebSocket event %s, got %+v, error %v", want, e, err)
		}
		return e
	}
	if err := conn.WriteJSON(map[string]interface{}{"text": "new message"}); err != nil {
		t.Fatal(err)
	}
	e := readEvent("new_message")
	if e.Message.FromID != 2 {
		t.Fatal("WebSocket trusted the user_id query parameter")
	}
	messageID := e.Message.ID
	if err := conn.WriteJSON(map[string]interface{}{"event": "edit_message", "id": 202, "text": "forbidden"}); err != nil {
		t.Fatal(err)
	}
	if err := conn.WriteJSON(map[string]interface{}{"event": "edit_message", "id": messageID, "text": "edited"}); err != nil {
		t.Fatal(err)
	}
	readEvent("message_updated")
	var text string
	if err := db.QueryRow("SELECT text FROM messeges WHERE id=202").Scan(&text); err != nil || text == "forbidden" {
		t.Fatal("another user's message was edited")
	}
	if err := conn.WriteJSON(map[string]interface{}{"event": "delete_message", "id": messageID}); err != nil {
		t.Fatal(err)
	}
	readEvent("message_deleted")
	request(alex, "GET", "/api/messages?chat_id=10", "", nil, 200)
	request(vera, "GET", "/api/messages?chat_id=10", "", nil, 403)

	// Attachment metadata must survive saving and reloading the chat history.
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	writer.WriteField("chat_id", "10")
	part, _ := writer.CreateFormFile("file", "demo.pdf")
	part.Write([]byte("%PDF-1.4\nDemo file\n%%EOF"))
	writer.Close()
	request(alex, "POST", "/api/messages/file", writer.FormDataContentType(), &form, 201)
	readEvent("new_message")
	data = request(alex, "GET", "/api/messages?chat_id=10", "", nil, 200)
	if !bytes.Contains(data, []byte(`"attachment_name":"demo.pdf"`)) {
		t.Fatal("attachment metadata was lost")
	}
	request(alex, "POST", "/api/groups", "application/json", strings.NewReader(`{"title":"New group","user_ids":[3]}`), 200)
	request(boris, "PATCH", "/api/groups?chat_id=11", "application/json", strings.NewReader(`{"title":"Forbidden"}`), 403)
	request(alex, "PATCH", "/api/groups?chat_id=11", "application/json", strings.NewReader(`{"title":"Updated group"}`), 204)
	memberConn, _, err := websocket.DefaultDialer.Dial(wsURL+"/ws?chat_id=11", headers(boris))
	if err != nil {
		t.Fatal(err)
	}
	defer memberConn.Close()
	request(alex, "DELETE", "/api/groups?chat_id=11&user_id=3", "", nil, 204)
	memberConn.WriteJSON(map[string]string{"text": "must be rejected"})
	memberConn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, _, err := memberConn.ReadMessage(); err == nil {
		t.Fatal("removed member kept WebSocket access")
	}
	request(boris, "GET", "/api/messages?chat_id=11", "", nil, 403)
	request(alex, "GET", "/exit", "", nil, 303)
	request(alex, "GET", "/api/profile", "", nil, 401)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, _, err := conn.ReadMessage(); err == nil {
		t.Fatal("logout kept WebSocket connected")
	}
	if _, err := db.Exec("DELETE FROM users WHERE id=4"); err != nil {
		t.Fatal(err)
	}
	request(vera, "GET", "/api/profile", "", nil, 401)

	// Registration works with the new schema and cannot choose an admin role.
	reg := url.Values{"email": {"new@example.test"}, "password": {rand.Text()}, "name": {"New User"}, "sex": {"Мужской"}, "group": {"DEMO"}, "access_role": {"admin"}}
	request(anon, "POST", "/registration", "application/x-www-form-urlencoded", strings.NewReader(reg.Encode()), 303)
	if err := db.QueryRow("SELECT access_role FROM users WHERE login='new@example.test'").Scan(&role); err != nil || role != "user" {
		t.Fatal("registration granted administrator access")
	}
	if err := db.QueryRow("SELECT password FROM users WHERE login='new@example.test'").Scan(&text); err != nil || text == reg.Get("password") {
		t.Fatal("registration did not hash the password")
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema=DATABASE()").Scan(&tableCount); err != nil || tableCount != 7 {
		t.Fatal("expected seven lab tables")
	}
	var deleted int
	err = db.QueryRow("SELECT id FROM messeges WHERE id = ?", messageID).Scan(&deleted)
	if !errors.Is(err, sql.ErrNoRows) {
		t.Fatal("deleted message is still present")
	}
	testAdministration(t, db, adminPassword, userPassword)
}
