package transport

import (
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"errors"
	"log"
	"messenger_v2/internal/domain"
	"messenger_v2/internal/service"
	"messenger_v2/internal/transport/websocket"
	"messenger_v2/pkg/auth"
	"net/http"
	"strconv"
	"strings"
)

type AdminHandler struct {
	service *service.AdminService
	hub     *websocket.Hub
}

func NewAdminHandler(s *service.AdminService, hub *websocket.Hub) *AdminHandler {
	return &AdminHandler{service: s, hub: hub}
}

func (h *AdminHandler) Users(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		search, ok := adminSearch(w, r)
		if !ok {
			return
		}
		role := r.URL.Query().Get("access_role")
		if role != "" && role != "user" && role != "admin" {
			http.Error(w, "Неизвестная роль", 400)
			return
		}
		users, err := h.service.Users(search, role)
		if err != nil {
			adminError(w, err)
			return
		}
		adminJSON(w, users)
	case http.MethodDelete:
		id, ok := adminID(w, r)
		if !ok {
			return
		}
		caller, _ := auth.GetUserId(r)
		result, err := h.service.DeleteUser(id, caller)
		if err != nil {
			adminError(w, err)
			return
		}
		h.hub.CloseUser(id)
		for _, chatID := range result.DeletedChats {
			h.hub.CloseChat(chatID)
		}
		adminJSON(w, result)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AdminHandler) Posts(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		search, ok := adminSearch(w, r)
		if !ok {
			return
		}
		posts, err := h.service.Posts(search)
		if err != nil {
			adminError(w, err)
			return
		}
		adminJSON(w, posts)
	case http.MethodDelete:
		id, ok := adminID(w, r)
		if !ok {
			return
		}
		if err := h.service.DeletePost(id); err != nil {
			adminError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AdminHandler) Messages(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		search, ok := adminSearch(w, r)
		if !ok {
			return
		}
		messages, err := h.service.Messages(search)
		if err != nil {
			adminError(w, err)
			return
		}
		adminJSON(w, messages)
	case http.MethodDelete:
		id, ok := adminID(w, r)
		if !ok {
			return
		}
		chatID, err := h.service.DeleteMessage(id)
		if err != nil {
			adminError(w, err)
			return
		}
		h.hub.SendToChat(chatID, map[string]interface{}{"event": "message_deleted", "data": map[string]int{"id": id}}, 0)
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (h *AdminHandler) Report(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", 405)
		return
	}
	period, err := service.ParseReportPeriod(r.URL.Query().Get("from"), r.URL.Query().Get("to"))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	format := r.URL.Query().Get("format")
	if format != "" && format != "csv" {
		http.Error(w, "Неизвестный формат отчёта", 400)
		return
	}
	report, err := h.service.Report(period)
	if err != nil {
		adminError(w, err)
		return
	}
	if format == "csv" {
		writeActivityCSV(w, report)
		return
	}
	adminJSON(w, report)
}

func adminID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Некорректный ID", 400)
		return 0, false
	}
	return id, true
}

func adminSearch(w http.ResponseWriter, r *http.Request) (string, bool) {
	search := r.URL.Query().Get("q")
	if err := service.ValidateAdminSearch(search); err != nil {
		http.Error(w, err.Error(), 400)
		return "", false
	}
	return search, true
}

func adminJSON(w http.ResponseWriter, value interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(value)
}

func adminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		http.Error(w, "Запись не найдена", 404)
	case errors.Is(err, domain.ErrProtectedAccount):
		http.Error(w, err.Error(), 409)
	default:
		log.Printf("Admin operation failed: %v", err)
		http.Error(w, "Не удалось выполнить операцию. Обновите данные и повторите попытку.", 500)
	}
}

// Prevent user-provided text from becoming an Excel formula in the CSV export.
func csvText(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}

func writeActivityCSV(w http.ResponseWriter, report *domain.AdminReport) {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="messenger-activity.csv"`)
	w.Write([]byte{0xef, 0xbb, 0xbf})
	writer := csv.NewWriter(w)
	writer.Comma = ';'
	writer.Write([]string{"Отчёт об активности пользователей"})
	writer.Write([]string{"Период с", report.Period.From, "по", report.Period.To})
	writer.Write([]string{"Пользователей сейчас", strconv.Itoa(report.Totals.Users)})
	writer.Write([]string{"Сообщений за период", strconv.Itoa(report.Totals.Messages)})
	writer.Write([]string{"Записей стены за период", strconv.Itoa(report.Totals.Posts)})
	writer.Write([]string{"Создано личных чатов", strconv.Itoa(report.Totals.PersonalChats)})
	writer.Write([]string{"Создано групповых чатов", strconv.Itoa(report.Totals.GroupChats)})
	writer.Write([]string{})
	writer.Write([]string{"ID", "Имя", "Логин", "Группа", "Сообщения", "Записи стены", "Всего публикаций"})
	for _, a := range report.Activity {
		writer.Write([]string{strconv.Itoa(a.ID), csvText(a.Name), csvText(a.Login), csvText(a.Group), strconv.Itoa(a.Messages), strconv.Itoa(a.Posts), strconv.Itoa(a.Messages + a.Posts)})
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		log.Printf("CSV response failed: %v", err)
	}
}
