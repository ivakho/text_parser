# Парсер текста в JSON (Go + Groq)

Скрипт преобразует сырой текст (например, список покупок) в структурированный JSON.
70% кода написано с помощью AI.

## Возможности
- Читает текст из файла input.txt
- Отправляет текст в API Groq (с использованием OpenAI-совместимого клиента)
- Преобразует данные в JSON с полями:
  - name (название)
  - quantity (количество)
  - price (цена)
- Отсутствующие поля заменяются на "unknown"
- Сохраняет результат в файл output.json

Пример input.txt:
``` txt
milk 2
bread
eggs 12 price 3
chocolate 5
apples price 4
```

Пример output.json:
```json
[
  {
    "name": "milk",
    "quantity": "2",
    "price": "unknown"
  },
  {
    "name": "bread",
    "quantity": "unknown",
    "price": "unknown"
  },
  {
    "name": "eggs",
    "quantity": "12",
    "price": "3"
  },
  {
    "name": "chocolate",
    "quantity": "5",
    "price": "unknown"
  },
  {
    "name": "apples",
    "quantity": "unknown",
    "price": "4"
  }
]
```

## Запуск

1. Получите API ключ Groq
- Зарегистрируйтесь на [console.groq.com](https://console.groq.com)
- Создайте API ключ в разделе "API Keys"
- Скопируйте ключ (начинается с `gsk_...`)

2. Создайте файл `.env`

Добавьте в него строчку: "OPENAI_API_KEY=ваш_api_ключ"

Вместо "ваш_api_ключ" вставьте ключ, который вы получили от API Groq (начинается с `gsk_...`)

Пример:
```env
OPENAI_API_KEY=gsk_...
```

Для удобства, создан файл .env.example. Удалите ".example" и вставьте ключ туда.

3. Установите зависимости

```bash
go mod tidy
```

4. Запустите проект

```bash
go run cmd/main.go
```