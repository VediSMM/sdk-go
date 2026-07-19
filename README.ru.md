# VediSMM Go SDK

Официальный Go-клиент на стандартной библиотеке для всех 83 операций пользовательского API VediSMM v1. Административного API в модуле нет.

[English](README.md) · [Документация API](https://vedismm.ru/docs/api) · [Политика безопасности](SECURITY.md)

## Требования

- Go 1.22–1.25

## Установка

```bash
go get github.com/VediSMM/sdk-go@v0.1.0
```

## Быстрый старт

```go
sdk, err := vedismm.New(vedismm.WithAccessToken(os.Getenv("VEDISMM_TOKEN")))
if err != nil {
	panic(err)
}
response, err := sdk.Profile.GetMe(context.Background(), vedismm.CallOptions{})
if err != nil {
	panic(err)
}
fmt.Printf("%v\n", response.Data)
```

Фасад предоставляет сервисы `System`, `Auth`, `Profile`, `Sessions`, `Audit`, `PersonalTokens`, `Preferences`, `Networks`, `Connections`, `Accounts`, `Groups`, `Media`, `Posts`, `Jobs`, `Calendar`, `Analytics` и `Webhooks`.

## Безопасные настройки по умолчанию

- Credential остаётся в памяти, не попадает в `String()` и маскируется в ошибках.
- SDK клонирует переданный `http.Client` и всегда отклоняет redirect.
- Повторы конечны и разрешены только для безопасных запросов либо при стабильном ключе идемпотентности.
- Deadline и cancellation используют `context.Context`; helpers не создают goroutines.
- Ответы ограничены по размеру, большие upload/download используют readers, body factories и sinks.
- Problem Details, `429`, `412`, timeout, cancellation, transport и decode различаются через `errors.As`.
- Webhook проверяется HMAC-SHA256 по исходным байтам и поддерживает атомарную replay-защиту.

Подробности находятся в [русском руководстве](docs/ru/guide.md) и [справочнике методов](docs/ru/api-reference.md).
