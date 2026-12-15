package domain

import "errors"

var ErrProtectedAccount = errors.New("учётную запись администратора удалять нельзя")

type AdminUser struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Login      string `json:"login"`
	Group      string `json:"group"`
	Role       string `json:"role"`
	AccessRole string `json:"access_role"`
	Messages   int    `json:"messages"`
	Posts      int    `json:"posts"`
}

type AdminPost struct {
	ID        int    `json:"id"`
	UserID    int    `json:"user_id"`
	Author    string `json:"author"`
	Title     string `json:"title"`
	Text      string `json:"text"`
	CreatedAt string `json:"created_at"`
}

type AdminMessage struct {
	ID             int    `json:"id"`
	ChatID         int    `json:"chat_id"`
	Author         string `json:"author"`
	ChatTitle      string `json:"chat_title"`
	Text           string `json:"text"`
	AttachmentName string `json:"attachment_name"`
	CreatedAt      string `json:"created_at"`
}

type ReportPeriod struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Start string `json:"-"`
	Until string `json:"-"`
}

type AdminTotals struct {
	Users         int `json:"users"`
	Messages      int `json:"messages"`
	PersonalChats int `json:"personal_chats"`
	GroupChats    int `json:"group_chats"`
	Posts         int `json:"posts"`
}

type UserActivity struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Login    string `json:"login"`
	Group    string `json:"group"`
	Messages int    `json:"messages"`
	Posts    int    `json:"posts"`
}

type AdminReport struct {
	Period   ReportPeriod   `json:"period"`
	Totals   AdminTotals    `json:"totals"`
	Activity []UserActivity `json:"activity"`
}

type DeletedAccount struct {
	DeletedChats      []int `json:"deleted_chats"`
	TransferredGroups int   `json:"transferred_groups"`
}
