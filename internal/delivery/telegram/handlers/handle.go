package handlers

import (
	"context"
	"errors"
	"fmt"
	"monitor-bot/internal/application/dto"

	"monitor-bot/internal/domain"
	"strconv"
	"strings"
)

func plain(s string) dto.Message { return dto.Message{Text: s} }
func menu() dto.Message {
	return dto.Message{Text: "Мониторинг\n/auth КОД — привязать Telegram\n/me — профиль\n/status — доступность\n/logs и /errors — журнал и ошибки\n/trace ID — стек вызовов\n/stats — за сутки\n/users — администраторы\n/reset_password — восстановление пароля\n/help — меню", Buttons: []dto.Button{{Label: "Статус", Action: "/status"}, {Label: "Ошибки", Action: "/errors"}, {Label: "Статистика", Action: "/stats"}}}
}
func reason(err error) dto.Message {
	switch {
	case errors.Is(err, domain.ErrAccess):
		return plain("Нет доступа. Проверьте привязку через /auth и права аккаунта.")
	case errors.Is(err, domain.ErrNotFound):
		return plain("Запись не найдена.")
	case errors.Is(err, domain.ErrInput):
		return plain("Проверьте параметры или запросите новый код.")
	case errors.Is(err, domain.ErrBusy):
		return plain("Слишком много запросов. Повторите позже.")
	default:
		return plain("Сервис временно недоступен.")
	}
}
func (c Commands) Handle(ctx context.Context, u dto.Update) dto.Message {
	fields := strings.Fields(u.Text)
	if len(fields) == 0 {
		return menu()
	}
	cmd, _, _ := strings.Cut(fields[0], "@")
	id := u.ChatID
	arg := ""
	if len(fields) > 1 {
		arg = fields[1]
	}
	num, _ := strconv.ParseInt(arg, 10, 64)
	page := 1
	if num > 0 && num <= 100000 {
		page = int(num)
	}
	switch cmd {
	case "/start", "/help":
		if cmd != "/start" || arg == "" {
			return menu()
		}
		fallthrough
	case "/auth":
		if len(arg) != 32 {
			return plain("Получите одноразовый код через POST /api/v1/telegram/link. Отправьте /auth КОД в этом чате.")
		}
		user, err := c.LinkAccount.Execute(ctx, id, arg)
		if err != nil {
			return reason(err)
		}
		return plain("Привязан аккаунт " + user.Email)
	case "/me":
		user, err := c.ViewProfile.Execute(ctx, id)
		if err != nil {
			return reason(err)
		}
		return plain(fmt.Sprintf("%s\n%s · %s", user.Email, user.Role, user.Status))
	case "/status":
		status, err := c.ServiceStatus.Execute(ctx, id)
		if err != nil {
			return reason(err)
		}
		return plain("Статус сервиса — " + status)
	case "/reset_password":
		if _, err := c.ViewProfile.Execute(ctx, id); err != nil {
			return reason(err)
		}
		return dto.Message{Text: "Запросить код для смены своего пароля? Не вводите пароль в Telegram.", Buttons: []dto.Button{{Label: "Получить код", Action: "/confirm_reset"}, {Label: "Отмена", Action: "/help"}}}
	case "/confirm_reset":
		if u.CallbackID == "" {
			return plain("Начните с /reset_password.")
		}
		code, err := c.RequestReset.Execute(ctx, id, u.CallbackID != "")
		if err != nil {
			return reason(err)
		}
		return plain("Одноразовый код на 5 минут\n" + code + "\nПередайте его вместе с новым паролем через POST /api/v1/auth/reset. Не пересылайте код.")
	case "/users":
		users, err := c.ListAccounts.Execute(ctx, id, page)
		if err != nil {
			return reason(err)
		}
		msg := plain("Управление аккаунтами")
		for _, user := range users {
			msg.Text += fmt.Sprintf("\n#%d %s · %s · %s", user.ID, user.Email, user.Role, user.Status)
			if user.Role == "ADMIN" {
				action, label := "/activate", "Активировать"
				if user.Status == "ACTIVE" {
					action, label = "/block", "Заблокировать"
				}
				msg.Buttons = append(msg.Buttons, dto.Button{Label: fmt.Sprintf("%s #%d", label, user.ID), Action: fmt.Sprintf("%s %d", action, user.ID)})
			}
		}
		if len(users) == 10 {
			msg.Buttons = append(msg.Buttons, next(cmd, page))
		}
		return msg
	case "/block", "/activate":
		if num <= 0 {
			return reason(domain.ErrInput)
		}
		user, err := c.ChangeStatus.Execute(ctx, id, num, cmd == "/block")
		if err != nil {
			return reason(err)
		}
		return plain(user.Email + " · " + user.Status)
	case "/logs", "/errors":
		items, err := c.ListLogs.Execute(ctx, id, cmd == "/errors", page)
		if err != nil {
			return reason(err)
		}
		if len(items) == 0 {
			return plain("Записей нет.")
		}
		msg := plain(fmt.Sprintf("Журнал · страница %d", page))
		for _, l := range items {
			msg.Text += fmt.Sprintf("\n\n#%d %s · %s\n%s × %d\n%s", l.ID, l.Source, l.Level, l.Code, l.Count, l.Last)
			msg.Buttons = append(msg.Buttons, dto.Button{Label: fmt.Sprintf("Стек #%d", l.ID), Action: fmt.Sprintf("/trace %d", l.ID)})
		}
		if len(items) == 10 {
			msg.Buttons = append(msg.Buttons, next(cmd, page))
		}
		return msg
	case "/trace":
		if num <= 0 {
			return plain("Пример команды — /trace 12")
		}
		l, err := c.LogDetails.Execute(ctx, id, num)
		if err != nil {
			return reason(err)
		}
		msg := plain(fmt.Sprintf("#%d %s · %s", l.ID, l.Level, l.Code))
		for _, f := range l.Trace {
			msg.Text += fmt.Sprintf("\n%s:%d %s", f.File, f.Line, f.Function)
		}
		if len(l.Trace) == 0 {
			msg.Text += "\nСтек отсутствует."
		}
		return msg
	case "/stats":
		s, err := c.ShowStatistics.Execute(ctx, id)
		if err != nil {
			return reason(err)
		}
		lines := []string{fmt.Sprintf("За последние 24 часа\nВсего событий — %d", s.Total)}
		for _, k := range []string{"DEBUG", "INFO", "NOTICE", "WARNING", "ERROR", "CRITICAL", "ALERT", "EMERGENCY"} {
			lines = append(lines, fmt.Sprintf("%s — %d", k, s.Levels[k]))
		}
		return plain(strings.Join(lines, "\n") + fmt.Sprintf("\nУникальных ошибок — %d\nСлучаев недоступности — %d", s.Unique, s.Outages))
	default:
		return menu()
	}
}
func next(command string, page int) dto.Button {
	return dto.Button{Label: "Дальше →", Action: fmt.Sprintf("%s %d", command, page+1)}
}
