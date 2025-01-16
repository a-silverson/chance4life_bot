# docker/Dockerfile

# Базовый образ на основе Python 3.9
FROM python:3.9-slim

# Устанавливаем рабочую директорию внутри контейнера
WORKDIR /app

# Копируем requirements.txt в контейнер
COPY requirements.txt .

# Устанавливаем зависимости
RUN pip install --no-cache-dir -r requirements.txt
RUN apt-get update && apt-get install -y python3-tk

# Копируем остальные файлы проекта в контейнер
COPY . .

# Указываем переменные окружения
ENV PYTHONUNBUFFERED=1

# Запускаем бота при старте контейнера
CMD ["python", "bot.py"]
