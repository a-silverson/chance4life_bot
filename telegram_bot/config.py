# config.py

import os

# Токен вашего Telegram бота (замените на ваш токен)
TELEGRAM_BOT_TOKEN = os.getenv('TELEGRAM_BOT_TOKEN')
# TELEGRAM_BOT_TOKEN ="567293979:AAFLb0nNx9dZti48qAJ-Oqxi08RqXL-sGZA"

SUPPORT_CHAT_ID = -1002367322884

# Настройки базы данных (используем SQLite для локального запуска)
# DATABASE_URL = 'sqlite:///data/database.db'
DATABASE_URL = 'postgresql://77.105.185.201:5432/legacy?user=andy&password=12345678&connect_timeout=10'

WELCOME_BONUS = 75
COMMISSION = 10
