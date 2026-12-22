# ЛР №10: комплект перевірок

## Межі тестування

Перевірки виконуються локально. Реальні Telegram Bot API та `ipwho.is` не використовуються: HTTP-відповіді підміняються контрольованим транспортом у пам'яті. Це дає змогу перевіряти формат запитів, відповіді, помилки та кінцевий стан без токена або зовнішньої мережі.

## Матриця вимог

| ID | Вимога | Сценарій і доказ | Рівень |
|---|---|---|---|
| FR-01 | `/start` надає інструкцію | `TestProcessUpdatesOnceE2E` | E2E |
| FR-02 | `/history` ізольована за User ID | `TestResponseUsesCacheAndKeepsHistoryPerUser` | Unit |
| FR-03 | Коректні IPv4 та IPv6 приймаються | `TestClassify` | Unit |
| FR-04 | Некоректний текст відхиляється | `TestResponseRejectsInvalidAndPrivateAddressesWithoutLookup` | Unit |
| SEC-01 | Приватні й loopback IP не передаються назовні | `TestResponseRejectsInvalidAndPrivateAddressesWithoutLookup`, `TestClassify` | Unit |
| REL-01 | HTTP-відмова, некоректний JSON і помилка API контрольовано обробляються | `TestLookupHandlesHTTPAndJSONFailures` | Integration |
| REL-02 | Тайм-аут скасовує API-запит | `TestLookupRespectsContextTimeout` | Integration |
| REL-03 | Telegram-клієнт формує правильні запити та обробляє API-відмову | `TestGetUpdatesAndSendMessage`, `TestTelegramClientRejectsAPIError` | Integration |
| DATA-01 | Відсутні поля показуються як «Недоступно» | `TestResponseDisplaysUnavailableFieldsAndHandlesLookupError` | Unit |
| PERF-01 | 120 локальних операцій при concurrency=10 мають p95 не більш як 1 с та 0 помилок | `scripts/test-load-three.ps1` | Load |
| CON-01 | Кеш та історія безпечні за одночасного доступу | `TestMemoryConcurrentAccess`; за підтримки середовища — `scripts/test-race.ps1` | Unit / Race |

## Набори запуску

| Команда | Результат |
|---|---|
| `./scripts/test-unit.ps1` | `results/unit.jsonl` |
| `./scripts/test-integration.ps1` | `results/integration.jsonl` |
| `./scripts/test-e2e.ps1` | `results/e2e.jsonl` |
| `./scripts/test-all.ps1` | `results/test-all.txt`, `coverage.out`, `coverage.txt`, `vet.txt` |
| `./scripts/test-load-three.ps1` | `results/load-run-1.json` - `load-run-3.json` |
| `./scripts/demonstrate-controlled-defect.ps1` | `results/controlled-defect.txt` |

## Контрольований дефект

Скрипт `demonstrate-controlled-defect.ps1` тимчасово прибирає перевірку `IsLoopback()` у `internal/iputil/ip.go`. Через це `127.0.0.1` помилково вважається публічною адресою, а `TestClassify` має завершитися помилкою. У блоці `finally` оригінальний файл одразу відновлюється, після чого тест повторно проходить. У фінальному коді дефекту не залишається.

## Відоме обмеження

У поточному середовищі `go test -race` може вимагати ввімкненого CGO та C-компілятора. Якщо середовище цього не підтримує, це потрібно зазначити у звіті як обмеження, а не як успішну перевірку. Функціональний тест одночасного доступу все одно запускається у звичайному наборі.
