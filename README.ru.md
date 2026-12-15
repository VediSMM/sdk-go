# VediSMM Go SDK

Официальный Go-клиент на стандартной библиотеке для всех 112 операций пользовательского API VediSMM v1. Административного API в модуле нет.

[English](README.md) · [Документация API](https://vedismm.ru/docs/api) · [Политика безопасности](SECURITY.md)

## Требования

- Go 1.22–1.25

## Установка

```bash
go get github.com/VediSMM/sdk-go@v0.6.0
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

Фасад предоставляет сервисы `System`, `Auth`, `Profile`, `Sessions`, `Audit`, `PersonalTokens`, `Preferences`, `Networks`, `Connections`, `Accounts`, `Groups`, `Media`, `Posts`, `Jobs`, `Calendar`, `Projects`, `PluginPublications`, `Agency`, `Analytics`, `TrackingLinks`, `TrackingAnalytics` и `Webhooks`.

Для трекинговых ссылок есть отдельный типизированный интерфейс. Destination остаётся строкой и отправляется без изменений; проверка, сокращение и атрибуция выполняются API:

```go
created, err := sdk.TrackingLinks.Create(
	context.Background(),
	vedismm.CreateTrackingLinkInput{DestinationURL: "https://example.com/article?a=1#part"},
	vedismm.WithIdempotencyKey("create-link-1"),
)
if err != nil {
	panic(err)
}
_, err = sdk.TrackingLinks.Disable(
	context.Background(), created.Data.Data.ID, vedismm.WithIfMatch(created.ETag),
)
```

Метода изменения destination намеренно нет: для другого адреса создайте новую ссылку. `TrackingAnalytics` предоставляет summary, timeseries, link, post, source и GeoJSON с закрытыми константами network в запросах и открытыми строками network в ответах.

## Безопасные настройки по умолчанию

- Credential остаётся в памяти, не попадает в `String()` и маскируется в ошибках.
- SDK клонирует переданный `http.Client` и всегда отклоняет redirect.
- Повторы конечны и разрешены только для безопасных запросов либо при стабильном ключе идемпотентности.
- Deadline и cancellation используют `context.Context`; helpers не создают goroutines.
- Ответы ограничены по размеру, большие upload/download используют readers, body factories и sinks.
- Problem Details, `429`, `412`, timeout, cancellation, transport и decode различаются через `errors.As`.
- Webhook проверяется HMAC-SHA256 по исходным байтам и поддерживает атомарную replay-защиту.

Подробности находятся в [русском руководстве](docs/ru/guide.md) и [справочнике методов](docs/ru/api-reference.md).

## Вид фотографий ВКонтакте

Для обычной записи в сообществе ВКонтакте с 2–10 фотографиями без других медиа передайте `vk_photo_layout` на верхнем уровне JSON. Значение `vedismm.VKPhotoLayoutGrid` задаёт сетку, `vedismm.VKPhotoLayoutCarousel` — карусель. Для новых записей по умолчанию выбрана карусель. Пропуск поля в PATCH сохраняет прежний выбор. [Как проверить черновик без публикации](docs/ru/guide.md#вид-фотографий-вконтакте).

## Фото в первом комментарии ВКонтакте

Загрузите JPEG или PNG методом загрузки медиа. При создании или редактировании черновика передайте до десяти ID через `first_comment_media_ids` в теле JSON. Поле `media_ids` относится к самой записи. Выберите хотя бы одну цель ВКонтакте с доступом к загрузке фото и при необходимости добавьте текст в `first_comment`. ВКонтакте может обработать фото при загрузке. Другие цели получают текст комментария, если поддерживают его. При редактировании пустой массив удаляет фото комментария, отсутствие поля сохраняет их.

Чтобы сохранить исходные байты и метаданные в медиатеке ВедиSMM, укажите текстовое поле `preserve_original=true` в multipart-запросе.

Запишите текстовое поле через `multipart.Writer.WriteField` перед закрытием тела запроса.

## Агентские клиенты

Операции `listAgencyClients`, `inviteAgencyClient` и `revokeAgencyClient` входят в сервис агентства и работают с `agency:read` / `agency:write`. Клиент подтверждает приглашение в веб-кабинете.
