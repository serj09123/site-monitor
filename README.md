# 📡 Site Monitor

![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue)
![License](https://img.shields.io/badge/license-MIT-green)
![Status](https://img.shields.io/badge/status-active-success)

Лёгкий сервис на **Go** для мониторинга доступности сайтов с логированием и уведомлениями в **Telegram**.

---

## 🚀 Возможности
- 🔍 Периодическая проверка списка URL
- ⏱ Измерение времени отклика
- 📝 Логирование успешных и неудачных запросов
- 📬 Уведомления о сбоях в Telegram
- ⚡ Параллельная обработка запросов

---

## 📦 Установка
1. Клонируйте репозиторий:
   ```bash
   git clone https://github.com/ВАШ_НИК/site-monitor.git
   cd site-monitor
2. Установка зависимостей:
    ```bash
    go mod tidy
---

##  Запуск
    ```bash
    go build -o monitor
./monitor
---

##⚙️ Конфигурация
Создайте файл .env в корне проекта со следующими параметрами:
URLS=https://example.com,https://google.com
INTERVAL=60
TELEGRAM_TOKEN=ваш_токен
TELEGRAM_CHAT_ID=ваш_chat_id
-URLS — сайты для мониторинга, через запятую

-INTERVAL — интервал между проверками (в секундах)

-TELEGRAM_TOKEN — токен вашего бота

-TELEGRAM_CHAT_ID — ID чата или пользователя

---


## 📜 Лицензия
Проект распространяется по лицензии MIT. 
Вы можете использовать, копировать и модифицировать код без ограничений.

---

📍 **Что сделать дальше**  
1. В корне проекта (где лежит `main.go` и `go.mod`) создай файл `README.md`.  
2. Вставь туда этот текст.  
3. Закоммить и отправь в GitHub:
   ```bash
   git add README.md
   git commit -m "Add README file"
   git push
