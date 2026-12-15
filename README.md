# Мессенджер — лабораторная работа №5

Go + Vue 3 + MySQL. Сохранены профили, стена, дружба, личные и групповые чаты, WebSocket и вложения. Добавлены серверные роли, административная панель, статистика, CSV/печать и оконная оболочка Electron.

## Запуск в Windows

Из каталога `cursach`:

```powershell
.\start.bat
```

Откроется `http://127.0.0.1:8025/login`. Нужны Go 1.25+ и MySQL Server 8.0. Путь MySQL по умолчанию: `C:\Program Files\MySQL\MySQL Server 8.0`. Другой путь можно передать как `-MySQLHome '...'`.

Запуск в окне Electron:

```powershell
.\start.bat -Desktop
```

Для Electron нужна [собранная оконная версия](desktop/README.md). Go и MySQL запускаются тем же скриптом.

## Вход и база данных

| Логин | Права | Пароль в локальном `.env.lab` |
|---|---|---|
| `admin@example.test` | Администратор | `LAB_ADMIN_PASSWORD` |
| `alex@example.test` | Пользователь | `LAB_USER_PASSWORD` |
| `boris@example.test` | Пользователь | `LAB_USER_PASSWORD` |
| `vera@example.test` | Пользователь | `LAB_USER_PASSWORD` |

Админка доступна по `/admin` и через меню администратора. Обычный пользователь получает `403` при прямом обращении к ней или её API.

Учебная БД — `messanger_lab4_part2` на **127.0.0.1:3308**. Для SQL-клиента: пользователь `messenger_lab`, пароль — `DB_PASSWORD` из `.env.lab`. Это настоящий отдельный MySQL-сервер; новые данные сохраняются в его таблицах. Старый сервер на 3306 и `db/Dump.sql` не используются.

Повторный запуск сохраняет данные и пароли. Остановка:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\Stop-Lab.ps1
```

## Проверки и материалы

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\Test-Lab.ps1
```

Проверки используют новую отдельную тестовую БД, не данные приложения.

- [Подробности реализации и подключения](readme/Lab5.md)
- [Контрольный пример под двумя ролями](readme/Demo.md)
- [Логическая атрибутивная модель](db/lab4/logical-model.svg), [исходник Mermaid](db/lab4/logical-model.mmd)
- [Учебная схема](db/lab4/01_schema.sql) и [вымышленные исходные данные](db/lab4/02_demo.sql)
- [Electron и сборка `.exe`](desktop/README.md)

Отчёт №5 оформляется после демонстрации. Выбор Go/Electron нужно согласовать с преподавателем.
